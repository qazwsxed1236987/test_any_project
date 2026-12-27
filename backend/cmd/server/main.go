// Command server 啟動小吃店銷售系統。
//
//	snackpos [旗標]                       啟動伺服器
//	snackpos restore -file 備份檔          還原備份(系統需先停止)
//	snackpos reset-password -user 帳號     忘記密碼時重設
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata" // 把時區資料庫編進執行檔,Windows 上也能用 Asia/Taipei

	"snackpos/internal/backup"
	"snackpos/internal/config"
	"snackpos/internal/httpapi"
	"snackpos/internal/realtime"
	"snackpos/internal/service"
	"snackpos/internal/store/sqlite"
	"snackpos/internal/tlscert"
	"snackpos/internal/web"
)

func main() {
	// main 只負責結束碼;真正的流程寫在 run,
	// 這樣 run 裡的 defer 一定會執行(os.Exit 會跳過 defer)。
	if err := dispatch(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		slog.Error("執行失敗", "error", err)
		os.Exit(1)
	}
}

// dispatch 依第一個參數決定要做什麼。
func dispatch(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "restore":
			return restoreCommand(args[1:])
		case "reset-password":
			return resetPasswordCommand(args[1:])
		}
	}
	return run(args)
}

func run(args []string) error {
	cfg, err := config.Load(args, os.Getenv, os.Stderr)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	loc, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return fmt.Errorf("時區 %q 無法辨識: %w", cfg.Timezone, err)
	}

	// 按 Ctrl+C 時 ctx 會被取消。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 依賴由外往內組裝:資料庫 → service → HTTP handler。
	store, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return err
	}
	defer store.Close()

	if cfg.Seed {
		seeded, err := store.SeedIfEmpty(ctx)
		if err != nil {
			return fmt.Errorf("寫入預設資料: %w", err)
		}
		if seeded {
			logger.Info("已寫入預設菜單與桌位")
		}
	}

	keyPath := config.BackupKeyPath(cfg.SecretsDir)
	key, created, err := backup.LoadOrCreateKey(keyPath)
	if err != nil {
		return err
	}
	backups := backup.NewManager(store, key, backup.Config{
		Dir:      cfg.BackupDir,
		TempDir:  cfg.SecretsDir, // 未加密的暫存快照絕不放進備份資料夾
		Prefix:   config.BackupPrefix(cfg.DBPath),
		KeyPath:  keyPath,
		Interval: cfg.BackupInterval,
		Location: loc,
	})

	static, err := web.Files()
	if err != nil {
		return err
	}
	hub := realtime.NewHub()
	svc := service.New(store, service.WithNotifier(hub), service.WithLocation(loc))

	var bundle tlscert.Bundle
	if cfg.TLS {
		names, ips := tlscert.LocalNames()
		bundle, err = tlscert.Ensure(filepath.Join(cfg.SecretsDir, "tls"), names, ips, time.Now())
		if err != nil {
			return err
		}
	}
	setupCode, err := svc.PrepareSetup(ctx)
	if err != nil {
		return err
	}

	server := &http.Server{
		Handler: httpapi.NewHandler(httpapi.Deps{
			Service: svc,
			Hub:     hub,
			Static:  static,
			Log:     logger,
			Backups: backups,
			CACert:  bundle.CAPEM,
		}),
		// 一定要設定逾時,預設是「永遠等待」。
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	// Shutdown 會等所有請求結束,而 SSE 長連線不會自己結束,要主動關掉。
	server.RegisterOnShutdown(hub.Close)

	listener, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		return fmt.Errorf("無法監聽 %s(連接埠可能被占用): %w", cfg.Addr, err)
	}
	scheme := "http"
	if cfg.TLS {
		scheme = "https"
		server.TLSConfig = &tls.Config{
			MinVersion:   tls.VersionTLS12,
			Certificates: []tls.Certificate{bundle.Certificate},
		}
	}
	logger.Info("伺服器啟動", "db", cfg.DBPath, "timezone", cfg.Timezone, "https", cfg.TLS)
	printURLs(listener.Addr(), scheme)
	printNotices(cfg, keyPath, created, setupCode, bundle)

	// 背景工作:自動備份。WaitGroup 讓我們在關閉資料庫前等它結束。
	var background sync.WaitGroup
	defer background.Wait()
	background.Go(func() { backups.Schedule(ctx, logger) })

	serveErr := make(chan error, 1)
	go func() {
		if cfg.TLS {
			// 憑證已放在 TLSConfig,所以檔名留空。
			serveErr <- server.ServeTLS(listener, "", "")
		} else {
			serveErr <- server.Serve(listener)
		}
	}()

	select {
	case err := <-serveErr:
		stop() // 讓背景工作結束,否則 background.Wait 會永遠等下去
		return err
	case <-ctx.Done():
	}

	logger.Info("正在停止伺服器…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	shutdownErr := server.Shutdown(shutdownCtx)

	// 打烊時再備份一次。原本的 ctx 已取消,要用新的。
	if cfg.BackupInterval > 0 {
		background.Wait()
		backupCtx, cancelBackup := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancelBackup()
		if file, err := backups.Run(backupCtx); err != nil {
			logger.Error("關閉前備份失敗", "error", err)
		} else {
			logger.Info("關閉前備份完成", "file", file.Name)
		}
	}
	if shutdownErr != nil {
		return fmt.Errorf("停止伺服器: %w", shutdownErr)
	}
	return nil
}

// printURLs 列出可以連線的網址,方便平板輸入。
func printURLs(addr net.Addr, scheme string) {
	tcp, ok := addr.(*net.TCPAddr)
	if !ok {
		return
	}
	fmt.Printf("\n  本機:   %s://localhost:%d\n", scheme, tcp.Port)
	// 只有監聽所有介面時,其他裝置才連得進來。
	if tcp.IP.IsUnspecified() {
		_, ips := tlscert.LocalNames()
		for _, ip := range ips {
			if ip.IsPrivate() {
				fmt.Printf("  平板:   %s://%s:%d\n", scheme, ip, tcp.Port)
			}
		}
	}
	fmt.Println()
}

// printNotices 顯示需要使用者注意的事。這些只印在伺服器視窗。
func printNotices(cfg config.Config, keyPath string, keyCreated bool, setupCode string, bundle tlscert.Bundle) {
	if setupCode != "" {
		fmt.Printf("  ★ 尚未建立帳號。開啟網頁後輸入設定代碼:  %s\n\n", setupCode)
	}
	if keyCreated {
		fmt.Printf("  ★ 已產生備份金鑰:%s\n    請另外複製一份到安全的地方(例如隨身碟)。金鑰遺失,備份就無法解開。\n\n", keyPath)
	}
	if cfg.TLS {
		fmt.Printf("  平板憑證:先在平板開啟上面網址加上 /ca.crt 下載安裝,或複製 %s\n", bundle.CAPath)
		fmt.Printf("  憑證指紋(SHA-256,安裝時核對):\n    %s\n\n", bundle.Fingerprint)
	}
	if cfg.InsecureHTTP && !config.IsLoopback(cfg.Addr) {
		fmt.Println("  ⚠ 正在以未加密的 HTTP 開放區域網路,密碼會以明碼傳送。")
	}
}
