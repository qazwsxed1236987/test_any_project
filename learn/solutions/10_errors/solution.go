// 練習 10 參考解答
package ex10

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrEmpty 代表沒有輸入。
var ErrEmpty = errors.New("請輸入數量")

// QtyError 代表數量超出範圍。
type QtyError struct{ Qty int }

// Error 實作 error 介面。
func (e *QtyError) Error() string { return fmt.Sprintf("數量 %d 超出 1 到 99", e.Qty) }

// ParseQty 解析數量。
func ParseQty(text string) (int, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return 0, ErrEmpty
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("數量格式錯誤: %w", err)
	}
	if n < 1 || n > 99 {
		return 0, &QtyError{Qty: n}
	}
	return n, nil
}
