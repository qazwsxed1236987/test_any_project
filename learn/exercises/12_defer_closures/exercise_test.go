package ex12

import (
	"slices"
	"testing"
)

func TestNewTicket(t *testing.T) {
	a, b := NewTicket(0), NewTicket(100)
	for _, c := range []struct{ got, want int }{{a(), 1}, {a(), 2}, {b(), 101}, {a(), 3}} {
		if c.got != c.want {
			t.Errorf("取號 = %d,預期 %d", c.got, c.want)
		}
	}
}

func TestApplyAll(t *testing.T) {
	minus10 := func(n int) int { return n - 10 }
	half := func(n int) int { return n / 2 }
	if got := ApplyAll(100, []func(int) int{minus10, half}); got != 45 {
		t.Errorf("ApplyAll = %d,預期 45", got)
	}
	if got := ApplyAll(100, nil); got != 100 {
		t.Errorf("沒有規則時應維持 100,得到 %d", got)
	}
}

func TestCleanup(t *testing.T) {
	if got := Cleanup([]string{"a", "b", "c"}); !slices.Equal(got, []string{"c", "b", "a"}) {
		t.Errorf("Cleanup = %v", got)
	}
}
