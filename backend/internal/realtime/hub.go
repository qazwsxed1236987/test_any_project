// Package realtime 是記憶體內的發布/訂閱中心,
// 讓一台平板送單後,廚房與櫃台畫面能立刻更新。
package realtime

import "sync"

// subscriberBuffer 是每位訂閱者 channel 的緩衝大小。
const subscriberBuffer = 16

// Hub 管理所有訂閱者。零值不可用,請用 NewHub。
type Hub struct {
	mu     sync.Mutex // 保護下面兩個欄位:map 不能被多個 goroutine 同時讀寫
	subs   map[chan string]struct{}
	closed bool
}

// NewHub 建立 Hub。
func NewHub() *Hub {
	return &Hub{subs: make(map[chan string]struct{})}
}

// Subscribe 回傳接收事件的唯讀 channel,以及取消訂閱的函式。
// channel 被關閉代表訂閱結束。cancel 可安全地重複呼叫。
func (h *Hub) Subscribe() (events <-chan string, cancel func()) {
	ch := make(chan string, subscriberBuffer)

	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(ch)
		return ch, func() {}
	}
	h.subs[ch] = struct{}{} // struct{} 不佔空間,常用 map[T]struct{} 當集合

	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, ok := h.subs[ch]; ok {
			delete(h.subs, ch)
			close(ch)
		}
	}
}

// Publish 把事件送給所有訂閱者,永遠不會阻塞。
//
// 某個訂閱者的緩衝滿了(例如平板網路很慢)就丟掉這則事件:
// 事件只是「請重新抓資料」的提示,緩衝裡還有未處理的事件,
// 前端收到任何一則都會重抓,所以不會漏資料,也不會拖慢下單。
func (h *Hub) Publish(topic string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- topic:
		default:
		}
	}
}

// Close 結束所有訂閱,伺服器關閉時呼叫。
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	for ch := range h.subs {
		delete(h.subs, ch)
		close(ch)
	}
}
