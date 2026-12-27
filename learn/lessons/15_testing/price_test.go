// 測試規則:
//   - 檔名以 _test.go 結尾
//   - 函式名稱 TestXxx(t *testing.T)
//   - 不符預期時呼叫 t.Errorf(繼續跑)或 t.Fatalf(立刻停止)
package main

import "testing"

func TestDiscounted(t *testing.T) {
	// 表格驅動測試:每一列是一個情境
	tests := []struct {
		name  string
		total int
		want  int
	}{
		{"未達門檻", 299, 299},
		{"剛好達門檻", 300, 270},
		{"捨去小數", 305, 274},
		{"零元", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { // 子測試,失敗時看得出是哪一個
			if got := Discounted(tt.total); got != tt.want {
				t.Errorf("Discounted(%d) = %d,預期 %d", tt.total, got, tt.want)
			}
		})
	}
}

// 【動手試試】把 price.go 的 >= 改成 >,看哪個測試抓到錯誤。
// 常用指令:
//   go test ./...               測試整個模組
//   go test -run Discounted     只跑名稱符合的測試
//   go test -cover              看覆蓋率
//   go test -count=1            不使用快取結果
