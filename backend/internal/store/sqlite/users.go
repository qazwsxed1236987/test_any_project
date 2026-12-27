package sqlite

import (
	"context"
	"time"

	"snackpos/internal/domain"
)

const userColumns = `u.id, u.username, u.display_name, u.role, u.password_hash, u.active, u.created_at`

func scanUser(s scanner) (domain.User, error) {
	var (
		u         domain.User
		createdAt int64
	)
	err := s.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.PasswordHash, &u.Active, &createdAt)
	u.CreatedAt = time.Unix(createdAt, 0)
	return u, err
}

// CountUsers 回傳帳號數量(0 代表需要首次設定)。
func (q *queries) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := q.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n)
	return n, translate(err, "帳號")
}

// ListUsers 依建立順序回傳帳號。
func (q *queries) ListUsers(ctx context.Context) ([]domain.User, error) {
	list, err := collect(ctx, q.db, scanUser, `SELECT `+userColumns+` FROM users u ORDER BY u.id`)
	return list, translate(err, "帳號")
}

// GetUser 以 ID 查帳號。
func (q *queries) GetUser(ctx context.Context, id int64) (domain.User, error) {
	u, err := scanUser(q.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users u WHERE u.id = ?`, id))
	return u, translate(err, "帳號")
}

// GetUserByName 以帳號名稱查詢。
func (q *queries) GetUserByName(ctx context.Context, username string) (domain.User, error) {
	u, err := scanUser(q.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users u WHERE u.username = ?`, username))
	return u, translate(err, "帳號")
}

// CreateUser 新增帳號並回填 ID。
func (q *queries) CreateUser(ctx context.Context, u *domain.User) error {
	res, err := q.db.ExecContext(ctx, `
		INSERT INTO users (username, display_name, role, password_hash, active, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		u.Username, u.DisplayName, u.Role, u.PasswordHash, u.Active, u.CreatedAt.Unix())
	if err != nil {
		return translate(err, "帳號名稱")
	}
	u.ID, err = res.LastInsertId()
	return err
}

// UpdateUser 更新帳號資料(帳號名稱不可改)。
func (q *queries) UpdateUser(ctx context.Context, u domain.User) error {
	res, err := q.db.ExecContext(ctx,
		`UPDATE users SET display_name = ?, role = ?, password_hash = ?, active = ? WHERE id = ?`,
		u.DisplayName, u.Role, u.PasswordHash, u.Active, u.ID)
	if err != nil {
		return translate(err, "帳號")
	}
	return requireAffected(res, "帳號")
}

// CreateSession 儲存登入工作階段。
func (q *queries) CreateSession(ctx context.Context, tokenHash string, userID int64, expires time.Time) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		tokenHash, userID, expires.Unix())
	return translate(err, "登入狀態")
}

// SessionUser 找出權杖對應、未過期且啟用中的帳號。
func (q *queries) SessionUser(ctx context.Context, tokenHash string, now time.Time) (domain.User, error) {
	u, err := scanUser(q.db.QueryRowContext(ctx, `
		SELECT `+userColumns+`
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ? AND u.active = 1`,
		tokenHash, now.Unix()))
	return u, translate(err, "登入狀態")
}

// DeleteSession 登出單一工作階段。
func (q *queries) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := q.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return translate(err, "登入狀態")
}

// DeleteUserSessions 登出某帳號的所有裝置;keepHash 非空時保留那一個。
func (q *queries) DeleteUserSessions(ctx context.Context, userID int64, keepHash string) error {
	_, err := q.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?`, userID, keepHash)
	return translate(err, "登入狀態")
}

// DeleteExpiredSessions 清掉過期紀錄。
func (q *queries) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := q.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix())
	return translate(err, "登入狀態")
}

// DeleteAllSessions 讓所有人重新登入(還原備份後使用)。
func (s *Store) DeleteAllSessions(ctx context.Context) error {
	_, err := s.conn.ExecContext(ctx, `DELETE FROM sessions`)
	return translate(err, "登入狀態")
}
