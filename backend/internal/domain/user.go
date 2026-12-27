package domain

import (
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Role 是使用者角色,決定能做哪些事。
type Role string

const (
	RoleAdmin   Role = "admin"   // 店長:全部功能,含菜單、報表、帳號、備份
	RoleStaff   Role = "staff"   // 外場:座位、點餐、結帳、廚房
	RoleKitchen Role = "kitchen" // 廚房:只看廚房畫面與更新製作進度
)

// Valid 回報是否為支援的角色。
func (r Role) Valid() bool {
	return r == RoleAdmin || r == RoleStaff || r == RoleKitchen
}

// User 是一個可登入的帳號。
type User struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	Role        Role      `json:"role"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"createdAt"`
	// json:"-" 保證密碼雜湊永遠不會被輸出到 API 回應。
	PasswordHash string `json:"-"`
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

// NormalizeUsername 讓 "Amy " 和 "amy" 被視為同一個帳號。
func NormalizeUsername(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// Validate 檢查並整理帳號欄位。
func (u *User) Validate() error {
	u.Username = NormalizeUsername(u.Username)
	u.DisplayName = strings.TrimSpace(u.DisplayName)
	if !usernamePattern.MatchString(u.Username) {
		return Invalid("帳號需為 3 到 32 個英文小寫、數字或 . _ -")
	}
	if n := utf8.RuneCountInString(u.DisplayName); n < 1 || n > 20 {
		return Invalid("顯示名稱需為 1 到 20 個字")
	}
	if !u.Role.Valid() {
		return Invalid("不支援的角色")
	}
	return nil
}

const (
	MinPasswordLength = 8
	maxPasswordBytes  = 128 // 上限避免有人送超長密碼拖垮伺服器
)

// 最常被猜中的密碼,直接拒絕。
var commonPasswords = []string{"password", "12345678", "123456789", "1234567890", "11111111", "00000000", "qwertyui", "abcd1234"}

// ValidatePassword 檢查密碼強度。
//
// 重點放在「長度」與「不要太常見」,而不是強迫混用符號:
// 長的密碼比短而複雜的密碼更難猜,也比較好記。
func ValidatePassword(username, password string) error {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return Invalid("密碼至少需要 %d 個字", MinPasswordLength)
	}
	if len(password) > maxPasswordBytes {
		return Invalid("密碼太長")
	}
	lower := strings.ToLower(password)
	if lower == NormalizeUsername(username) || slices.Contains(commonPasswords, lower) {
		return Invalid("這個密碼太容易被猜到,請換一個")
	}
	return nil
}
