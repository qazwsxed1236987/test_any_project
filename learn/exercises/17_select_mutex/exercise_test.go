package ex17

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestStockConcurrent(t *testing.T) {
	for range 20 { // 重複多次,提高抓到競爭問題的機率
		initial := map[string]int{"egg": 10}
		s := NewStock(initial)
		initial["egg"] = 999 // 外面改自己的 map,不應影響 Stock

		var wg sync.WaitGroup
		var sold atomic.Int64
		for range 100 {
			wg.Go(func() {
				if s.Take("egg") {
					sold.Add(1)
				}
				s.Left("egg")
			})
		}
		wg.Wait()
		if sold.Load() != 10 || s.Left("egg") != 0 {
			t.Fatalf("賣出 %d、剩 %d,預期賣出 10、剩 0", sold.Load(), s.Left("egg"))
		}
	}
}
