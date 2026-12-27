package ex10

import (
	"errors"
	"strconv"
	"testing"
)

func TestParseQty(t *testing.T) {
	if n, err := ParseQty(" 12 "); n != 12 || err != nil {
		t.Errorf("ParseQty(\" 12 \") = %d, %v", n, err)
	}
	if _, err := ParseQty("   "); !errors.Is(err, ErrEmpty) {
		t.Errorf("空白應回傳 ErrEmpty,得到 %v", err)
	}
	var numErr *strconv.NumError
	if _, err := ParseQty("三"); !errors.As(err, &numErr) {
		t.Errorf("非數字應包裝 strconv 錯誤,得到 %v", err)
	}
	for _, text := range []string{"0", "100", "-1"} {
		var qtyErr *QtyError
		if _, err := ParseQty(text); !errors.As(err, &qtyErr) {
			t.Errorf("ParseQty(%q) 應回傳 *QtyError,得到 %v", text, err)
		}
	}
}
