// 練習 07:struct 與方法   (完成後  .\learn.ps1 check 7)
package ex07

// Line 是訂單中的一行。
type Line struct {
	Name  string
	Price int
	Qty   int
}

// Amount 回傳這一行的金額。
func (l Line) Amount() int {
	// TODO
	return 0
}

// Order 是一張訂單。
type Order struct {
	Lines []Line
}

// Total 回傳整張訂單金額。請重複利用 Amount。
func (o Order) Total() int {
	// TODO
	return 0
}

// Count 回傳總份數。
func (o Order) Count() int {
	// TODO
	return 0
}
