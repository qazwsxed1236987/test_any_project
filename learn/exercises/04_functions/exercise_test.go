package ex04

import "testing"

func TestChange(t *testing.T) {
	if got, err := Change(240, 500); got != 260 || err != nil {
		t.Errorf("Change(240, 500) = %d, %v", got, err)
	}
	if got, err := Change(100, 100); got != 0 || err != nil {
		t.Errorf("Change(100, 100) = %d, %v", got, err)
	}
	if got, err := Change(240, 100); got != 0 || err == nil {
		t.Errorf("金額不足時應回傳 0 與錯誤,得到 %d, %v", got, err)
	}
}

func TestAverage(t *testing.T) {
	if got, err := Average(10, 20, 35); got != 21 || err != nil {
		t.Errorf("Average = %d, %v,預期 21", got, err)
	}
	if _, err := Average(); err == nil {
		t.Error("沒有數字時應回傳錯誤(否則會除以零)")
	}
}
