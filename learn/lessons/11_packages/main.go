// 第 11 課:套件與模組
//
// 模組(module):整個專案,由 go.mod 定義名稱。這裡的模組名稱是 learn。
// 套件(package):一個資料夾。匯入路徑 = 模組名稱 + 資料夾路徑。
package main

import (
	"fmt"

	"learn/lessons/11_packages/shop"
)

func main() {
	total := shop.Total(200)
	fmt.Println(shop.Format(total), "服務費率", shop.ServiceRate)

	// 取消下面的註解會編譯失敗,因為小寫開頭是私有的:
	// fmt.Println(shop.fee(200))

	// 常用指令:
	//   go mod init 名稱    建立新模組
	//   go get 套件@版本    加入第三方套件
	//   go mod tidy         整理 go.mod(加入缺的、移除沒用的)
	//
	// 規則:
	//   - 匯入了卻沒使用 = 編譯錯誤
	//   - 套件之間不能互相循環匯入(A→B→A)
	//   - 名為 internal 的資料夾,只有它上層目錄內的程式可以匯入
}
