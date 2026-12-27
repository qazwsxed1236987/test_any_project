// Package domain 放「小吃店」的核心資料型別與商業規則。
//
// 這一層刻意不 import database/sql 或 net/http:
// 規則(例如「已結帳的訂單不能取消」)和資料存在哪、用什麼協定傳輸無關,
// 因此可以不開資料庫、不開伺服器就直接做單元測試。
package domain

import (
	"errors"
	"fmt"
)

// 「呼叫端可以處理」的錯誤分類(sentinel error)。
// 其他沒有被分類的錯誤一律視為系統內部錯誤。
var (
	ErrInvalid      = errors.New("invalid input")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrUnauthorized = errors.New("unauthorized")      // 沒登入或帳密錯誤
	ErrForbidden    = errors.New("forbidden")         // 已登入但權限不足
	ErrTooMany      = errors.New("too many requests") // 嘗試太多次
)

// Error 把「錯誤分類」和「給使用者看的訊息」綁在一起。
//
// 因為實作了 Unwrap,呼叫端可以用 errors.Is(err, domain.ErrNotFound) 判斷分類,
// 而 err.Error() 仍然是乾淨的中文訊息。
type Error struct {
	Kind    error
	Message string
}

func (e *Error) Error() string { return e.Message }

// Unwrap 讓 errors.Is / errors.As 能往下看到 Kind。
func (e *Error) Unwrap() error { return e.Kind }

// Invalid 代表輸入資料不合法(HTTP 400)。
func Invalid(format string, args ...any) error {
	return &Error{Kind: ErrInvalid, Message: fmt.Sprintf(format, args...)}
}

// NotFound 代表找不到資料(HTTP 404)。
func NotFound(format string, args ...any) error {
	return &Error{Kind: ErrNotFound, Message: fmt.Sprintf(format, args...)}
}

// Conflict 代表與目前狀態衝突(HTTP 409),例如同一桌重複開單。
func Conflict(format string, args ...any) error {
	return &Error{Kind: ErrConflict, Message: fmt.Sprintf(format, args...)}
}

// Unauthorized 代表需要登入(HTTP 401)。
func Unauthorized(format string, args ...any) error {
	return &Error{Kind: ErrUnauthorized, Message: fmt.Sprintf(format, args...)}
}

// Forbidden 代表權限不足(HTTP 403)。
func Forbidden(format string, args ...any) error {
	return &Error{Kind: ErrForbidden, Message: fmt.Sprintf(format, args...)}
}

// TooMany 代表嘗試次數過多(HTTP 429)。
func TooMany(format string, args ...any) error {
	return &Error{Kind: ErrTooMany, Message: fmt.Sprintf(format, args...)}
}
