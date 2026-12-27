// 第 05 課:陣列與切片(slice)
//
// 實務上幾乎都用 slice:可以變長的清單。
package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	// 陣列:長度固定,長度是型別的一部分
	var week [7]int
	week[0] = 100
	fmt.Println(week, len(week))

	// slice:[] 裡沒有數字
	menu := []string{"滷肉飯", "雞肉飯"}
	// append 回傳「新的」slice,一定要接回來
	menu = append(menu, "牛肉麵", "貢丸湯")
	fmt.Println(menu, len(menu))

	// 索引從 0 開始;超出範圍會 panic(程式當掉)
	fmt.Println(menu[0], menu[len(menu)-1])

	// 切片運算 [開始:結束),包含開始、不含結束
	fmt.Println(menu[1:3], menu[:2], menu[2:])

	// range 同時拿到索引與值
	for i, name := range menu {
		fmt.Printf("%d. %s\n", i+1, name)
	}

	// ★ 陷阱 1:range 的值是「複本」,改它沒有用
	prices := []int{35, 40, 140}
	for _, p := range prices {
		p += 5
		_ = p
	}
	fmt.Println("沒有變:", prices)
	for i := range prices { // 要用索引才能改到原本的
		prices[i] += 5
	}
	fmt.Println("漲價後:", prices)

	// ★ 陷阱 2:切出來的 slice 和原本共用同一塊記憶體
	first := prices[:2]
	first[0] = 999
	fmt.Println(prices)          // 原本的也變了
	safe := slices.Clone(prices) // 需要獨立複本就 Clone
	safe[0] = 1
	fmt.Println(prices, safe)

	// make:預先指定長度 0、容量 10,之後 append 比較有效率
	orders := make([]int, 0, 10)
	fmt.Println(len(orders), cap(orders))

	// nil slice(沒初始化)可以直接 append,但轉成 JSON 會是 null
	var empty []string
	fmt.Println(empty == nil, len(empty))

	// slices 套件:常用工具
	slices.Sort(prices)
	fmt.Println(prices, slices.Contains(prices, 45), slices.Index(prices, 45))
	fmt.Println(strings.Join(menu, "、"))
}
