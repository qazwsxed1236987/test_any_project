// 練習 09 參考解答
package ex09

// Discount 是折扣規則。
type Discount interface {
	Apply(total int) int
}

// Percent 打折。
type Percent struct{ Off int }

// Apply 實作 Discount。
func (p Percent) Apply(total int) int { return total * (100 - p.Off) / 100 }

// Fixed 固定折抵。
type Fixed struct{ Amount int }

// Apply 實作 Discount。
func (f Fixed) Apply(total int) int { return max(total-f.Amount, 0) }

// Final 套用折扣。
func Final(total int, d Discount) int {
	if d == nil {
		return total
	}
	return d.Apply(total)
}
