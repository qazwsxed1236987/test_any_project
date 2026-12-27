// Package shop 示範「套件」:一個資料夾就是一個套件。
package shop

import "fmt"

// ServiceRate 開頭大寫 = 匯出(exported),其他套件可以使用。
const ServiceRate = 10

// minimumFee 開頭小寫 = 私有,只有 shop 套件內部能用。
const minimumFee = 1

// Total 計算含服務費的金額。
func Total(subtotal int) int {
	return subtotal + fee(subtotal)
}

// Format 把金額轉成顯示字串。
func Format(amount int) string { return fmt.Sprintf("NT$%d", amount) }

func fee(subtotal int) int {
	if subtotal == 0 {
		return 0
	}
	return max(subtotal*ServiceRate/100, minimumFee)
}
