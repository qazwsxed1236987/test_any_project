// 練習 23:排程與安全寫檔   (完成後  .\learn.ps1 check 23)
package ex23

import (
	"context"
	"time"
)

// SaveSafely 先寫到 path+".tmp",成功後改名為 path(覆蓋舊檔)。
// 任何一步失敗都要回傳錯誤,而且原本的 path 內容不可被破壞。
func SaveSafely(path string, data []byte) error {
	// TODO:os.WriteFile、os.Rename
	return nil
}

// Every 立刻執行一次 job,之後每隔 interval 執行一次;ctx 取消後返回。
func Every(ctx context.Context, interval time.Duration, job func()) {
	// TODO:time.NewTicker、select、ctx.Done()
}
