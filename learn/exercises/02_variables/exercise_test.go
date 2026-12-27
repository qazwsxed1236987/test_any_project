package ex02

import "testing"

func TestBill(t *testing.T) {
	if got := Bill(2, 1); got != 100 {
		t.Errorf("Bill(2, 1) = %d,預期 100", got)
	}
	if got := Bill(0, 3); got != 90 {
		t.Errorf("Bill(0, 3) = %d,預期 90", got)
	}
}

func TestLabel(t *testing.T) {
	if got := Label("滷肉飯", 35); got != "滷肉飯:35元" {
		t.Errorf("Label = %q,預期 %q", got, "滷肉飯:35元")
	}
}

func TestCharCount(t *testing.T) {
	if got := CharCount("牛肉麵A"); got != 4 {
		t.Errorf("CharCount = %d,預期 4", got)
	}
}
