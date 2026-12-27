package ex07

import "testing"

func TestOrder(t *testing.T) {
	line := Line{Name: "滷肉飯", Price: 35, Qty: 3}
	if got := line.Amount(); got != 105 {
		t.Errorf("Amount = %d,預期 105", got)
	}
	order := Order{Lines: []Line{line, {Name: "紅茶", Price: 20, Qty: 2}}}
	if got := order.Total(); got != 145 {
		t.Errorf("Total = %d,預期 145", got)
	}
	if got := order.Count(); got != 5 {
		t.Errorf("Count = %d,預期 5", got)
	}
}
