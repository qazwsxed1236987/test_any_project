// 第 14 課:JSON
//
// 前端(Vue)和後端(Go)之間就是用 JSON 交換資料。
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Item 欄位後面的 `json:"..."` 稱為 struct tag,指定 JSON 裡的欄位名稱
type Item struct {
	Name   string `json:"name"`
	Price  int    `json:"price"`
	Note   string `json:"note,omitempty"` // 空值就不輸出
	Secret string `json:"-"`              // 永遠不輸出
	hidden int    // 小寫欄位:json 套件看不到
}

func main() {
	// Go → JSON(Marshal)
	data, err := json.Marshal(Item{Name: "滷肉飯", Price: 35, Secret: "成本 15", hidden: 1})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(data))

	// JSON → Go(Unmarshal),要傳指標才寫得進去
	var item Item
	input := `{"name":"牛肉麵","price":140,"unknown":true}`
	if err := json.Unmarshal([]byte(input), &item); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%+v\n", item) // 多的欄位預設被忽略

	// Decoder 從串流讀取,可以設定嚴格模式(API 伺服器常用)
	dec := json.NewDecoder(strings.NewReader(input))
	dec.DisallowUnknownFields()
	fmt.Println(dec.Decode(&item)) // 會回報未知欄位

	// Encoder 直接寫到某個 io.Writer
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(map[string]any{"items": []Item{item}, "total": 140}); err != nil {
		fmt.Println(err)
	}

	// nil slice → null;空 slice → []
	var a []int
	b := []int{}
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	fmt.Println(string(x), string(y))
}
