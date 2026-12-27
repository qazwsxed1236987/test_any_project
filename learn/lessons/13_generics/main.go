// 第 13 課:泛型(generics)
//
// 讓同一個函式適用多種型別,同時保留型別檢查。
// [T any] 稱為型別參數。
package main

import (
	"cmp"
	"fmt"
	"slices"
)

// Filter 適用任何型別的 slice
func Filter[T any](list []T, keep func(T) bool) []T {
	result := []T{}
	for _, v := range list {
		if keep(v) {
			result = append(result, v)
		}
	}
	return result
}

// Map 把 []T 轉成 []R
func Map[T, R any](list []T, convert func(T) R) []R {
	result := make([]R, 0, len(list))
	for _, v := range list {
		result = append(result, convert(v))
	}
	return result
}

// Max 的 cmp.Ordered 限制 T 必須能用 < > 比較
func Max[T cmp.Ordered](first T, rest ...T) T {
	best := first
	for _, v := range rest {
		if v > best {
			best = v
		}
	}
	return best
}

type Item struct {
	Name  string
	Price int
}

func main() {
	items := []Item{{"滷肉飯", 35}, {"牛肉麵", 140}, {"紅茶", 20}}

	cheap := Filter(items, func(i Item) bool { return i.Price < 50 })
	names := Map(cheap, func(i Item) string { return i.Name })
	fmt.Println(names)
	fmt.Println(Max(3, 9, 2), Max("a", "c", "b"))

	// 標準函式庫的 slices 套件大量使用泛型
	slices.SortFunc(items, func(a, b Item) int { return cmp.Compare(b.Price, a.Price) }) // 價格高到低
	fmt.Println(items)

	// 建議:先寫普通函式;發現同樣邏輯要為第二種型別再寫一次時才用泛型。
}
