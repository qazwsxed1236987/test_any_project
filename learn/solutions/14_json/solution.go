// 練習 14 參考解答
package ex14

import (
	"encoding/json"
	"errors"
	"strings"
)

// MenuItem 是菜單品項。
type MenuItem struct {
	Name    string `json:"name"`
	Price   int    `json:"price"`
	SoldOut bool   `json:"soldOut,omitempty"`
}

// Encode 轉成 JSON。
func Encode(item MenuItem) (string, error) {
	data, err := json.Marshal(item)
	return string(data), err
}

// Decode 嚴格解析。
func Decode(text string) (MenuItem, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.DisallowUnknownFields()
	var item MenuItem
	if err := dec.Decode(&item); err != nil {
		return MenuItem{}, err
	}
	if item.Price < 0 {
		return MenuItem{}, errors.New("價格不可為負")
	}
	return item, nil
}
