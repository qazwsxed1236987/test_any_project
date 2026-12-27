package ex06

import (
	"maps"
	"testing"
)

func TestCountDishes(t *testing.T) {
	got := CountDishes([]string{"飯", "麵", "飯", "飯"})
	if want := map[string]int{"飯": 3, "麵": 1}; !maps.Equal(got, want) {
		t.Errorf("CountDishes = %v,預期 %v", got, want)
	}
}

func TestBestSeller(t *testing.T) {
	if got := BestSeller(map[string]int{"tea": 2, "rice": 9, "soup": 3}); got != "rice" {
		t.Errorf("BestSeller = %q,預期 rice", got)
	}
	for range 50 { // 重複多次,抓出依賴隨機順序的寫法
		if got := BestSeller(map[string]int{"c": 5, "a": 5, "b": 5}); got != "a" {
			t.Fatalf("同數量時應回傳 a,得到 %q", got)
		}
	}
	if got := BestSeller(nil); got != "" {
		t.Errorf("空 map 應回傳空字串,得到 %q", got)
	}
}
