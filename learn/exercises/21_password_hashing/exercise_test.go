package ex21

import (
	"bytes"
	"crypto/pbkdf2"
	"crypto/sha256"
	"testing"
)

func TestNewSalt(t *testing.T) {
	a, b := NewSalt(), NewSalt()
	if len(a) != 16 || bytes.Equal(a, b) || bytes.Equal(a, make([]byte, 16)) {
		t.Errorf("鹽應為 16 bytes 且每次不同,得到 %x 與 %x", a, b)
	}
}

func TestHashAndVerify(t *testing.T) {
	salt := []byte("0123456789abcdef")
	want, err := pbkdf2.Key(sha256.New, "open-sesame", salt, Iterations, 32)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Hash("open-sesame", salt)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("Hash = %x, %v", got, err)
	}
	if !Verify("open-sesame", salt, want) {
		t.Error("正確密碼應通過")
	}
	if Verify("open-sesamf", salt, want) || Verify("open-sesame", []byte("another-salt----"), want) || Verify("open-sesame", salt, nil) {
		t.Error("錯誤的密碼、鹽或雜湊不應通過")
	}
}
