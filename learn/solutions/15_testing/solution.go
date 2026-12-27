// 練習 15 參考解答
package ex15

// ServiceFee 六人以上收一成服務費。
func ServiceFee(total, guests int) int {
	if total <= 0 || guests < 6 {
		return 0
	}
	return total / 10
}
