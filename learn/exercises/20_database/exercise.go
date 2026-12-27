// 練習 20:資料庫   (完成後  .\learn.ps1 check 20)
//
// 資料表:sales(name TEXT NOT NULL CHECK (name <> ”), qty INTEGER NOT NULL)
package ex20

import (
	"context"
	"database/sql"
)

// Sale 是一筆銷售。
type Sale struct {
	Name string
	Qty  int
}

// Record 在「一個交易」中新增所有銷售;任何一筆失敗就全部不寫入。
func Record(ctx context.Context, db *sql.DB, sales []Sale) error {
	// TODO:BeginTx → defer Rollback → 迴圈 INSERT → Commit
	return nil
}

// Top 回傳總銷量最高的 limit 個品名(銷量相同依品名排序)。
func Top(ctx context.Context, db *sql.DB, limit int) ([]Sale, error) {
	// TODO:SELECT name, SUM(qty) ... GROUP BY name ORDER BY ... LIMIT ?
	return nil, nil
}
