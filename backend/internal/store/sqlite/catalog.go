package sqlite

import (
	"context"
	"database/sql"

	"snackpos/internal/domain"
)

// scanner 讓同一個掃描函式可以用在 *sql.Row 與 *sql.Rows。
type scanner interface {
	Scan(dest ...any) error
}

// collect 是泛型輔助函式:執行查詢並把每一列用 scan 轉成 T。
//
// 回傳的 slice 即使沒資料也不是 nil,這樣 JSON 會輸出 [] 而不是 null。
func collect[T any](ctx context.Context, db dbtx, scan func(scanner) (T, error), query string, args ...any) ([]T, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // 沒有 Close 會佔住連線

	result := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	// 迴圈結束可能是讀完,也可能是中途出錯,一定要檢查 Err。
	return result, rows.Err()
}

// requireAffected 用在 UPDATE:沒有任何列被更新代表資料不存在。
func requireAffected(res sql.Result, what string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.NotFound("找不到%s", what)
	}
	return nil
}

// ListCategories 依排序回傳分類。
func (q *queries) ListCategories(ctx context.Context) ([]domain.Category, error) {
	list, err := collect(ctx, q.db, func(s scanner) (c domain.Category, err error) {
		err = s.Scan(&c.ID, &c.Name, &c.SortOrder)
		return c, err
	}, `SELECT id, name, sort_order FROM categories ORDER BY sort_order, id`)
	return list, translate(err, "分類")
}

const menuColumns = `id, category_id, name, price, available`

func scanMenuItem(s scanner) (m domain.MenuItem, err error) {
	err = s.Scan(&m.ID, &m.CategoryID, &m.Name, &m.Price, &m.Available)
	return m, err
}

// ListMenuItems 回傳所有品項(含售完)。
func (q *queries) ListMenuItems(ctx context.Context) ([]domain.MenuItem, error) {
	list, err := collect(ctx, q.db, scanMenuItem,
		`SELECT `+menuColumns+` FROM menu_items ORDER BY category_id, id`)
	return list, translate(err, "品項")
}

// GetMenuItem 查單一品項。
func (q *queries) GetMenuItem(ctx context.Context, id int64) (domain.MenuItem, error) {
	// 參數一律用 ? 帶入,不要自己拼字串,避免 SQL injection。
	m, err := scanMenuItem(q.db.QueryRowContext(ctx,
		`SELECT `+menuColumns+` FROM menu_items WHERE id = ?`, id))
	return m, translate(err, "品項")
}

// CreateMenuItem 新增品項並回填 ID。
func (q *queries) CreateMenuItem(ctx context.Context, m *domain.MenuItem) error {
	res, err := q.db.ExecContext(ctx,
		`INSERT INTO menu_items (category_id, name, price, available) VALUES (?, ?, ?, ?)`,
		m.CategoryID, m.Name, m.Price, m.Available)
	if err != nil {
		return translate(err, "品項名稱")
	}
	m.ID, err = res.LastInsertId()
	return err
}

// UpdateMenuItem 更新品項。
func (q *queries) UpdateMenuItem(ctx context.Context, m domain.MenuItem) error {
	res, err := q.db.ExecContext(ctx,
		`UPDATE menu_items SET category_id = ?, name = ?, price = ?, available = ? WHERE id = ?`,
		m.CategoryID, m.Name, m.Price, m.Available, m.ID)
	if err != nil {
		return translate(err, "品項名稱")
	}
	return requireAffected(res, "品項")
}

const tableColumns = `id, name, zone, seats, state`

func scanTable(s scanner) (t domain.Table, err error) {
	err = s.Scan(&t.ID, &t.Name, &t.Zone, &t.Seats, &t.State)
	return t, err
}

// ListTables 依區域與桌號排序。
func (q *queries) ListTables(ctx context.Context) ([]domain.Table, error) {
	list, err := collect(ctx, q.db, scanTable,
		`SELECT `+tableColumns+` FROM dining_tables ORDER BY zone, name`)
	return list, translate(err, "桌位")
}

// GetTable 查單一桌位。
func (q *queries) GetTable(ctx context.Context, id int64) (domain.Table, error) {
	t, err := scanTable(q.db.QueryRowContext(ctx,
		`SELECT `+tableColumns+` FROM dining_tables WHERE id = ?`, id))
	return t, translate(err, "桌位")
}

// CreateTable 新增桌位並回填 ID。
func (q *queries) CreateTable(ctx context.Context, t *domain.Table) error {
	res, err := q.db.ExecContext(ctx,
		`INSERT INTO dining_tables (name, zone, seats, state) VALUES (?, ?, ?, ?)`,
		t.Name, t.Zone, t.Seats, t.State)
	if err != nil {
		return translate(err, "桌號")
	}
	t.ID, err = res.LastInsertId()
	return err
}

// UpdateTable 更新桌位。
func (q *queries) UpdateTable(ctx context.Context, t domain.Table) error {
	res, err := q.db.ExecContext(ctx,
		`UPDATE dining_tables SET name = ?, zone = ?, seats = ?, state = ? WHERE id = ?`,
		t.Name, t.Zone, t.Seats, t.State, t.ID)
	if err != nil {
		return translate(err, "桌號")
	}
	return requireAffected(res, "桌位")
}
