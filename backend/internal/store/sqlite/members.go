package sqlite

import (
	"context"
	"database/sql"
	"time"

	"snackpos/internal/domain"
)

// 點數餘額在查詢時由紀錄加總。沒有任何紀錄時 SUM 會回 NULL,要換成 0。
const memberSelect = `
	SELECT m.id, m.phone, m.name, m.created_at,
		COALESCE((SELECT SUM(e.points) FROM point_entries e WHERE e.member_id = m.id), 0)
	FROM members m`

func scanMember(s scanner) (domain.Member, error) {
	var (
		m         domain.Member
		createdAt int64
	)
	err := s.Scan(&m.ID, &m.Phone, &m.Name, &createdAt, &m.Points)
	m.CreatedAt = time.Unix(createdAt, 0)
	return m, err
}

// memberMatches 的參數依序是:整理後的號碼、整理後的號碼、原本輸入的文字。
//
// 用 instr 而不是 LIKE:LIKE 會把輸入的 % 和 _ 當成萬用字元。
// 找空字串時 instr 回 1,所以沒有輸入文字時會符合全部會員。
// 但只輸入「-」時,整理後的號碼也會是空字串,這時不能拿來比對。
const memberMatches = ` WHERE (? <> '' AND instr(m.phone, ?) > 0) OR instr(lower(m.name), lower(?)) > 0`

// SearchMembers 用手機號碼或稱呼的一部分找會員。
func (q *queries) SearchMembers(ctx context.Context, keyword string, limit int) (domain.MemberList, error) {
	var (
		list  domain.MemberList
		phone = domain.NormalizePhone(keyword)
		err   error
	)
	list.Members, err = collect(ctx, q.db, scanMember,
		memberSelect+memberMatches+` ORDER BY m.id DESC LIMIT ?`, phone, phone, keyword, limit)
	if err != nil {
		return list, translate(err, "會員")
	}
	err = q.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM members m`+memberMatches, phone, phone, keyword).Scan(&list.Total)
	return list, translate(err, "會員人數")
}

// MemberSummary 回傳會員人數、還沒用掉的總點數,以及照 rule 可以折抵幾元。
//
// 先算出每位會員的餘額,再各自換算可以折幾次。不能把點數全部加起來再換算:
// 每 10 點才能折抵時,兩位會員各有 5 點並不能合起來用。
func (q *queries) MemberSummary(ctx context.Context, rule domain.LoyaltyRule) (domain.MemberSummary, error) {
	var (
		s     domain.MemberSummary
		times int // 全部會員合計可以折抵幾次(SQLite 的整數相除會捨去小數)
	)
	err := q.db.QueryRowContext(ctx, `
		SELECT COUNT(*), COALESCE(SUM(balance), 0), COALESCE(SUM(balance / ?), 0)
		FROM (
			SELECT COALESCE(SUM(e.points), 0) AS balance
			FROM members m LEFT JOIN point_entries e ON e.member_id = m.id
			GROUP BY m.id
		)`, rule.RedeemPoints).Scan(&s.Members, &s.Points, &times)
	s.Worth = times * rule.RedeemAmount
	return s, translate(err, "會員總計")
}

// GetMember 以 ID 查會員。
func (q *queries) GetMember(ctx context.Context, id int64) (domain.Member, error) {
	m, err := scanMember(q.db.QueryRowContext(ctx, memberSelect+` WHERE m.id = ?`, id))
	return m, translate(err, "會員")
}

// GetMemberByPhone 以完整的手機號碼查會員。
func (q *queries) GetMemberByPhone(ctx context.Context, phone string) (domain.Member, error) {
	m, err := scanMember(q.db.QueryRowContext(ctx, memberSelect+` WHERE m.phone = ?`, phone))
	return m, translate(err, "會員")
}

// CreateMember 新增會員並回填 ID。
func (q *queries) CreateMember(ctx context.Context, m *domain.Member) error {
	res, err := q.db.ExecContext(ctx,
		`INSERT INTO members (phone, name, created_at) VALUES (?, ?, ?)`,
		m.Phone, m.Name, m.CreatedAt.Unix())
	if err != nil {
		return translate(err, "手機號碼")
	}
	m.ID, err = res.LastInsertId()
	return err
}

// UpdateMember 更新手機號碼與稱呼。
func (q *queries) UpdateMember(ctx context.Context, m domain.Member) error {
	res, err := q.db.ExecContext(ctx,
		`UPDATE members SET phone = ?, name = ? WHERE id = ?`, m.Phone, m.Name, m.ID)
	if err != nil {
		return translate(err, "手機號碼")
	}
	return requireAffected(res, "會員")
}

// DeleteMember 刪除會員。
//
// 外鍵設定會一起處理相關資料:點數紀錄刪除(CASCADE),訂單保留但不再連到會員(SET NULL)。
func (q *queries) DeleteMember(ctx context.Context, id int64) error {
	res, err := q.db.ExecContext(ctx, `DELETE FROM members WHERE id = ?`, id)
	if err != nil {
		return translate(err, "會員")
	}
	return requireAffected(res, "會員")
}

// AddPointEntry 新增一筆點數紀錄。
func (q *queries) AddPointEntry(ctx context.Context, e domain.PointEntry) error {
	userID := sql.NullInt64{Int64: e.UserID, Valid: e.UserID != 0}
	_, err := q.db.ExecContext(ctx, `
		INSERT INTO point_entries (member_id, order_id, user_id, kind, points, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.MemberID, e.OrderID, userID, e.Kind, e.Points, e.Reason, e.CreatedAt.Unix())
	return translate(err, "點數紀錄")
}

