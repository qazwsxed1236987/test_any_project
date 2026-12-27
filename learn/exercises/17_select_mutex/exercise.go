// 練習 17:Mutex   (完成後  .\learn.ps1 check 17)
package ex17

import "sync"

// Stock 是可以被多台平板同時操作的庫存。
type Stock struct {
	mu   sync.Mutex
	left map[string]int
}

// NewStock 用初始庫存建立 Stock。請複製一份 map,不要直接持有傳入的那個。
func NewStock(initial map[string]int) *Stock {
	// TODO
	return &Stock{}
}

// Take 取走一份。有庫存回傳 true,沒有回傳 false。
// 「檢查」和「扣除」必須在同一次上鎖內完成。
func (s *Stock) Take(name string) bool {
	// TODO
	return false
}

// Left 回傳剩餘數量。讀取也要上鎖。
func (s *Stock) Left(name string) int {
	// TODO
	return 0
}
