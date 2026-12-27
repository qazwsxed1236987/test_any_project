// 練習 04 參考解答
package ex04

import "errors"

// Change 回傳找零。
func Change(total, received int) (int, error) {
	if received < total {
		return 0, errors.New("金額不足")
	}
	return received - total, nil
}

// Average 回傳平均值。
func Average(numbers ...int) (int, error) {
	if len(numbers) == 0 { // 先處理特殊情況,提早 return
		return 0, errors.New("沒有數字")
	}
	sum := 0
	for _, n := range numbers {
		sum += n
	}
	return sum / len(numbers), nil
}
