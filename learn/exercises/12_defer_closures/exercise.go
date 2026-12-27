// 練習 12:閉包與 defer   (完成後  .\learn.ps1 check 12)
package ex12

// NewTicket 回傳一個取號函式:第一次呼叫得到 start+1,之後每次加 1。
func NewTicket(start int) func() int {
	// TODO
	return func() int { return 0 }
}

// ApplyAll 依序把每個規則套用到金額上。
func ApplyAll(total int, rules []func(int) int) int {
	// TODO
	return 0
}

// Cleanup 依序用 defer 登記每個步驟,讓回傳的紀錄是「相反」順序。
// 例如 ["開火","開抽風"] → ["開抽風","開火"]。
// 提示:具名回傳值 done 可以在 defer 裡修改。
func Cleanup(steps []string) (done []string) {
	// TODO:for 迴圈裡  defer func() { done = append(done, step) }()
	return nil
}
