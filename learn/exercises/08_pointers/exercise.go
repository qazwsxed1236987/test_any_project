// 練習 08:指標   (完成後  .\learn.ps1 check 8)
package ex08

// Raise 把 price 指向的價格加上 amount。price 是 nil 時什麼都不做。
func Raise(price *int, amount int) {
	// TODO
}

// Table 是一張桌子。
type Table struct {
	Name   string
	Guests int
}

// Seat 讓 n 位客人入座。(想想接收者為什麼是指標)
func (t *Table) Seat(n int) {
	// TODO
}

// Leave 讓客人離開。
func (t *Table) Leave() {
	// TODO
}

// Find 回傳 tables 中指定名稱那一桌的指標(改它要能改到原本的 slice);找不到回傳 nil。
func Find(tables []Table, name string) *Table {
	// TODO:注意 for _, t := range 拿到的是複本
	return nil
}
