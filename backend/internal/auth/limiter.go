package auth

import (
	"sync"
	"time"
)

// Limiter 限制「同一個對象在一段時間內能嘗試幾次」,用來擋暴力猜密碼。
//
// 資料只放記憶體,伺服器重啟就歸零;對單機小系統足夠。
type Limiter struct {
	max    int
	window time.Duration

	mu      sync.Mutex
	entries map[string]*attempts
}

type attempts struct {
	count int
	reset time.Time // 到這個時間後重新計算
}

// NewLimiter 建立限制器:window 時間內最多 max 次。
func NewLimiter(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, entries: make(map[string]*attempts)}
}

// Take 記錄一次嘗試,回傳是否仍在額度內。
//
// 「檢查」和「計數」在同一次上鎖內完成;若分成兩步,
// 同時送出大量請求就能在計數更新前全部通過。
func (l *Limiter) Take(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	// 順手清掉過期紀錄,避免 map 無限長大。
	if len(l.entries) > 1000 {
		for k, e := range l.entries {
			if !now.Before(e.reset) {
				delete(l.entries, k)
			}
		}
	}
	e := l.entries[key]
	if e == nil || !now.Before(e.reset) {
		e = &attempts{reset: now.Add(l.window)}
		l.entries[key] = e
	}
	if e.count >= l.max {
		return false
	}
	e.count++
	return true
}

// Reset 清除紀錄(登入成功後呼叫)。
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}
