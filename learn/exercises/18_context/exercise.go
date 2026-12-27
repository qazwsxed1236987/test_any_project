// 練習 18:context   (完成後  .\learn.ps1 check 18)
package ex18

import "context"

// WaitDish 等待廚房出餐:
//   - ready 收到菜名 → 回傳菜名
//   - ctx 先被取消或逾時 → 回傳空字串和 ctx.Err()
func WaitDish(ctx context.Context, ready <-chan string) (string, error) {
	// TODO:使用 select
	return "", nil
}
