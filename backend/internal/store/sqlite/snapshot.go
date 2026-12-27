package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
)

// Snapshot 把目前資料庫一致的複本寫到 dest(dest 不可已存在)。
//
// 系統運作中「不能」直接複製資料庫檔:可能複製到寫到一半的狀態,
// 而且最新資料可能還在 -wal 檔裡。VACUUM INTO 由 SQLite 保證一致。
func (s *Store) Snapshot(ctx context.Context, dest string) error {
	if _, err := s.conn.ExecContext(ctx, `VACUUM INTO ?`, dest); err != nil {
		return fmt.Errorf("VACUUM INTO: %w", err)
	}
	return Check(ctx, dest) // 做完立刻檢查,不要等到要還原時才發現壞掉
}

// Check 以唯讀方式開啟資料庫檔並檢查完整性。
func Check(ctx context.Context, path string) error {
	conn, err := sql.Open("sqlite", "file:"+filepath.ToSlash(path)+"?mode=ro")
	if err != nil {
		return err
	}
	defer conn.Close()

	var result string
	if err := conn.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&result); err != nil {
		return fmt.Errorf("檢查資料庫: %w", err)
	}
	if result != "ok" {
		return fmt.Errorf("資料庫損壞: %s", result)
	}
	// 完整但不是本系統的資料庫(例如空檔案)也要擋下來。
	var tables int
	err = conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name IN ('orders', 'menu_items')`).Scan(&tables)
	if err != nil {
		return fmt.Errorf("檢查資料表: %w", err)
	}
	if tables != 2 {
		return fmt.Errorf("不是本系統的資料庫")
	}
	return nil
}
