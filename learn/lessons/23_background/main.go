// 第 23 課:背景排程與安全寫檔(自動備份的基礎)
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// schedule 每隔 interval 執行一次 job,直到 ctx 被取消。
func schedule(ctx context.Context, interval time.Duration, job func(n int)) {
	ticker := time.NewTicker(interval) // 定時往 ticker.C 送值
	defer ticker.Stop()
	for n := 1; ; n++ {
		job(n)
		select {
		case <-ctx.Done(): // 要關門了
			return
		case <-ticker.C: // 下一輪時間到
		}
	}
}

// saveSafely 先寫暫存檔、再改名。
// 改名是「一次完成」的:別人只會看到舊檔或完整的新檔,看不到寫一半的檔。
func saveSafely(path string, data []byte) error {
	temp := path + ".tmp"
	if err := os.WriteFile(temp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func main() {
	dir, err := os.MkdirTemp("", "lesson23-*")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir) // 示範完清掉

	ctx, cancel := context.WithTimeout(context.Background(), 350*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	wg.Go(func() {
		schedule(ctx, 100*time.Millisecond, func(n int) {
			path := filepath.Join(dir, fmt.Sprintf("backup-%d.txt", n))
			if err := saveSafely(path, []byte("資料")); err != nil {
				fmt.Println("備份失敗:", err)
				return
			}
			fmt.Println("完成", filepath.Base(path))
		})
	})

	fmt.Println("主程式繼續做自己的事(例如服務網頁請求)")
	wg.Wait() // 結束前等背景工作收尾,避免寫到一半就退出
	entries, err := os.ReadDir(dir)
	fmt.Println("共有", len(entries), "個檔案", err)

	// 本專案:internal/backup/manager.go 的 Schedule 與 create
	// cmd/server/main.go 的 signal.NotifyContext + WaitGroup
}
