// 練習 20 參考解答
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

// Record 以交易寫入銷售。
func Record(ctx context.Context, db *sql.DB, sales []Sale) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, s := range sales {
		if _, err := tx.ExecContext(ctx, `INSERT INTO sales (name, qty) VALUES (?, ?)`, s.Name, s.Qty); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Top 查銷售排行。
func Top(ctx context.Context, db *sql.DB, limit int) ([]Sale, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT name, SUM(qty) FROM sales GROUP BY name ORDER BY SUM(qty) DESC, name LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Sale
	for rows.Next() {
		var s Sale
		if err := rows.Scan(&s.Name, &s.Qty); err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}
