package ex08

import "testing"

func TestRaise(t *testing.T) {
	price := 35
	Raise(&price, 5)
	if price != 40 {
		t.Errorf("price = %d,預期 40", price)
	}
	Raise(nil, 5) // 不可以 panic
}

func TestSeatAndLeave(t *testing.T) {
	table := Table{Name: "A1"}
	table.Seat(3)
	if table.Guests != 3 {
		t.Errorf("Guests = %d,預期 3", table.Guests)
	}
	table.Leave()
	if table.Guests != 0 {
		t.Errorf("Guests = %d,預期 0", table.Guests)
	}
}

func TestFind(t *testing.T) {
	tables := []Table{{Name: "A1"}, {Name: "A2"}}
	found := Find(tables, "A2")
	if found == nil {
		t.Fatal("找不到 A2")
	}
	found.Guests = 4
	if tables[1].Guests != 4 {
		t.Error("回傳的指標沒有指向 slice 裡的元素")
	}
	if Find(tables, "Z9") != nil {
		t.Error("不存在的桌號應回傳 nil")
	}
}
