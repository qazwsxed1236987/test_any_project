package sqlite

import (
	"context"
	"database/sql"
	"time"

	"snackpos/internal/domain"
)

// NextOrderSeq 取得指定營業日的下一個流水號。需在交易內呼叫。
func (q *queries) NextOrderSeq(ctx context.Context, date string) (int, error) {
	var seq int
	err := q.db.QueryRowContext(ctx,
		`SELECT COALESCE(MAX(seq), 0) + 1 FROM orders WHERE order_date = ?`, date).Scan(&seq)
	return seq, translate(err, "單號")
}

// CreateOrder 新增訂單主檔並回填 ID。
func (q *queries) CreateOrder(ctx context.Context, o *domain.Order) error {
	res, err := q.db.ExecContext(ctx, `
		INSERT INTO orders (order_date, seq, type, table_id, guests, status, note, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		o.Date, o.Seq, o.Type, o.TableID, o.Guests, o.Status, o.Note, o.CreatedAt.Unix())
	if err != nil {
		return translate(err, "此桌的未結帳訂單")
	}
	o.ID, err = res.LastInsertId()
	o.Number = domain.FormatNumber(o.Seq)
	return err
}

// UpdateOrder 更新訂單主檔(不含明細)。
func (q *queries) UpdateOrder(ctx context.Context, o domain.Order) error {
	var closedAt *int64
	if o.ClosedAt != nil {
		unix := o.ClosedAt.Unix()
		closedAt = &unix
	}
	res, err := q.db.ExecContext(ctx, `
		UPDATE orders SET table_id = ?, guests = ?, status = ?, note = ?,
			subtotal = ?, discount = ?, total = ?,
			payment_method = ?, received = ?, change_due = ?,
			closed_at = ?, paid_date = ?, paid_hour = ?,
			member_id = ?, points_used = ?, points_discount = ?, points_earned = ?, points_balance = ?
		WHERE id = ?`,
		o.TableID, o.Guests, o.Status, o.Note,
		o.Subtotal, o.Discount, o.Total,
		o.PaymentMethod, o.Received, o.Change,
		closedAt, o.PaidDate, o.PaidHour,
		o.MemberID, o.PointsUsed, o.PointsDiscount, o.PointsEarned, o.PointsBalance,
		o.ID)
	if err != nil {
		return translate(err, "此桌的未結帳訂單")
	}
	return requireAffected(res, "訂單")
}

// AddOrderItem 新增一行明細並回填 ID。
func (q *queries) AddOrderItem(ctx context.Context, i *domain.OrderItem) error {
	res, err := q.db.ExecContext(ctx, `
		INSERT INTO order_items (order_id, menu_item_id, name, category, unit_price, qty, note, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		i.OrderID, i.MenuItemID, i.Name, i.Category, i.UnitPrice, i.Qty, i.Note, i.Status, i.CreatedAt.Unix())
	if err != nil {
		return translate(err, "訂單明細")
	}
	i.ID, err = res.LastInsertId()
	return err
}

// UpdateOrderItemStatus 更新明細狀態。
func (q *queries) UpdateOrderItemStatus(ctx context.Context, itemID int64, status domain.ItemStatus) error {
	res, err := q.db.ExecContext(ctx, `UPDATE order_items SET status = ? WHERE id = ?`, status, itemID)
	if err != nil {
		return translate(err, "訂單明細")
	}
	return requireAffected(res, "訂單明細")
}

const orderSelect = `
	SELECT o.id, o.order_date, o.seq, o.type, o.table_id, COALESCE(t.name, ''), o.guests, o.status, o.note,
		o.subtotal, o.discount, o.total, o.payment_method, o.received, o.change_due,
		o.created_at, o.closed_at, o.paid_date, o.paid_hour,
		o.member_id, o.points_used, o.points_discount, o.points_earned, o.points_balance
	FROM orders o
	LEFT JOIN dining_tables t ON t.id = o.table_id`

func scanOrder(s scanner) (domain.Order, error) {
	var (
		o         domain.Order
		createdAt int64
		closedAt  sql.NullInt64 // 可能是 NULL 的欄位要用 Null 型別或指標接
	)
	err := s.Scan(&o.ID, &o.Date, &o.Seq, &o.Type, &o.TableID, &o.TableName, &o.Guests, &o.Status, &o.Note,
		&o.Subtotal, &o.Discount, &o.Total, &o.PaymentMethod, &o.Received, &o.Change,
		&createdAt, &closedAt, &o.PaidDate, &o.PaidHour,
		&o.MemberID, &o.PointsUsed, &o.PointsDiscount, &o.PointsEarned, &o.PointsBalance)
	if err != nil {
		return domain.Order{}, err
	}
	o.Number = domain.FormatNumber(o.Seq)
	o.CreatedAt = time.Unix(createdAt, 0)
	if closedAt.Valid {
		t := time.Unix(closedAt.Int64, 0)
		o.ClosedAt = &t
	}
	o.Items = []domain.OrderItem{}
	return o, nil
}

const itemColumns = `i.id, i.order_id, i.menu_item_id, i.name, i.category, i.unit_price, i.qty, i.note, i.status, i.created_at`

func scanItem(s scanner) (domain.OrderItem, error) {
	var (
		i         domain.OrderItem
		createdAt int64
	)
	err := s.Scan(&i.ID, &i.OrderID, &i.MenuItemID, &i.Name, &i.Category, &i.UnitPrice, &i.Qty, &i.Note, &i.Status, &createdAt)
	i.CreatedAt = time.Unix(createdAt, 0)
	return i, err
}

// GetOrder 查訂單與其明細。
func (q *queries) GetOrder(ctx context.Context, id int64) (domain.Order, error) {
	order, err := scanOrder(q.db.QueryRowContext(ctx, orderSelect+` WHERE o.id = ?`, id))
	if err != nil {
		return domain.Order{}, translate(err, "訂單")
	}
	order.Items, err = collect(ctx, q.db, scanItem,
		`SELECT `+itemColumns+` FROM order_items i WHERE i.order_id = ? ORDER BY i.id`, id)
	return order, translate(err, "訂單明細")
}

// ListOrders 依狀態(與開單日)查訂單。
//
// 明細用「一次查詢全部、再分配到各訂單」的方式,
// 避免每張訂單各查一次的 N+1 問題。
func (q *queries) ListOrders(ctx context.Context, status domain.OrderStatus, date string) ([]domain.Order, error) {
	const where = ` WHERE o.status = ? AND (? = '' OR o.order_date = ?)`

	orders, err := collect(ctx, q.db, scanOrder, orderSelect+where+` ORDER BY o.id`, status, date, date)
	if err != nil {
		return nil, translate(err, "訂單")
	}
	items, err := collect(ctx, q.db, scanItem,
		`SELECT `+itemColumns+` FROM order_items i JOIN orders o ON o.id = i.order_id`+where+` ORDER BY i.id`,
		status, date, date)
	if err != nil {
		return nil, translate(err, "訂單明細")
	}
	index := make(map[int64]int, len(orders))
	for n, o := range orders {
		index[o.ID] = n
	}
	for _, item := range items {
		if n, ok := index[item.OrderID]; ok {
			orders[n].Items = append(orders[n].Items, item)
		}
	}
	return orders, nil
}

// ListKitchenItems 回傳尚未出餐完畢的品項。
func (q *queries) ListKitchenItems(ctx context.Context) ([]domain.KitchenItem, error) {
	list, err := collect(ctx, q.db, func(s scanner) (domain.KitchenItem, error) {
		var (
			k         domain.KitchenItem
			createdAt int64
			seq       int
		)
		err := s.Scan(&k.ID, &k.OrderID, &k.MenuItemID, &k.Name, &k.Category, &k.UnitPrice, &k.Qty, &k.Note, &k.Status, &createdAt,
			&seq, &k.OrderType, &k.TableName)
		k.CreatedAt = time.Unix(createdAt, 0)
		k.OrderNumber = domain.FormatNumber(seq)
		return k, err
	}, `
		SELECT `+itemColumns+`, o.seq, o.type, COALESCE(t.name, '')
		FROM order_items i
		JOIN orders o ON o.id = i.order_id
		LEFT JOIN dining_tables t ON t.id = o.table_id
		WHERE i.status IN ('pending', 'cooking', 'ready') AND o.status <> 'cancelled'
		ORDER BY i.created_at, i.id`)
	return list, translate(err, "廚房清單")
}
