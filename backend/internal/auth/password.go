// Package auth 放登入需要的密碼學工具:密碼雜湊、隨機權杖、嘗試次數限制。
//
// 全部使用 Go 標準函式庫。不要自己發明密碼學演算法。
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
)

// DefaultIterations 是 PBKDF2-HMAC-SHA256 的建議次數(OWASP 建議 60 萬次)。
// 故意算很多次:使用者登入只多花零點幾秒,攻擊者猜密碼卻慢了幾十萬倍。
const DefaultIterations = 600_000

const (
	algorithm  = "pbkdf2-sha256"
	saltLength = 16
	keyLength  = 32
)

// Hasher 產生密碼雜湊。次數可調整,測試時用較小的值加快速度。
type Hasher struct {
	Iterations int
}

// Hash 把密碼轉成可儲存的字串:演算法$次數$鹽$雜湊
//
// 資料庫永遠不存原始密碼。每個密碼配一個隨機的「鹽」(salt),
// 兩個人用同樣的密碼,雜湊結果也不同,無法用預先算好的表格反查。
func (h Hasher) Hash(password string) (string, error) {
	salt := make([]byte, saltLength)
	rand.Read(salt) // Go 1.24 起 crypto/rand.Read 保證不會回傳錯誤

	key, err := pbkdf2.Key(sha256.New, password, salt, h.Iterations, keyLength)
	if err != nil {
		return "", fmt.Errorf("計算密碼雜湊: %w", err)
	}
	enc := base64.RawStdEncoding
	return fmt.Sprintf("%s$%d$%s$%s", algorithm, h.Iterations,
		enc.EncodeToString(salt), enc.EncodeToString(key)), nil
}

// VerifyPassword 檢查密碼是否符合儲存的雜湊。
// 次數與鹽都記在字串裡,所以日後調高次數,舊密碼仍可驗證。
func VerifyPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 4 || parts[0] != algorithm {
		return false
	}
	iterations, err := strconv.Atoi(parts[1])
	if err != nil || iterations < 1 || iterations > 10_000_000 {
		return false
	}
	enc := base64.RawStdEncoding
	salt, err := enc.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := enc.DecodeString(parts[3])
	if err != nil || len(want) == 0 {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iterations, len(want))
	if err != nil {
		return false
	}
	// 不能用 == 或 bytes.Equal:比較時間會隨「前面幾個 byte 相同」而變化,
	// 理論上可以被量測。ConstantTimeCompare 花的時間固定。
	return subtle.ConstantTimeCompare(got, want) == 1
}
