// 練習 07 參考解答
package ex07

// Line 是訂單中的一行。
type Line struct {
	Name  string
	Price int
	Qty   int
}

// Amount 回傳這一行的金額。
func (l Line) Amount() int { return l.Price * l.Qty }

// Order 是一張訂單。
type Order struct {
	Lines []Line
}

// Total 回傳整張訂單金額。
func (o Order) Total() int {
	total := 0
	for _, l := range o.Lines {
		total += l.Amount()
	}
	return total
}

// Count 回傳總份數。
func (o Order) Count() int {
	count := 0
	for _, l := range o.Lines {
		count += l.Qty
	}
	return count
}
