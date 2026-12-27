package ex03

import "testing"

func TestGift(t *testing.T) {
	for total, want := range map[int]string{0: "", 199: "", 200: "紅茶", 299: "紅茶", 300: "滷蛋", 900: "滷蛋"} {
		if got := Gift(total); got != want {
			t.Errorf("Gift(%d) = %q,預期 %q", total, got, want)
		}
	}
}

func TestSumTo(t *testing.T) {
	for n, want := range map[int]int{-3: 0, 0: 0, 1: 1, 10: 55, 100: 5050} {
		if got := SumTo(n); got != want {
			t.Errorf("SumTo(%d) = %d,預期 %d", n, got, want)
		}
	}
}

func TestPeriod(t *testing.T) {
	for hour, want := range map[int]string{10: "離峰", 11: "午餐", 13: "午餐", 14: "離峰", 17: "晚餐", 19: "晚餐", 20: "離峰"} {
		if got := Period(hour); got != want {
			t.Errorf("Period(%d) = %q,預期 %q", hour, got, want)
		}
	}
}
