// 練習 10:錯誤處理   (完成後  .\learn.ps1 check 10)
package ex10

import (
	"errors"
	"fmt"
)

// ErrEmpty 代表沒有輸入。
var ErrEmpty = errors.New("請輸入數量")

// QtyError 代表數量超出範圍。
type QtyError struct{ Qty int }

// Error 實作 error 介面。
func (e *QtyError) Error() string { return fmt.Sprintf("數量 %d 超出 1 到 99", e.Qty) }

// ParseQty 把文字轉成數量:
//   - 去掉前後空白後是空字串 → 回傳 ErrEmpty
//   - 不是整數             → 回傳「用 %w 包裝過」的 strconv 錯誤
//   - 不在 1 到 99         → 回傳 *QtyError
//
// 提示:strings.TrimSpace、strconv.Atoi、fmt.Errorf
func ParseQty(text string) (int, error) {
	// TODO
	return 0, nil
}
