package ex13

import (
	"slices"
	"testing"
)

type money int

func TestSum(t *testing.T) {
	if got := Sum([]money{35, 40}); got != 75 {
		t.Errorf("Sum = %v,預期 75", got)
	}
	if got := Sum([]float64{1.5, 2}); got != 3.5 {
		t.Errorf("Sum = %v,預期 3.5", got)
	}
}

func TestGroupBy(t *testing.T) {
	got := GroupBy([]int{1, 2, 3, 4, 5}, func(n int) string {
		if n%2 == 0 {
			return "even"
		}
		return "odd"
	})
	if !slices.Equal(got["odd"], []int{1, 3, 5}) || !slices.Equal(got["even"], []int{2, 4}) {
		t.Errorf("GroupBy = %v", got)
	}
}
