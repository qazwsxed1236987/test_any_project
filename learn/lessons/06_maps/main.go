// 第 06 課:map(鍵值對照表)
package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	// map[鍵型別]值型別
	prices := map[string]int{
		"滷肉飯": 35,
		"紅茶":  20,
	}
	prices["牛肉麵"] = 140  // 新增或覆蓋
	delete(prices, "紅茶") // 刪除

	fmt.Println(prices["滷肉飯"], len(prices))

	// 查不到的鍵會得到「零值」,分不出是 0 元還是不存在
	fmt.Println(prices["龍蝦"])
	// 用第二個回傳值判斷(comma ok 寫法)
	if p, ok := prices["龍蝦"]; !ok {
		fmt.Println("菜單上沒有龍蝦")
	} else {
		fmt.Println(p)
	}

	// 計數:零值讓累加很方便
	sold := map[string]int{}
	for _, name := range []string{"滷肉飯", "牛肉麵", "滷肉飯"} {
		sold[name]++
	}
	fmt.Println(sold)

	// ★ map 的走訪順序是「隨機」的,需要固定順序就先排序鍵
	keys := slices.Sorted(maps.Keys(prices))
	for _, k := range keys {
		fmt.Println(k, prices[k])
	}

	// ★ 只宣告沒有 make 的 map 是 nil:可以讀,寫入會 panic
	var bad map[string]int
	fmt.Println(bad["x"])
	// bad["x"] = 1  // 取消註解試試看
	good := make(map[string]int)
	good["x"] = 1
	fmt.Println(good)
}
