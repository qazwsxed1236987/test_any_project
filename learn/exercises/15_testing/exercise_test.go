package ex15

import "testing"

func TestServiceFee(t *testing.T) {
	tests := []struct {
		name          string
		total, guests int
		want          int
	}{
		{"小桌不收", 1000, 5, 0},
		{"六人以上收一成", 1000, 6, 100},
		{"小數捨去", 999, 8, 99},
		{"金額為負視為零", -500, 10, 0},
		// 在這裡加上你自己的情境
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ServiceFee(tt.total, tt.guests); got != tt.want {
				t.Errorf("ServiceFee(%d, %d) = %d,預期 %d", tt.total, tt.guests, got, tt.want)
			}
		})
	}
}
