// 練習 11 參考解答
package ex11

import "strconv"

// Format 格式化金額。
func Format(amount int) string {
	return "$" + withCommas(strconv.Itoa(amount))
}

// withCommas 用遞迴加千分位。數字都是單一 byte,可以安全地用索引切割。
func withCommas(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	cut := len(digits) - 3
	return withCommas(digits[:cut]) + "," + digits[cut:]
}
