// 維護用的子指令。能在伺服器電腦上執行指令的人,本來就能存取資料檔,
// 所以這些指令不需要再登入。
package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"time"

	"snackpos/internal/backup"
	"snackpos/internal/config"
	"snackpos/internal/service"
	"snackpos/internal/store/sqlite"
)

func restoreCommand(args []string) error {
	flags := flag.NewFlagSet("restore", flag.ContinueOnError)
	file := flags.String("file", "", "要還原的備份檔(必填)")
	db := flags.String("db", "data/snackpos.db", "要還原成哪個資料庫")
	keyPath := flags.String("key", "", "備份金鑰檔(預設:資料庫旁的 secrets/backup.key)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return errors.New("請用 -file 指定備份檔")
	}
	*keyPath = cmp.Or(*keyPath, config.BackupKeyPath(config.DefaultPaths(*db).SecretsDir))
	// 還原時只讀取金鑰,不可以產生新的。
	key, err := backup.LoadKey(*keyPath)
	if err != nil {
		return err
	}

	ctx := context.Background()
	previous, err := backup.Restore(ctx, backup.RestoreRequest{
		File:   *file,
		Key:    key,
		Target: *db,
		Verify: sqlite.Check,
		Now:    time.Now(),
	})
	if err != nil {
		return err
	}
	// 開啟一次:舊版備份會自動升級結構;並讓所有裝置重新登入。
	store, err := sqlite.Open(ctx, *db)
	if err != nil {
		return err
	}
	defer store.Close()
	if err := store.DeleteAllSessions(ctx); err != nil {
		return err
	}
	fmt.Printf("已還原到 %s\n", *db)
	if previous != "" {
		fmt.Printf("原本的資料庫保留在 %s(確認沒問題後可自行刪除)\n", previous)
	}
	return nil
}

func resetPasswordCommand(args []string) error {
	flags := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	username := flags.String("user", "", "帳號名稱(必填)")
	db := flags.String("db", "data/snackpos.db", "資料庫檔案")
	if err := flags.Parse(args); err != nil {
		return err
	}
	// 路徑打錯時不要默默建立一個空資料庫。
	if _, err := os.Stat(*db); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("找不到資料庫 %s", *db)
	}
	ctx := context.Background()
	store, err := sqlite.Open(ctx, *db)
	if err != nil {
		return err
	}
	defer store.Close()
	svc := service.New(store)

	if *username == "" {
		users, err := svc.Users(ctx)
		if err != nil {
			return err
		}
		fmt.Println("請用 -user 指定帳號。現有帳號:")
		for _, u := range users {
			fmt.Printf("  %s(%s,%s)\n", u.Username, u.DisplayName, u.Role)
		}
		return errors.New("缺少 -user")
	}
	password, err := svc.ResetPassword(ctx, *username)
	if err != nil {
		return err
	}
	fmt.Printf("臨時密碼:%s\n請登入後立刻到「帳號」畫面修改。\n", password)
	return nil
}
