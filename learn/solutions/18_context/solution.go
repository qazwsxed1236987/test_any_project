// 練習 18 參考解答
package ex18

import "context"

// WaitDish 等待出餐。
func WaitDish(ctx context.Context, ready <-chan string) (string, error) {
	select {
	case dish := <-ready:
		return dish, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
