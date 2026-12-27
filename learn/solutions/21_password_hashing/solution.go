// 練習 21 參考解答
package ex21

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
)

// Iterations 練習用的次數。
const Iterations = 1000

// NewSalt 產生隨機鹽。
func NewSalt() []byte {
	salt := make([]byte, 16)
	rand.Read(salt)
	return salt
}

// Hash 計算雜湊。
func Hash(password string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, Iterations, 32)
}

// Verify 驗證密碼。
func Verify(password string, salt, want []byte) bool {
	got, err := Hash(password, salt)
	if err != nil {
		return false
	}
	// 長度不同時 ConstantTimeCompare 直接回 0
	return subtle.ConstantTimeCompare(got, want) == 1
}
