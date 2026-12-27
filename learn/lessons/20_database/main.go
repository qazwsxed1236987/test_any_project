// 第 20 課:資料庫(database/sql + SQLite)
//
// database/sql 是標準函式庫的通用介面,實際連哪種資料庫由「驅動」決定。
package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "modernc.org/sqlite" // 只為了註冊驅動,用 _ 匯入
)

func main() {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:") // 資料只放記憶體,程式結束就消失
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // :memory: 每條連線是各自的資料庫,所以限制一條

	// Exec:不回傳資料列的指令
	if _, err := db.ExecContext(ctx, `
		CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT UNIQUE, price INTEGER)`); err != nil {
		log.Fatal(err)
	}

	// ★ 值一律用 ? 帶入,絕對不要用字串相加組 SQL(SQL injection)
	for name, price := range map[string]int{"滷肉飯": 35, "牛肉麵": 140, "紅茶": 20} {
		if _, err := db.ExecContext(ctx, `INSERT INTO items (name, price) VALUES (?, ?)`, name, price); err != nil {
			log.Fatal(err)
		}
	}

	// QueryRow:查一筆
	var price int
	err = db.QueryRowContext(ctx, `SELECT price FROM items WHERE name = ?`, "龍蝦").Scan(&price)
	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("查無資料")
	}

	// Query:查多筆。固定步驟:檢查 err → defer Close → for Next → Scan → 檢查 Err
	rows, err := db.QueryContext(ctx, `SELECT name, price FROM items ORDER BY price DESC`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var p int
		if err := rows.Scan(&name, &p); err != nil {
			log.Fatal(err)
		}
		fmt.Println(name, p)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	rows.Close() // 這裡只有一條連線,先釋放才能做下一件事

	// 交易(transaction):全部成功才生效
	if err := raisePrices(ctx, db); err != nil {
		fmt.Println("交易失敗:", err)
	}
	var total int
	if err := db.QueryRowContext(ctx, `SELECT SUM(price) FROM items`).Scan(&total); err != nil {
		log.Fatal(err)
	}
	fmt.Println("總和仍是", total, "(失敗的交易沒有留下任何修改)")
}

func raisePrices(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // 沒有 Commit 就離開 → 全部撤銷

	if _, err := tx.ExecContext(ctx, `UPDATE items SET price = price + 5`); err != nil {
		return err
	}
	// 故意違反 UNIQUE 限制
	if _, err := tx.ExecContext(ctx, `INSERT INTO items (name, price) VALUES ('紅茶', 1)`); err != nil {
		return fmt.Errorf("新增失敗: %w", err)
	}
	return tx.Commit()
}
