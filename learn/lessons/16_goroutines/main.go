// 第 16 課:goroutine 與 channel
//
// goroutine:Go 的輕量執行緒,在函式呼叫前加 go 就會「同時」執行。
// channel:goroutine 之間傳資料的管道。
package main

import (
	"fmt"
	"sync"
	"time"
)

func cook(dish string) string {
	time.Sleep(300 * time.Millisecond) // 假裝在煮
	return dish + " 完成"
}

func main() {
	dishes := []string{"滷肉飯", "牛肉麵", "貢丸湯"}

	// 1. 一道一道做:約 900ms
	start := time.Now()
	for _, d := range dishes {
		cook(d)
	}
	fmt.Println("依序:", time.Since(start).Round(100*time.Millisecond))

	// 2. 三個廚師同時做:約 300ms
	start = time.Now()
	var wg sync.WaitGroup
	for _, d := range dishes {
		wg.Go(func() { // 啟動一個 goroutine 並讓 wg 記數
			fmt.Println(cook(d)) // 完成順序不固定
		})
	}
	wg.Wait() // 等全部做完;沒有這行,main 可能提早結束
	fmt.Println("同時:", time.Since(start).Round(100*time.Millisecond))

	// 3. 用 channel 收結果
	results := make(chan string) // 無緩衝:送的人要等到有人收
	for _, d := range dishes {
		go func() {
			results <- cook(d) // 送進 channel
		}()
	}
	for range dishes {
		fmt.Println("出餐:", <-results) // 從 channel 取出
	}

	// 4. 生產者 / 消費者:有緩衝的 channel + close + range
	tickets := make(chan int, 5) // 緩衝 5:未滿之前送出不用等
	done := make(chan struct{})  // 只用來通知「完成了」
	go func() {
		for t := range tickets { // channel 關閉且讀完才會結束
			fmt.Println("廚房處理單號", t)
		}
		close(done)
	}()
	for i := 1; i <= 3; i++ {
		tickets <- i
	}
	close(tickets) // 由「送的一方」關閉
	<-done

	// 死結(deadlock):沒有人收,卻要送進無緩衝 channel
	//   ch := make(chan int); ch <- 1
	//   → fatal error: all goroutines are asleep - deadlock!
}
