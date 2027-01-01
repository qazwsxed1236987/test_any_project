package sqlite

import (
	"context"

	"snackpos/internal/domain"
)

// 所有報表查詢共用的過濾條件:只算已結帳,依結帳日歸帳。
const paidBetween = ` o.status = 'paid' AND o.paid_date BETWEEN ? AND ? `

// SalesReport 用 SQL 的 GROUP BY 做彙總:讓資料庫計算,不要把全部訂單載入 Go 再加總。
func (q *queries) SalesReport(ctx context.Context, from, to string) (domain.SalesReport, error) {
	r := domain.SalesReport{From: from, To: to}

	// COALESCE:沒有任何訂單時 SUM 會回 NULL,要換成 0。
	err := q.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(o.guests), 0), COALESCE(SUM(o.subtotal), 0),
			COALESCE(SUM(o.discount), 0), COALESCE(SUM(o.points_discount), 0),
			COALESCE(SUM(o.points_used), 0), COALESCE(SUM(o.points_earned), 0), COALESCE(SUM(o.total), 0)
		FROM orders o WHERE`+paidBetween, from, to).
		Scan(&r.Summary.Orders, &r.Summary.Guests, &r.Summary.Subtotal,
			&r.Summary.Discount, &r.Summary.PointsDiscount,
			&r.Summary.PointsUsed, &r.Summary.PointsEarned, &r.Summary.Revenue)
	if err != nil {
		return r, translate(err, "報表總計")
	}

	r.ByDay, err = collect(ctx, q.db, func(s scanner) (d domain.DaySales, err error) {
		err = s.Scan(&d.Date, &d.Orders, &d.Revenue)
		return d, err
	}, `SELECT o.paid_date, COUNT(*), SUM(o.total) FROM orders o WHERE`+paidBetween+
		`GROUP BY o.paid_date ORDER BY o.paid_date`, from, to)
	if err != nil {
		return r, translate(err, "每日報表")
	}

	r.ByHour, err = collect(ctx, q.db, func(s scanner) (h domain.HourSales, err error) {
		err = s.Scan(&h.Hour, &h.Orders, &h.Revenue)
		return h, err
	}, `SELECT o.paid_hour, COUNT(*), SUM(o.total) FROM orders o WHERE`+paidBetween+
		`GROUP BY o.paid_hour ORDER BY o.paid_hour`, from, to)
	if err != nil {
		return r, translate(err, "時段報表")
	}

	scanGroup := func(s scanner) (g domain.GroupSales, err error) {
		err = s.Scan(&g.Key, &g.Orders, &g.Revenue)
		return g, err
	}
	r.ByPayment, err = collect(ctx, q.db, scanGroup,
		`SELECT o.payment_method, COUNT(*), SUM(o.total) FROM orders o WHERE`+paidBetween+
			`GROUP BY o.payment_method ORDER BY SUM(o.total) DESC`, from, to)
	if err != nil {
		return r, translate(err, "付款方式報表")
	}
	r.ByType, err = collect(ctx, q.db, scanGroup,
		`SELECT o.type, COUNT(*), SUM(o.total) FROM orders o WHERE`+paidBetween+
			`GROUP BY o.type ORDER BY o.type`, from, to)
	if err != nil {
		return r, translate(err, "內用外帶報表")
	}

	const itemsFrom = ` FROM order_items i JOIN orders o ON o.id = i.order_id
		WHERE i.status <> 'cancelled' AND` + paidBetween

	r.ByCategory, err = collect(ctx, q.db, func(s scanner) (c domain.CategorySales, err error) {
		err = s.Scan(&c.Category, &c.Qty, &c.Amount)
		return c, err
	}, `SELECT i.category, SUM(i.qty), SUM(i.qty * i.unit_price)`+itemsFrom+
		`GROUP BY i.category ORDER BY 3 DESC, 1`, from, to)
	if err != nil {
		return r, translate(err, "分類報表")
	}

	r.ByItem, err = collect(ctx, q.db, func(s scanner) (i domain.ItemSales, err error) {
		err = s.Scan(&i.Name, &i.Category, &i.Qty, &i.Amount)
		return i, err
	}, `SELECT i.name, i.category, SUM(i.qty), SUM(i.qty * i.unit_price)`+itemsFrom+
		`GROUP BY i.name, i.category ORDER BY 4 DESC, 1`, from, to)
	if err != nil {
		return r, translate(err, "餐點報表")
	}
	return r, nil
}
