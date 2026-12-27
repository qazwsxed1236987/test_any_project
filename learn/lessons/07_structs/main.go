// 第 07 課:結構(struct)與方法
//
// struct 把相關資料綁在一起,是 Go 建立自訂型別的主要方式。
// Go 沒有 class。
package main

import "fmt"

// MenuItem 大寫開頭 = 其他套件看得到;小寫 = 只有本套件能用
type MenuItem struct {
	Name  string
	Price int
}

// Label 是方法:func 和名稱之間多了「接收者」(m MenuItem)
func (m MenuItem) Label() string {
	return fmt.Sprintf("%s $%d", m.Name, m.Price)
}

type Line struct {
	Item MenuItem
	Qty  int
}

func (l Line) Amount() int { return l.Item.Price * l.Qty }

type Order struct {
	Number string
	Lines  []Line
}

func (o Order) Total() int {
	total := 0
	for _, l := range o.Lines {
		total += l.Amount()
	}
	return total
}

// SetMeal 用內嵌(embedding)「擁有」MenuItem 的欄位和方法
type SetMeal struct {
	MenuItem
	Drink string
}

// String 方法:fmt 印出 Order 時會自動使用
func (o Order) String() string {
	return fmt.Sprintf("單號 %s,共 %d 元", o.Number, o.Total())
}

func main() {
	rice := MenuItem{Name: "滷肉飯", Price: 35} // 建議寫欄位名稱
	var empty MenuItem                       // 每個欄位都是零值
	fmt.Println(rice.Label(), empty)
	fmt.Printf("%+v\n", rice) // %+v 會印出欄位名稱,除錯很好用

	order := Order{
		Number: "001",
		Lines:  []Line{{Item: rice, Qty: 2}},
	}
	fmt.Println(order) // 呼叫 String()

	// struct 指派是「整個複製」
	copied := rice
	copied.Price = 40
	fmt.Println(rice.Price, copied.Price)

	set := SetMeal{MenuItem: MenuItem{Name: "排骨飯", Price: 110}, Drink: "紅茶"}
	fmt.Println(set.Name, set.Label(), set.Drink) // 直接用內嵌的欄位與方法
}
