// Package sqlite 用 SQLite 實作 service.Store。
//
// 使用 modernc.org/sqlite(純 Go 版本),Windows 上不需要安裝 C 編譯器。
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"

	driver "modernc.org/sqlite" // 匯入時會向 database/sql 註冊名為 "sqlite" 的驅動
	lib "modernc.org/sqlite/lib"

	"snackpos/internal/domain"
	"snackpos/internal/service"
)

// go:embed 在編譯時把 SQL 檔打包進執行檔,部署時不必另外帶檔案。
//
//go:embed migrations/*.sql
var migrations embed.FS

// dbtx 是 *sql.DB 和 *sql.Tx 共有的方法。
// 查詢寫成依賴這個小介面,同一份程式在交易內外都能用。
type dbtx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// queries 實作 service.Repository。
type queries struct{ db dbtx }

// Store 實作 service.Store。
type Store struct {
	queries // 內嵌:Store 直接擁有 queries 的所有方法
	conn    *sql.DB
}

// 編譯期檢查:如果少實作任何方法,這一行會讓編譯失敗。
var _ service.Store = (*Store)(nil)

// Open 開啟(必要時建立)資料庫並套用尚未執行的 migration。
func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("建立資料庫目錄: %w", err)
	}
	// _pragma 會套用到連線池中的每一條連線。
	//   busy_timeout:遇到鎖定時最多等 5 秒,而不是立刻失敗
	//   journal_mode=WAL:讀取不會被寫入擋住
	//   foreign_keys:SQLite 預設不檢查外鍵,要手動開啟
	//   secure_delete:刪除時把內容抹成 0。預設只標記成可以重複使用,刪掉的會員號碼還會留在檔案裡
	// _txlock=immediate:交易一開始就取得寫入鎖,
	// 避免兩個交易都「先讀後寫」時互相衝突。
	params := url.Values{}
	params.Add("_pragma", "busy_timeout(5000)")
	params.Add("_pragma", "journal_mode(WAL)")
	params.Add("_pragma", "foreign_keys(1)")
	params.Add("_pragma", "secure_delete(1)")
	params.Set("_txlock", "immediate")
	dsn := "file:" + filepath.ToSlash(path) + "?" + params.Encode()

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("開啟資料庫: %w", err)
	}
	conn.SetMaxOpenConns(8)

	// sql.Open 只是建立連線池,Ping 才會真的連線。
	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("連線資料庫: %w", err)
	}
	if err := migrate(ctx, conn); err != nil {
		conn.Close()
		return nil, err
	}
	return &Store{queries: queries{db: conn}, conn: conn}, nil
}

// Close 關閉連線池。
func (s *Store) Close() error { return s.conn.Close() }

// InTx 在交易中執行 fn。
func (s *Store) InTx(ctx context.Context, fn func(service.Repository) error) error {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("開始交易: %w", err)
	}
	// Commit 成功後 Rollback 是無害的空操作;
	// 這樣寫即使 fn panic 也一定會釋放交易。
	defer tx.Rollback()

	if err := fn(&queries{db: tx}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("提交交易: %w", err)
	}
	return nil
}

// migrate 依檔名順序套用 migration,用 PRAGMA user_version 記錄做到第幾版。
func migrate(ctx context.Context, conn *sql.DB) error {
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	slices.Sort(names)

	for i, name := range names {
		script, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if err := applyMigration(ctx, conn, i+1, string(script)); err != nil {
			return fmt.Errorf("套用 %s: %w", name, err)
		}
	}
	return nil
}

// 獨立成一個函式,讓 defer 在每個版本結束時就執行(迴圈內的 defer 會拖到函式結束)。
func applyMigration(ctx context.Context, conn *sql.DB, version int, script string) error {
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var current int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return err
	}
	if current >= version {
		return nil
	}
	if _, err := tx.ExecContext(ctx, script); err != nil {
		return err
	}
	// PRAGMA 不支援 ? 參數;version 是程式內部的整數,拼字串是安全的。
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", version)); err != nil {
		return err
	}
	return tx.Commit()
}

// translate 把資料庫層的錯誤轉成 domain 錯誤,上層就不需要認識 SQLite。
func translate(err error, what string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return domain.NotFound("找不到%s", what)
	}
	var se *driver.Error
	if errors.As(err, &se) && se.Code() == lib.SQLITE_CONSTRAINT_UNIQUE {
		return domain.Conflict("%s重複", what)
	}
	return fmt.Errorf("%s: %w", what, err)
}
