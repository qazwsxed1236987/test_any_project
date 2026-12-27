// 練習 13 參考解答
package ex13

// Number 限制型別。
type Number interface {
	~int | ~float64
}

// Sum 加總。
func Sum[T Number](list []T) T {
	var total T
	for _, v := range list {
		total += v
	}
	return total
}

// GroupBy 分組。
func GroupBy[T any, K comparable](list []T, key func(T) K) map[K][]T {
	groups := make(map[K][]T)
	for _, v := range list {
		k := key(v)
		groups[k] = append(groups[k], v) // 對不存在的鍵 append nil slice 是安全的
	}
	return groups
}
