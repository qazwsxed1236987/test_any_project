// 練習 08 參考解答
package ex08

// Raise 漲價。
func Raise(price *int, amount int) {
	if price == nil {
		return
	}
	*price += amount
}

// Table 是一張桌子。
type Table struct {
	Name   string
	Guests int
}

// Seat 入座。
func (t *Table) Seat(n int) { t.Guests = n }

// Leave 離開。
func (t *Table) Leave() { t.Guests = 0 }

// Find 找桌子。
func Find(tables []Table, name string) *Table {
	for i := range tables {
		if tables[i].Name == name {
			return &tables[i] // 取元素本身的位址
		}
	}
	return nil
}
