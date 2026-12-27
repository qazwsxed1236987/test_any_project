// 第 18 課:context
//
// context 用來傳遞「取消」與「期限」。例如平板中途斷線時,
// 伺服器應該停止為這個請求做事。
// 慣例:context 放在函式的第一個參數,名稱 ctx。
package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func queryReport(ctx context.Context, cost time.Duration) (string, error) {
	select {
	case <-time.After(cost): // 假裝查資料庫
		return "報表完成", nil
	case <-ctx.Done(): // 被取消或逾時
		return "", ctx.Err()
	}
}

func main() {
	// Background 是最上層、永遠不會取消的 context
	root := context.Background()

	// 加上期限
	ctx, cancel := context.WithTimeout(root, 200*time.Millisecond)
	defer cancel() // 一定要呼叫,釋放資源

	fmt.Println(queryReport(ctx, 50*time.Millisecond))

	_, err := queryReport(ctx, time.Second)
	fmt.Println(err, errors.Is(err, context.DeadlineExceeded))

	// 手動取消
	ctx2, cancel2 := context.WithCancel(root)
	defer cancel2()
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel2() // 例如使用者按了取消
	}()
	_, err = queryReport(ctx2, time.Second)
	fmt.Println(err, errors.Is(err, context.Canceled))

	// 本專案:r.Context() → service → store → db.QueryContext(ctx, ...)
}
