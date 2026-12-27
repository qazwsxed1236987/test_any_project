// 練習 21:密碼雜湊   (完成後  .\learn.ps1 check 21)
package ex21

// Iterations 練習用的次數。正式系統要高很多(例如 60 萬)。
const Iterations = 1000

// NewSalt 回傳 16 bytes 的隨機鹽。提示:crypto/rand 的 rand.Read。
func NewSalt() []byte {
	// TODO
	return nil
}

// Hash 用 PBKDF2-HMAC-SHA256 計算長度 32 的雜湊。
// 提示:pbkdf2.Key(sha256.New, password, salt, Iterations, 32)
func Hash(password string, salt []byte) ([]byte, error) {
	// TODO
	return nil, nil
}

// Verify 檢查密碼是否符合。請用固定時間比較(crypto/subtle)。
func Verify(password string, salt, want []byte) bool {
	// TODO
	return false
}
