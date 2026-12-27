// 練習 16 參考解答
package ex16

import "sync"

// CookAll 同時料理所有餐點。
func CookAll(dishes []string, cook func(string) string) []string {
	results := make([]string, len(dishes))
	var wg sync.WaitGroup
	for i, dish := range dishes {
		wg.Go(func() { results[i] = cook(dish) })
	}
	wg.Wait()
	return results
}
