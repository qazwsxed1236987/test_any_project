// 練習 17 參考解答
package ex17

import (
	"maps"
	"sync"
)

// Stock 是庫存。
type Stock struct {
	mu   sync.Mutex
	left map[string]int
}

// NewStock 建立庫存。
func NewStock(initial map[string]int) *Stock {
	left := make(map[string]int, len(initial))
	maps.Copy(left, initial)
	return &Stock{left: left}
}

// Take 取走一份。
func (s *Stock) Take(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.left[name] <= 0 {
		return false
	}
	s.left[name]--
	return true
}

// Left 回傳剩餘數量。
func (s *Stock) Left(name string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.left[name]
}
