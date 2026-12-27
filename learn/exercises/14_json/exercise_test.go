package ex14

import "testing"

func TestEncode(t *testing.T) {
	got, err := Encode(MenuItem{Name: "紅茶", Price: 20})
	if want := `{"name":"紅茶","price":20}`; got != want || err != nil {
		t.Errorf("Encode = %s, %v;預期 %s", got, err, want)
	}
	got, _ = Encode(MenuItem{Name: "紅茶", Price: 20, SoldOut: true})
	if want := `{"name":"紅茶","price":20,"soldOut":true}`; got != want {
		t.Errorf("Encode = %s;預期 %s", got, want)
	}
}

func TestDecode(t *testing.T) {
	item, err := Decode(`{"name":"滷蛋","price":15}`)
	if err != nil || item != (MenuItem{Name: "滷蛋", Price: 15}) {
		t.Errorf("Decode = %+v, %v", item, err)
	}
	for _, bad := range []string{`{`, `{"name":"x","price":-1}`, `{"name":"x","color":"red"}`} {
		if _, err := Decode(bad); err == nil {
			t.Errorf("Decode(%s) 應回傳錯誤", bad)
		}
	}
}
