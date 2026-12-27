// 練習 06 參考解答
package ex06

import (
	"maps"
	"slices"
)

// CountDishes 統計次數。
func CountDishes(orders []string) map[string]int {
	counts := make(map[string]int)
	for _, name := range orders {
		counts[name]++
	}
	return counts
}

// BestSeller 回傳最熱賣的菜名。
func BestSeller(counts map[string]int) string {
	best, bestCount := "", 0
	// 先把鍵排序,走訪順序就固定了;只有「更大」才換,同分自然保留前面的。
	for _, name := range slices.Sorted(maps.Keys(counts)) {
		if counts[name] > bestCount {
			best, bestCount = name, counts[name]
		}
	}
	return best
}
