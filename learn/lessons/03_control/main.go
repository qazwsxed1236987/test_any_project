// 第 03 課:條件判斷與迴圈
//
// Go 的 if / for 條件不用小括號,但大括號一定要寫。
package main

import "fmt"

func main() {
	total := 250

	// if / else if / else
	if total >= 300 {
		fmt.Println("免費送滷蛋")
	} else if total >= 200 {
		fmt.Println("送古早味紅茶")
	} else {
		fmt.Println("謝謝光臨")
	}

	// if 可以先執行一個短敘述,宣告的變數只在這個 if 區塊有效
	if change := 500 - total; change > 0 {
		fmt.Println("找零", change)
	}

	// Go 只有 for 這一種迴圈,但有好幾種寫法
	for i := 1; i <= 3; i++ { // 傳統三段式
		fmt.Println("第", i, "碗")
	}

	stock := 3
	for stock > 0 { // 只有條件 = 其他語言的 while
		stock--
	}

	for { // 沒有條件 = 無窮迴圈,用 break 跳出
		stock++
		if stock == 5 {
			break
		}
	}
	fmt.Println("庫存", stock)

	for i := range 5 { // range 整數:0,1,2,3,4
		if i%2 == 0 {
			continue // 跳過這一圈
		}
		fmt.Println("奇數", i)
	}

	// switch:不需要寫 break,符合一個 case 就結束
	method := "cash"
	switch method {
	case "cash":
		fmt.Println("收現金")
	case "card", "mobile": // 一個 case 可以列多個值
		fmt.Println("感應付款")
	default:
		fmt.Println("不支援")
	}

	// 沒有運算式的 switch = 更好讀的 if / else if
	hour := 12
	switch {
	case hour >= 11 && hour < 14: // && 且、|| 或、! 否
		fmt.Println("午餐尖峰")
	case hour >= 17 && hour < 20:
		fmt.Println("晚餐尖峰")
	default:
		fmt.Println("離峰")
	}
}
