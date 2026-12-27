// 第 17 課:select 與 sync.Mutex
package main

import (
	"fmt"
	"sync"
	"time"
)

// Counter 示範:多個 goroutine 同時改同一份資料會出錯(data race),要用鎖保護。
type Counter struct {
	mu   sync.Mutex
	sold map[string]int
}

// Add 用指標接收者:Mutex 不可以被複製
func (c *Counter) Add(item string) {
	c.mu.Lock()
	defer c.mu.Unlock() // 函式結束自動解鎖
	c.sold[item]++
}

func (c *Counter) Get(item string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sold[item]
}

func main() {
	c := &Counter{sold: map[string]int{}}
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { c.Add("滷肉飯") })
	}
	wg.Wait()
	fmt.Println("賣出", c.Get("滷肉飯"), "碗") // 一定是 1000
	// 【實驗】把 Add 裡的 Lock/Unlock 拿掉:可能得到少於 1000,
	// 或出現 fatal error: concurrent map writes。

	// select:同時等多個 channel,誰先好就處理誰
	orders := make(chan string)
	closing := time.After(500 * time.Millisecond) // 500ms 後會送出一個值
	go func() {
		for _, o := range []string{"A1 點餐", "B2 加點"} {
			time.Sleep(100 * time.Millisecond)
			orders <- o
		}
	}()
	for {
		select {
		case o := <-orders:
			fmt.Println("收到:", o)
		case <-closing:
			fmt.Println("打烊")
			// 非阻塞送出:有 default 時,送不進去就走 default
			full := make(chan int)
			select {
			case full <- 1:
			default:
				fmt.Println("沒有人接收,丟棄(本專案 realtime.Hub 就是這樣做)")
			}
			return
		}
	}
}
