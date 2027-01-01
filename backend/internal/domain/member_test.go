package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestParsePhone(t *testing.T) {
	// 0900-000-001 這類號碼只用在測試,不是真的會員。
	valid := map[string]string{
		"0900000001":        "0900000001",
		"0900-000-001":      "0900000001",
		" 0900 000 001\t":   "0900000001",
		"０９０００００００１":        "0900000001", // 全形數字
		"0900\u3000000-001": "0900000001", // 全形空白
	}
	for in, want := range valid {
		if got, err := ParsePhone(in); err != nil || got != want {
			t.Errorf("ParsePhone(%q) = %q, %v,預期 %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "090000000", "09000000011", "0200000001", "+886900000001", "09000000a1", "0900000001;"} {
		if got, err := ParsePhone(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("ParsePhone(%q) = %q, %v,預期 ErrInvalid", in, got, err)
		}
	}
}

func TestMemberValidate(t *testing.T) {
	m := Member{Phone: "0900-000-001", Name: "  王小姐 "}
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	if m.Phone != "0900000001" || m.Name != "王小姐" {
		t.Errorf("沒有整理欄位: %+v", m)
	}
	// 上限是 20 個「字」,不是 20 個 byte。
	for name, wantErr := range map[string]bool{"": true, "  ": true, strings.Repeat("王", 20): false, strings.Repeat("王", 21): true} {
		m := Member{Phone: "0900000001", Name: name}
		if err := m.Validate(); errors.Is(err, ErrInvalid) != wantErr {
			t.Errorf("稱呼 %q: err = %v", name, err)
		}
	}
}

func TestPointAdjustment(t *testing.T) {
	tests := []struct {
		name    string
		points  int
		reason  string
		wantErr error
	}{
		{"補點", 5, "補上次漏集", nil},
		{"剛好扣完", -10, "結錯會員", nil},
		{"扣超過餘額", -11, "結錯會員", ErrConflict},
		{"沒有增減", 0, "測試", ErrInvalid},
		{"沒寫原因", 5, "  ", ErrInvalid},
		{"原因太長", 5, strings.Repeat("長", 51), ErrInvalid},
		{"一次加太多", MaxPointAdjustment + 1, "多打一個 0", ErrInvalid},
		{"一次扣太多", -MaxPointAdjustment - 1, "多打一個 0", ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := PointAdjustment{Points: tt.points, Reason: tt.reason}
			if err := a.Validate(10); !errors.Is(err, tt.wantErr) {
				t.Errorf("err = %v,預期 %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoyaltyRuleValidate(t *testing.T) {
	tests := []struct {
		name                  string
		spend, points, amount int
		wantErr               bool
	}{
		{"預設:每滿 20 元 1 點,1 點折 1 元", 20, 1, 1, false},
		{"集點卡:每滿 50 元 1 點,10 點折 25 元", 50, 10, 25, false},
		{"花多少折多少,還在容許範圍", 1, 1, 1, false},
		{"折的比花的多", 20, 1, 21, true},
		{"每滿 0 元", 0, 1, 1, true},
		{"負數", 20, -1, 1, true},
		{"0 點折抵", 20, 0, 1, true},
		{"折 0 元", 20, 1, 0, true},
		{"數字太大", maxRuleValue + 1, 1, 1, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rule := LoyaltyRule{SpendPerPoint: tt.spend, RedeemPoints: tt.points, RedeemAmount: tt.amount}
			if err := rule.Validate(); errors.Is(err, ErrInvalid) != tt.wantErr {
				t.Errorf("err = %v,預期錯誤 = %v", err, tt.wantErr)
			}
		})
	}
}