// ListPointEntries 回傳某位會員最近的點數紀錄。
func (q *queries) ListPointEntries(ctx context.Context, memberID int64, limit int) ([]domain.PointEntry, error) {
	list, err := collect(ctx, q.db, func(s scanner) (domain.PointEntry, error) {
		var (
			e         domain.PointEntry
			orderDate string
			orderSeq  int
			createdAt int64
		)
		err := s.Scan(&e.ID, &e.MemberID, &e.OrderID, &orderDate, &orderSeq, &e.Username, &e.DisplayName, &e.Kind, &e.Points, &e.Reason, &createdAt)
		if e.OrderID != nil {
			e.OrderName = orderDate + " " + domain.FormatNumber(orderSeq) // 單號每天重新編號,要和日期一起看
		}
		e.CreatedAt = time.Unix(createdAt, 0)
		return e, err
	}, `
		SELECT e.id, e.member_id, e.order_id, COALESCE(o.order_date, ''), COALESCE(o.seq, 0),
			COALESCE(u.username, ''), COALESCE(u.display_name, ''), e.kind, e.points, e.reason, e.created_at
		FROM point_entries e
		LEFT JOIN orders o ON o.id = e.order_id
		LEFT JOIN users u ON u.id = e.user_id
		WHERE e.member_id = ?
		ORDER BY e.id DESC LIMIT ?`, memberID, limit)
	return list, translate(err, "點數紀錄")
}

// CountPointEntries 回傳某位會員的點數紀錄總筆數。
func (q *queries) CountPointEntries(ctx context.Context, memberID int64) (int, error) {
	var n int
	err := q.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM point_entries WHERE member_id = ?`, memberID).Scan(&n)
	return n, translate(err, "點數紀錄")
}

// GetLoyaltyRule 讀取集點方案。
func (q *queries) GetLoyaltyRule(ctx context.Context) (domain.LoyaltyRule, error) {
	var r domain.LoyaltyRule
	err := q.db.QueryRowContext(ctx, `
		SELECT earning, redeeming, spend_per_point, redeem_points, redeem_amount
		FROM loyalty_rules WHERE id = 1`).
		Scan(&r.Earning, &r.Redeeming, &r.SpendPerPoint, &r.RedeemPoints, &r.RedeemAmount)
	return r, translate(err, "集點方案")
}

// UpdateLoyaltyRule 更新集點方案。
func (q *queries) UpdateLoyaltyRule(ctx context.Context, r domain.LoyaltyRule) error {
	res, err := q.db.ExecContext(ctx, `
		UPDATE loyalty_rules
		SET earning = ?, redeeming = ?, spend_per_point = ?, redeem_points = ?, redeem_amount = ?
		WHERE id = 1`,
		r.Earning, r.Redeeming, r.SpendPerPoint, r.RedeemPoints, r.RedeemAmount)
	if err != nil {
		return translate(err, "集點方案")
	}
	return requireAffected(res, "集點方案")
}
