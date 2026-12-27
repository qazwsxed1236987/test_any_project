package ex09

import "testing"

func TestFinal(t *testing.T) {
	tests := []struct {
		name  string
		total int
		d     Discount
		want  int
	}{
		{"沒有折扣", 200, nil, 200},
		{"九折", 200, Percent{Off: 10}, 180},
		{"九折捨去", 55, Percent{Off: 10}, 49},
		{"折 30", 200, Fixed{Amount: 30}, 170},
		{"折到負數", 20, Fixed{Amount: 30}, 0},
	}
	for _, tt := range tests {
		if got := Final(tt.total, tt.d); got != tt.want {
			t.Errorf("%s: %d,預期 %d", tt.name, got, tt.want)
		}
	}
}
