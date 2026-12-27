package realtime

import "testing"

func TestPublishReachesAllSubscribers(t *testing.T) {
	h := NewHub()
	a, cancelA := h.Subscribe()
	b, cancelB := h.Subscribe()
	defer cancelB()

	h.Publish("orders")
	if got := <-a; got != "orders" {
		t.Errorf("a 收到 %q", got)
	}
	if got := <-b; got != "orders" {
		t.Errorf("b 收到 %q", got)
	}

	cancelA()
	cancelA() // 重複取消不能 panic
	if _, ok := <-a; ok {
		t.Error("取消後 channel 應該關閉")
	}
}

func TestSlowSubscriberDoesNotBlock(t *testing.T) {
	h := NewHub()
	_, cancel := h.Subscribe()
	defer cancel()
	// 沒有人讀取,超過緩衝後仍必須立刻返回(否則這個測試會卡住直到逾時)。
	for range subscriberBuffer * 3 {
		h.Publish("orders")
	}
}

func TestClose(t *testing.T) {
	h := NewHub()
	ch, cancel := h.Subscribe()
	h.Close()
	cancel() // Close 之後取消也不能 panic
	if _, ok := <-ch; ok {
		t.Error("Close 後 channel 應該關閉")
	}
	late, _ := h.Subscribe()
	if _, ok := <-late; ok {
		t.Error("Close 後的新訂閱應立即關閉")
	}
	h.Publish("orders")
}
