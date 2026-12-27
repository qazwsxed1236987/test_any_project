// 練習 11:匯出與私有   (完成後  .\learn.ps1 check 11)
//
// 規則:Format 要給其他套件用(大寫);拆分邏輯寫在小寫的輔助函式裡。
package ex11

// Format 把非負整數金額加上千分位與 $,例如 1234567 → "$1,234,567"。
func Format(amount int) string {
	// TODO:呼叫 withCommas
	return ""
}

// withCommas 為數字字串加上千分位,例如 "12345" → "12,345"。
func withCommas(digits string) string {
	// TODO:長度超過 3 時,切成「前面部分」和「最後三碼」,對前面部分再呼叫自己
	return ""
}
