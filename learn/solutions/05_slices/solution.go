// 練習 05 參考解答
package ex05

// Sum 回傳總和。
func Sum(prices []int) int {
	total := 0
	for _, p := range prices {
		total += p
	}
	return total
}

// AtLeast 篩選價格。
func AtLeast(prices []int, minimum int) []int {
	result := []int{} // 空 slice,不是 nil
	for _, p := range prices {
		if p >= minimum {
			result = append(result, p)
		}
	}
	return result
}

// Raised 回傳漲價後的新 slice。
func Raised(prices []int, amount int) []int {
	result := make([]int, len(prices)) // 新的記憶體
	for i, p := range prices {
		result[i] = p + amount
	}
	return result
}
