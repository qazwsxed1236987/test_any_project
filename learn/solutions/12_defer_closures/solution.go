// 練習 12 參考解答
package ex12

// NewTicket 回傳取號函式。
func NewTicket(start int) func() int {
	current := start
	return func() int {
		current++
		return current
	}
}

// ApplyAll 套用規則。
func ApplyAll(total int, rules []func(int) int) int {
	for _, rule := range rules {
		total = rule(total)
	}
	return total
}

// Cleanup 示範 defer 的後進先出。
func Cleanup(steps []string) (done []string) {
	for _, step := range steps {
		defer func() { done = append(done, step) }()
	}
	return done
}
