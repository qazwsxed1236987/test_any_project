// 第 02 課:變數、型別、常數
//
// Go 是「靜態型別」語言:每個變數都有固定型別,編譯時就會檢查。
package main

import (
	"fmt"
	"strconv"
	"unicode/utf8"
)

// const 是常數:編譯時就決定,之後不能改。
const shopName = "阿明小吃"

func main() {
	// 寫法一:var 名稱 型別 = 值
	var price int = 35
	// 寫法二:省略型別,由右邊的值推斷
	var name = "滷肉飯"
	// 寫法三::= 短宣告(只能在函式裡用),最常見
	qty := 2

	// := 是「宣告 + 賦值」,= 只是「賦值」給已存在的變數
	qty = 3

	fmt.Println(shopName, name, price, qty, price*qty)

	// 零值(zero value):宣告了沒給值,Go 會給預設值,不會是垃圾資料
	var count int    // 0
	var rate float64 // 0
	var memo string  // ""(空字串)
	var soldOut bool // false
	fmt.Printf("零值:%d %v %q %t\n", count, rate, memo, soldOut)

	// 型別轉換一定要「明寫」,Go 不會自動轉
	total := price * qty            // int
	average := float64(total) / 2.0 // 先把 int 轉成 float64
	fmt.Println("平均每人:", average)

	// 整數除法會捨去小數
	fmt.Println("7 / 2 =", 7/2, "  7 % 2(餘數)=", 7%2)

	// ★ 重點:算錢用整數。浮點數有誤差:
	a, b := 0.1, 0.2
	fmt.Println("0.1 + 0.2 =", a+b)

	// 字串與整數互轉要用 strconv,不能寫 string(35)
	text := strconv.Itoa(price)  // int → string
	n, err := strconv.Atoi("42") // string → int,可能失敗所以回傳 err
	fmt.Println(text+"元", n+1, err)

	// 字串長度:len 算的是 byte,中文一個字佔 3 個 byte
	fmt.Println(len(name), utf8.RuneCountInString(name)) // 9 3

	// rune 代表一個「字」(Unicode 碼點)
	for _, r := range name {
		fmt.Printf("[%c]", r)
	}
	fmt.Println()

	// 多個變數一起宣告、交換
	x, y := 1, 2
	x, y = y, x
	fmt.Println(x, y)

	// _ (底線)代表「這個值我不要」
	m, _ := strconv.Atoi("7")
	fmt.Println(m)
}
