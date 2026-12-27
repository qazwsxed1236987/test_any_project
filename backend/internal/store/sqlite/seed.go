package sqlite

import "context"

type seedCategory struct {
	name  string
	items []seedItem
}

type seedItem struct {
	name  string
	price int
}

// 預設菜單,第一次啟動時寫入,之後可在管理畫面修改。
var seedMenu = []seedCategory{
	{"飯麵", []seedItem{{"滷肉飯", 35}, {"雞肉飯", 40}, {"排骨飯", 95}, {"陽春麵", 45}, {"乾麵", 50}, {"餛飩麵", 70}, {"牛肉麵", 140}}},
	{"湯品", []seedItem{{"貢丸湯", 30}, {"蛋花湯", 25}, {"餛飩湯", 45}, {"酸辣湯", 35}}},
	{"小菜", []seedItem{{"燙青菜", 40}, {"滷蛋", 15}, {"豆干", 20}, {"海帶", 20}, {"嘴邊肉", 60}}},
	{"炸物", []seedItem{{"鹹酥雞", 70}, {"炸豆腐", 40}, {"甜不辣", 35}}},
	{"飲料", []seedItem{{"古早味紅茶", 20}, {"冬瓜茶", 25}, {"豆漿", 25}}},
}

var seedTables = []struct {
	name, zone string
	seats      int
}{
	{"A1", "室內", 4}, {"A2", "室內", 4}, {"A3", "室內", 4}, {"A4", "室內", 6},
	{"B1", "吧台", 2}, {"B2", "吧台", 2}, {"B3", "吧台", 2},
	{"C1", "戶外", 4}, {"C2", "戶外", 4},
}

// SeedIfEmpty 在資料庫完全沒有分類與桌位時寫入預設資料,回報是否有寫入。
func (s *Store) SeedIfEmpty(ctx context.Context) (bool, error) {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	var count int
	err = tx.QueryRowContext(ctx,
		`SELECT (SELECT COUNT(*) FROM categories) + (SELECT COUNT(*) FROM dining_tables)`).Scan(&count)
	if err != nil || count > 0 {
		return false, err
	}
	for order, category := range seedMenu {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO categories (name, sort_order) VALUES (?, ?)`, category.name, order)
		if err != nil {
			return false, err
		}
		categoryID, err := res.LastInsertId()
		if err != nil {
			return false, err
		}
		for _, item := range category.items {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO menu_items (category_id, name, price) VALUES (?, ?, ?)`,
				categoryID, item.name, item.price); err != nil {
				return false, err
			}
		}
	}
	for _, t := range seedTables {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO dining_tables (name, zone, seats) VALUES (?, ?, ?)`,
			t.name, t.zone, t.seats); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}
