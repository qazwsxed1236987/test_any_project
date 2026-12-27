// Package config 讀取啟動設定:命令列旗標優先,其次環境變數,最後是預設值。
package config

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"strings"
	"time"
)

// Config 是伺服器設定。
type Config struct {
	Addr           string // 監聽位址,例如 "127.0.0.1:8080" 或 ":8080"
	DBPath         string // SQLite 檔案路徑
	Timezone       string // 營業時區
	Seed           bool   // 空資料庫時是否寫入預設菜單與桌位
	TLS            bool   // 是否使用 HTTPS
	InsecureHTTP   bool   // 明確允許在區域網路使用未加密的 HTTP
	SecretsDir     string // 備份金鑰與憑證的資料夾
	BackupDir      string // 加密備份檔的資料夾
	BackupInterval time.Duration
}

// Paths 是由資料庫位置推得的預設路徑,伺服器與還原指令共用。
type Paths struct {
	SecretsDir string
	BackupDir  string
}

// DefaultPaths 讓 data/snackpos.db 對應到 data/secrets 與 backups。
// 備份和金鑰刻意放在不同資料夾:把 backups 複製到雲端時,不會連金鑰一起帶出去。
func DefaultPaths(dbPath string) Paths {
	dataDir := filepath.Dir(dbPath)
	return Paths{
		SecretsDir: filepath.Join(dataDir, "secrets"),
		BackupDir:  filepath.Join(dataDir, "..", "backups"),
	}
}

// BackupKeyPath 是備份金鑰檔位置。
func BackupKeyPath(secretsDir string) string { return filepath.Join(secretsDir, "backup.key") }

// BackupPrefix 由資料庫檔名決定,讓示範資料和正式資料的備份不會混在一起。
func BackupPrefix(dbPath string) string {
	base := filepath.Base(dbPath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// IsLoopback 回報監聽位址是否只開放本機。
func IsLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host) // 空字串(代表所有介面)會得到 nil
	return ip != nil && ip.IsLoopback()
}

// Load 解析設定。args 與 getenv 由外部傳入,方便測試。
func Load(args []string, getenv func(string) string, output io.Writer) (Config, error) {
	var cfg Config
	fs := flag.NewFlagSet("snackpos", flag.ContinueOnError)
	fs.SetOutput(output)
	// cmp.Or 回傳第一個非零值:有環境變數就用,沒有就用預設值。
	fs.StringVar(&cfg.Addr, "addr", cmp.Or(getenv("POS_ADDR"), "127.0.0.1:8080"),
		`監聽位址;":8080" 代表開放區域網路(環境變數 POS_ADDR)`)
	fs.StringVar(&cfg.DBPath, "db", cmp.Or(getenv("POS_DB"), "data/snackpos.db"), "資料庫檔案(環境變數 POS_DB)")
	fs.StringVar(&cfg.Timezone, "tz", cmp.Or(getenv("POS_TZ"), "Asia/Taipei"), "營業時區(環境變數 POS_TZ)")
	fs.BoolVar(&cfg.Seed, "seed", true, "空資料庫時寫入預設菜單與桌位")
	fs.BoolVar(&cfg.TLS, "tls", false, "使用 HTTPS(自動產生本機憑證)")
	fs.BoolVar(&cfg.InsecureHTTP, "insecure-http", false, "允許在區域網路使用未加密的 HTTP(不建議)")
	fs.StringVar(&cfg.SecretsDir, "secrets-dir", getenv("POS_SECRETS_DIR"), "金鑰與憑證資料夾(預設:資料庫旁的 secrets)")
	fs.StringVar(&cfg.BackupDir, "backup-dir", getenv("POS_BACKUP_DIR"), "備份資料夾(預設:資料庫上一層的 backups)")
	fs.DurationVar(&cfg.BackupInterval, "backup-interval", 6*time.Hour, "自動備份間隔,例如 1h、30m;0 代表停用")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	if fs.NArg() > 0 {
		return Config{}, fmt.Errorf("無法辨識的參數: %v", fs.Args())
	}
	defaults := DefaultPaths(cfg.DBPath)
	cfg.SecretsDir = cmp.Or(cfg.SecretsDir, defaults.SecretsDir)
	cfg.BackupDir = cmp.Or(cfg.BackupDir, defaults.BackupDir)

	if cfg.BackupInterval < 0 || (cfg.BackupInterval > 0 && cfg.BackupInterval < time.Minute) {
		return Config{}, errors.New("backup-interval 需為 0 或至少 1m")
	}
	// 安全預設:密碼不可以在網路上明碼傳送。
	if !cfg.TLS && !cfg.InsecureHTTP && !IsLoopback(cfg.Addr) {
		return Config{}, fmt.Errorf("%s 會開放給區域網路,請加上 -tls 使用 HTTPS", cfg.Addr)
	}
	return cfg, nil
}
