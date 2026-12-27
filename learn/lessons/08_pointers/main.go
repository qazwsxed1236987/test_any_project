// 第 08 課:指標
//
// 指標是「某個變數的位址」。
//
//	&x    取得 x 的位址
//	*p    取得(或修改)p 指向的值
//	*int  型別意思是「指向 int 的指標」
package main

import "fmt"

type Table struct {
	Name     string
	Occupied bool
}

// 傳值:拿到複本,改了沒用
func seatByValue(t Table) { t.Occupied = true }

// 傳指標:拿到位址,改得到原本的
func seatByPointer(t *Table) { t.Occupied = true } // t.Occupied 等同 (*t).Occupied

// 方法也一樣:
//
//	值接收者   —— 只讀資料
//	指標接收者 —— 需要修改資料(或 struct 很大)
func (t Table) Describe() string { return fmt.Sprintf("%s 使用中=%t", t.Name, t.Occupied) }
func (t *Table) Clear()          { t.Occupied = false }

func main() {
	price := 35
	p := &price
	*p = 40
	fmt.Println(price, *p)

	a1 := Table{Name: "A1"}
	seatByValue(a1)
	fmt.Println(a1.Describe()) // false
	seatByPointer(&a1)
	fmt.Println(a1.Describe()) // true
	a1.Clear()                 // Go 自動幫你寫成 (&a1).Clear()
	fmt.Println(a1.Describe())

	// 指標的零值是 nil(沒有指向任何東西)
	var missing *Table
	if missing == nil {
		fmt.Println("沒有桌子")
	}
	// fmt.Println(missing.Name) // 對 nil 指標取欄位會 panic:nil pointer dereference

	// 指標也常用來表示「可以沒有值」:外帶訂單沒有桌號
	var tableID *int
	fmt.Println(tableID == nil)
	id := 3
	tableID = &id
	fmt.Println(*tableID)

	// slice 中的元素要改它,取「元素的指標」
	tables := []Table{{Name: "B1"}, {Name: "B2"}}
	target := &tables[1]
	target.Occupied = true
	fmt.Println(tables)
}
