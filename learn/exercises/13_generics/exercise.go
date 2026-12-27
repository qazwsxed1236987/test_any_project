// 練習 13:泛型   (完成後  .\learn.ps1 check 13)
package ex13

// Number 限制型別:底層是 int 或 float64 的型別都可以(~ 的意思)。
type Number interface {
	~int | ~float64
}

// Sum 加總任何數字 slice。
func Sum[T Number](list []T) T {
	// TODO
	var zero T
	return zero
}

// GroupBy 依 key 函式的結果分組,組內保持原順序。
// comparable 代表可以用 == 比較,才能當 map 的鍵。
func GroupBy[T any, K comparable](list []T, key func(T) K) map[K][]T {
	// TODO
	return nil
}
