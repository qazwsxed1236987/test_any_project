package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Member 是一位集點會員。只收手機號碼與稱呼,用不到的個資就不收。
type Member struct {
	ID        int64     `json:"id"`
	Phone     string    `json:"phone"`
	Name      string    `json:"name"`
	Points    int       `json:"points"` // 由點數紀錄加總而來,不能直接修改
	CreatedAt time.Time `json:"createdAt"`
}

var mobilePattern = regexp.MustCompile(`^09[0-9]{8}$`)

// NormalizePhone 讓「0912-345 678」和「0912345678」被視為同一支號碼。
func NormalizePhone(phone string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '-' || unicode.IsSpace(r):
			return -1 // 回傳負數代表拿掉這個字
		case r >= '０' && r <= '９':
			return r - '０' + '0' // 中文輸入法可能打出全形數字
		}
		return r
	}, phone)
}

// ParsePhone 整理並檢查手機號碼。
func ParsePhone(phone string) (string, error) {
	phone = NormalizePhone(phone)
	if !mobilePattern.MatchString(phone) {
		return "", Invalid("手機號碼需為 09 開頭的 10 個數字")
	}
	return phone, nil
}

// Validate 檢查並整理會員欄位。
func (m *Member) Validate() error {
	phone, err := ParsePhone(m.Phone)
	if err != nil {
		return err
	}
	m.Phone = phone
	m.Name = strings.TrimSpace(m.Name)
	if n := utf8.RuneCountInString(m.Name); n < 1 || n > 20 {
		return Invalid("稱呼需為 1 到 20 個字")
	}
	return nil
}

// MemberList 是搜尋會員的結果。人數多時只列出一部分,Total 是符合條件的總人數。
type MemberList struct {
	Members []Member `json:"members"`
	Total   int      `json:"total"`
}

// MemberSummary 是全部會員的總計,店長改集點方案前用來估算影響。
type MemberSummary struct {
	Members int `json:"members"`
	Points  int `json:"points"` // 所有會員手上還沒用掉的點數
	Worth   int `json:"worth"`  // 這些點數最多可以折抵幾元
}

// PointKind 是點數增減的原因。
type PointKind string

const (
	PointEarn   PointKind = "earn"   // 消費集點
	PointRedeem PointKind = "redeem" // 結帳折抵
	PointAdjust PointKind = "adjust" // 店長手動調整
)

// PointEntry 是一筆點數增減紀錄。
type PointEntry struct {
	ID        int64     `json:"id"`
	MemberID  int64     `json:"memberId"`
	OrderID   *int64    `json:"orderId"`   // 手動調整沒有訂單,所以用指標表示「可以沒有值」
	OrderName string    `json:"orderName"` // 顯示用的營業日與單號,例如 2026-12-01 003
	Kind      PointKind `json:"kind"`
	Points    int       `json:"points"` // 增加是正數,減少是負數
	Reason    string    `json:"reason"`

	// 操作的帳號。0 代表不是由登入的帳號操作。
	// 顯示名稱可以重複,所以讀出來時連帳號一起附上,才分得出是誰。
	UserID      int64  `json:"-"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`

	CreatedAt time.Time `json:"createdAt"`
}

// PointHistory 是一位會員和他最近的點數紀錄。紀錄很多時只列出一部分,Total 是總筆數。
type PointHistory struct {
	Member  Member       `json:"member"`
	Entries []PointEntry `json:"entries"`
	Total   int          `json:"total"`
}

// MaxPointAdjustment 是一次手動調整的點數上限,避免多打幾個 0。
const MaxPointAdjustment = 10_000

// PointAdjustment 是店長手動調整點數的內容。
type PointAdjustment struct {
	Points int    `json:"points"` // 增加是正數,扣除是負數
	Reason string `json:"reason"`
}

// Validate 檢查並整理調整內容。balance 是會員目前的點數。
func (a *PointAdjustment) Validate(balance int) error {
	a.Reason = strings.TrimSpace(a.Reason)
	if a.Points == 0 || a.Points < -MaxPointAdjustment || a.Points > MaxPointAdjustment {
		return Invalid("一次可增加或扣除 1 到 %d 點", MaxPointAdjustment)
	}
	if n := utf8.RuneCountInString(a.Reason); n < 1 || n > 50 {
		return Invalid("請寫下調整原因(1 到 50 個字)")
	}
	if balance+a.Points < 0 {
		return Conflict("點數不足,目前剩 %d 點", balance)
	}
	return nil
}
