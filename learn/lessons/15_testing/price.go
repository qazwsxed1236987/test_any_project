// 第 15 課:測試
//
// 這一課有兩個檔案:price.go(程式)與 price_test.go(測試)。
// 執行測試(.\learn.ps1 run 15 會自動做):  go test -v ./lessons/15_testing
package main

import "fmt"

// Discounted 滿 300 元打 9 折(無條件捨去到元)。
func Discounted(total int) int {
	if total >= 300 {
		return total * 9 / 10
	}
	return total
}

func main() {
	fmt.Println(Discounted(299), Discounted(300), Discounted(500))
}
