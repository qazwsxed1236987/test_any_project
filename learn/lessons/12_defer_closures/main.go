// 第 12 課:defer 與閉包(closure)
package main

import "fmt"

func serve() {
	// defer:延到「這個函式結束時」才執行,後登記的先執行。
	// 用途:開了什麼資源,下一行就 defer 關閉它,不會忘記。
	fmt.Println("開店")
	defer fmt.Println("關店")
	defer fmt.Println("收拾桌子")
	fmt.Println("營業中")
}

// 函式可以回傳函式。回傳的函式「記得」外層的變數 —— 這叫閉包。
func newTicketMachine() func() int {
	next := 0
	return func() int {
		next++
		return next
	}
}

// 函式也可以當參數
func apply(prices []int, change func(int) int) []int {
	result := make([]int, len(prices))
	for i, p := range prices {
		result[i] = change(p)
	}
	return result
}

// recover 只能在 defer 裡攔截 panic。伺服器用它避免單一請求弄垮整個程式。
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("攔截到 panic: %v", r)
		}
	}()
	return a / b, nil
}

func main() {
	serve()

	a, b := newTicketMachine(), newTicketMachine()
	fmt.Println(a(), a(), a(), b()) // 1 2 3 1:各自獨立

	discount := 5
	cheaper := apply([]int{35, 140}, func(p int) int { return p - discount })
	fmt.Println(cheaper)

	// defer 的參數在「登記當下」就決定了
	count := 1
	defer fmt.Println("defer 記到的 count =", count)
	count = 100
	fmt.Println("現在的 count =", count)

	_, err := safeDivide(1, 0)
	fmt.Println(err)

	// 本專案的例子:
	//   defer rows.Close()   defer tx.Rollback()   defer cancel()
}
