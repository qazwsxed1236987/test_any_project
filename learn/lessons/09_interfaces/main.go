// 第 09 課:介面(interface)
//
// 介面描述「能做什麼」(一組方法),不管「是什麼」。
// 型別只要擁有那些方法,就自動實作了介面,不用宣告 implements。
package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

type Payment interface {
	Pay(amount int) string
}

type Cash struct{}

func (Cash) Pay(amount int) string { return fmt.Sprintf("收現金 %d 元", amount) }

type Card struct{ Last4 string }

func (c Card) Pay(amount int) string {
	return fmt.Sprintf("刷卡(末四碼 %s)%d 元", c.Last4, amount)
}

// 這個函式只在乎「能付款」,以後新增行動支付也不用改它
func checkout(p Payment, amount int) {
	fmt.Println(p.Pay(amount))
}

// 標準函式庫最經典的介面 io.Writer:任何「可以寫入」的東西
func printReceipt(w io.Writer, total int) {
	fmt.Fprintf(w, "合計:%d\n", total)
}

func main() {
	checkout(Cash{}, 100)
	checkout(Card{Last4: "0000"}, 240)

	methods := []Payment{Cash{}, Card{Last4: "1111"}}
	for _, m := range methods {
		// 型別判斷(type switch):取出介面裡實際的型別
		switch v := m.(type) {
		case Card:
			fmt.Println("信用卡", v.Last4)
		default:
			fmt.Printf("其他:%T\n", v)
		}
	}

	// 同一個函式,寫到螢幕或寫到字串都可以
	printReceipt(os.Stdout, 100)
	var sb strings.Builder
	printReceipt(&sb, 200)
	fmt.Printf("字串內容:%q\n", sb.String())

	// any 是空介面:什麼型別都可以放(盡量少用,會失去型別檢查)
	var anything any = 42
	if n, ok := anything.(int); ok {
		fmt.Println("是整數", n)
	}

	// 本專案怎麼用:service 套件定義 Store 介面,
	// sqlite 套件實作它。測試或換資料庫時,service 完全不用改。
}
