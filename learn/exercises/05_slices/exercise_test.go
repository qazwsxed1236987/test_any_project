package ex05

import (
	"slices"
	"testing"
)

func TestSum(t *testing.T) {
	if got := Sum([]int{35, 40, 140}); got != 215 {
		t.Errorf("Sum = %d,預期 215", got)
	}
	if got := Sum(nil); got != 0 {
		t.Errorf("Sum(nil) = %d", got)
	}
}

func TestAtLeast(t *testing.T) {
	if got := AtLeast([]int{35, 140, 20, 40}, 35); !slices.Equal(got, []int{35, 140, 40}) {
		t.Errorf("AtLeast = %v", got)
	}
	if got := AtLeast([]int{1}, 100); got == nil || len(got) != 0 {
		t.Errorf("沒有符合時應回傳空 slice,得到 %#v", got)
	}
}

func TestRaised(t *testing.T) {
	original := []int{35, 40}
	if got := Raised(original, 5); !slices.Equal(got, []int{40, 45}) {
		t.Errorf("Raised = %v", got)
	}
	if !slices.Equal(original, []int{35, 40}) {
		t.Errorf("傳入的 slice 被改掉了: %v", original)
	}
}
