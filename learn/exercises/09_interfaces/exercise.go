// 練習 09:介面   (完成後  .\learn.ps1 check 9)
package ex09

// Discount 是折扣規則:給原價,回傳折扣後金額。
type Discount interface {
	Apply(total int) int
}

// Percent 打折:Off 是扣掉的百分比,例如 Off=10 代表打九折(小數捨去)。
type Percent struct{ Off int }

// Apply 實作 Discount。
func (p Percent) Apply(total int) int {
	// TODO:先乘後除,例如 total * (100 - p.Off) / 100
	return 0
}

// Fixed 直接折抵固定金額,結果最低為 0。
type Fixed struct{ Amount int }

// Apply 實作 Discount。
func (f Fixed) Apply(total int) int {
	// TODO:可以用內建函式 max
	return 0
}

// Final 套用折扣;d 是 nil 代表沒有折扣。
func Final(total int, d Discount) int {
	// TODO
	return 0
}
