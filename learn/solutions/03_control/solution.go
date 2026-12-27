// 練習 03 參考解答
package ex03

// Gift 依消費金額回傳贈品。
func Gift(total int) string {
	switch {
	case total >= 300: // 條件由嚴格到寬鬆排列
		return "滷蛋"
	case total >= 200:
		return "紅茶"
	}
	return ""
}

// SumTo 回傳 1 到 n 的和。
func SumTo(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}
	return sum
}

// Period 回傳時段。
func Period(hour int) string {
	switch {
	case hour >= 11 && hour <= 13:
		return "午餐"
	case hour >= 17 && hour <= 19:
		return "晚餐"
	default:
		return "離峰"
	}
}
