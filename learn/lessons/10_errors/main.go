// 第 10 課:錯誤處理
//
// Go 沒有 try/catch。錯誤就是一個普通的回傳值,型別是 error:
//
//	type error interface { Error() string }
package main

import (
	"errors"
	"fmt"
	"strconv"
)

// ErrSoldOut 是 sentinel error:事先宣告好、讓呼叫端比對
var ErrSoldOut = errors.New("已售完")

// StockError 是自訂錯誤型別:需要攜帶額外資料時使用
type StockError struct {
	Item string
	Left int
}

func (e *StockError) Error() string {
	return fmt.Sprintf("%s 只剩 %d 份", e.Item, e.Left)
}

var stock = map[string]int{"滷肉飯": 5, "牛肉麵": 0}

func order(item string, qty int) error {
	left, ok := stock[item]
	switch {
	case !ok:
		return fmt.Errorf("沒有「%s」這道菜", item)
	case left == 0:
		// %w 包裝(wrap)原始錯誤:加上說明,同時保留原本的錯誤供比對
		return fmt.Errorf("點 %s 失敗: %w", item, ErrSoldOut)
	case qty > left:
		return &StockError{Item: item, Left: left}
	}
	stock[item] -= qty
	return nil
}

func orderFromText(item, qtyText string) error {
	qty, err := strconv.Atoi(qtyText)
	if err != nil {
		return fmt.Errorf("數量 %q 不是數字: %w", qtyText, err) // 早點 return
	}
	return order(item, qty) // 成功時 err 是 nil
}

func main() {
	tests := []struct{ item, qty string }{
		{"滷肉飯", "2"}, {"牛肉麵", "1"}, {"滷肉飯", "99"}, {"龍蝦", "1"}, {"滷肉飯", "兩碗"},
	}
	for _, t := range tests {
		err := orderFromText(t.item, t.qty)

		var stockErr *StockError
		var numErr *strconv.NumError
		switch {
		case err == nil:
			fmt.Println("成功")
		case errors.Is(err, ErrSoldOut): // 是不是(或包著)某個特定錯誤
			fmt.Println("請改點別的 —", err)
		case errors.As(err, &stockErr): // 是不是某個型別,是的話取出來用
			fmt.Println("最多可點", stockErr.Left)
		case errors.As(err, &numErr):
			fmt.Println("輸入格式錯誤 —", err)
		default:
			fmt.Println("其他錯誤 —", err)
		}
	}

	// panic 是給「程式寫錯了」的情況(例如索引超出範圍),不要拿來做一般錯誤處理。
	// 可預期的失敗(輸入錯誤、找不到資料、網路斷線)一律回傳 error。
}
