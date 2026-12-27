// 練習 02 參考解答
package ex02

import (
	"fmt"
	"unicode/utf8"
)

// Bill 回傳總金額。
func Bill(rice, soup int) int {
	const ricePrice, soupPrice = 35, 30 // 用常數命名,比裸數字好讀
	return rice*ricePrice + soup*soupPrice
}

// Label 回傳菜單標籤。
func Label(name string, price int) string {
	return fmt.Sprintf("%s:%d元", name, price)
}

// CharCount 回傳字數。
func CharCount(s string) int {
	return utf8.RuneCountInString(s)
}
