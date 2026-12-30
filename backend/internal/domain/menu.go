package domain

import (
	"strings"
	"unicode/utf8"
)

// MaxPrice 是單一品項的價格上限(新台幣,元)。
const MaxPrice = 100_000

// Category 是菜單分類,例如「飯麵」、「湯品」。
type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

// MenuItem 是菜單上的一個品項。
//
// 金額一律用整數(元)儲存。浮點數無法精確表示十進位小數,
// 拿來算錢會出現對不起來的帳。
type MenuItem struct {
	ID         int64  `json:"id"`
	CategoryID int64  `json:"categoryId"`
	Name       string `json:"name"`
	Price      int    `json:"price"`
	Available  bool   `json:"available"`
}

// Menu 是一次回給點餐平板的完整菜單。
type Menu struct {
	Categories []Category `json:"categories"`
	Items      []MenuItem `json:"items"`
	// MaxNoteLength 是備註的字數上限。跟著菜單一起給,前端就不用自己寫死一份。
	MaxNoteLength int `json:"maxNoteLength"`
}

// Validate 檢查並整理欄位(會修剪名稱前後空白,所以用指標接收者)。
func (m *MenuItem) Validate() error {
	m.Name = strings.TrimSpace(m.Name)
	// len() 算的是 byte 數;中文要用 RuneCountInString 才是字數。
	if n := utf8.RuneCountInString(m.Name); n < 1 || n > 40 {
		return Invalid("品項名稱需為 1 到 40 個字")
	}
	if m.Price < 0 || m.Price > MaxPrice {
		return Invalid("價格需介於 0 到 %d 元", MaxPrice)
	}
	if m.CategoryID <= 0 {
		return Invalid("請選擇分類")
	}
	return nil
}
