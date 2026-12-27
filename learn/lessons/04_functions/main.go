// 第 04 課:函式
//
// 格式:func 名稱(參數 型別) 回傳型別 { ... }
// 注意型別寫在名稱「後面」。
package main

import (
	"errors"
	"fmt"
)

// 兩個參數型別相同時可以只寫一次
func lineAmount(price, qty int) int {
	return price * qty
}

// Go 的函式可以回傳多個值。慣例:最後一個回傳 error 表示成功或失敗。
func change(total, received int) (int, error) {
	if received < total {
		// 出錯時:其他回傳值給零值,error 給內容
		return 0, errors.New("金額不足")
	}
	return received - total, nil // nil 表示「沒有錯誤」
}

// 具名回傳值:回傳值有名字,等同先宣告好的變數
func splitBill(total, people int) (each, remainder int) {
	each = total / people
	remainder = total % people
	return
}

// ... 代表可以傳任意數量的參數,函式裡它是一個 slice
func sum(amounts ...int) int {
	result := 0
	for _, a := range amounts {
		result += a
	}
	return result
}

func main() {
	fmt.Println(lineAmount(35, 2))

	// 這是 Go 最常見的樣子:呼叫 → 檢查 err → 使用結果
	c, err := change(240, 500)
	if err != nil {
		fmt.Println("錯誤:", err)
		return
	}
	fmt.Println("找零", c)

	if _, err := change(240, 100); err != nil {
		fmt.Println("錯誤:", err)
	}

	each, rest := splitBill(250, 3)
	fmt.Printf("每人 %d 元,剩 %d 元\n", each, rest)

	fmt.Println(sum(), sum(10, 20, 30))
	prices := []int{35, 40, 140}
	fmt.Println(sum(prices...)) // 把 slice 展開成參數

	// ★ 參數是「複製」傳入的,函式裡改它不影響外面(第 08 課會講指標)
}
