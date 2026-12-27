// 練習 14:JSON   (完成後  .\learn.ps1 check 14)
package ex14

// MenuItem:請替欄位加上 struct tag,JSON 欄位名稱為 name、price、soldOut,
// 其中 soldOut 為 false 時不要輸出。
type MenuItem struct {
	Name    string // TODO: 加上 tag
	Price   int
	SoldOut bool
}

// Encode 把品項轉成 JSON 字串。
func Encode(item MenuItem) (string, error) {
	// TODO:json.Marshal
	return "", nil
}

// Decode 解析 JSON。遇到格式錯誤、未知欄位、或價格為負數都要回傳錯誤。
func Decode(text string) (MenuItem, error) {
	// TODO:json.NewDecoder(strings.NewReader(text)) + DisallowUnknownFields
	return MenuItem{}, nil
}
