// 練習 16:goroutine   (完成後  .\learn.ps1 check 16)
package ex16

// CookAll 「同時」對每道菜呼叫 cook,回傳結果的順序要和輸入相同。
//
// 提示:
//   - 先 make 一個和 dishes 一樣長的結果 slice
//   - 每個 goroutine 只寫自己那一格(不同索引可以安全地同時寫)
//   - 用 sync.WaitGroup 等全部完成再回傳
func CookAll(dishes []string, cook func(string) string) []string {
	// TODO
	return nil
}
