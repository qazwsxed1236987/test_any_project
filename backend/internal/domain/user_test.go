package domain

import (
	"strings"
	"testing"
)

func TestUserValidate(t *testing.T) {
	u := User{Username: "  Amy.Lin ", DisplayName: " 小美 ", Role: RoleStaff}
	if err := u.Validate(); err != nil || u.Username != "amy.lin" || u.DisplayName != "小美" {
		t.Fatalf("%+v %v", u, err)
	}
	for _, bad := range []User{
		{Username: "ab", DisplayName: "x", Role: RoleStaff},
		{Username: "有中文", DisplayName: "x", Role: RoleStaff},
		{Username: "amy", DisplayName: "", Role: RoleStaff},
		{Username: "amy", DisplayName: "x", Role: "root"},
	} {
		if bad.Validate() == nil {
			t.Errorf("%+v 應該不合法", bad)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		password string
		ok       bool
	}{
		{"short12", false},
		{"八個中文字的密碼啊", true},
		{"PASSWORD", false},
		{"chefamy01", false}, // 和帳號相同
		{"a long passphrase", true},
		{strings.Repeat("a", 129), false},
	}
	for _, tt := range tests {
		if err := ValidatePassword("ChefAmy01", tt.password); (err == nil) != tt.ok {
			t.Errorf("%q: err = %v", tt.password, err)
		}
	}
}
