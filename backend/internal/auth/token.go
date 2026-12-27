package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// NewToken 產生登入工作階段的隨機權杖(至少 128 位元亂數)。
//
// 一定要用 crypto/rand;math/rand 的結果可以被預測。
func NewToken() string { return rand.Text() }

// HashToken 是資料庫裡實際儲存的值。
// 資料庫(或備份)外洩時,攻擊者拿到雜湊也無法拿來登入。
// 權杖本身是高亂度亂數,所以用一次 SHA-256 就夠,不需要像密碼那樣算很多次。
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NewSetupCode 產生首次設定用的代碼,格式 XXXX-XXXX。
func NewSetupCode() string {
	code := rand.Text()[:8] // 字元集是 A–Z 與 2–7,沒有容易混淆的 0、1
	return code[:4] + "-" + code[4:]
}

// NormalizeCode 忽略大小寫、空白與連字號,方便手動輸入。
func NormalizeCode(code string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
}

// NewTemporaryPassword 產生重設密碼用的臨時密碼。
func NewTemporaryPassword() string {
	return strings.ToLower(rand.Text()[:16])
}
