package ex22

import (
	"bytes"
	"testing"
)

func TestSealOpen(t *testing.T) {
	key := bytes.Repeat([]byte{1}, 32)
	plain := []byte("sales report 12345")
	a, err := Seal(key, plain)
	if err != nil || len(a) <= len(plain) || bytes.Contains(a, plain) {
		t.Fatalf("Seal = %x, %v", a, err)
	}
	if b, _ := Seal(key, plain); bytes.Equal(a, b) {
		t.Error("每次密文應不同")
	}
	got, err := Open(key, a)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("Open = %q, %v", got, err)
	}
	if _, err := Open(bytes.Repeat([]byte{2}, 32), a); err == nil {
		t.Error("錯誤金鑰應失敗")
	}
	tampered := bytes.Clone(a)
	tampered[len(tampered)-1] ^= 1
	if _, err := Open(key, tampered); err == nil {
		t.Error("被改過的資料應失敗")
	}
	if _, err := Seal(bytes.Repeat([]byte{1}, 16), plain); err == nil {
		t.Error("本練習要求 32 bytes 金鑰(AES 也接受 16,所以要自己檢查)")
	}
}
