// 第 21 課:密碼雜湊
//
// 規則:資料庫「永遠不存原始密碼」。
// 存的是雜湊:從密碼算得出雜湊,但無法從雜湊算回密碼。
package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"time"
)

func hash(password string, salt []byte, iterations int) []byte {
	// PBKDF2:把雜湊函式重複做很多次,讓猜密碼變得很慢。
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		panic(err) // 只有參數寫錯才會發生
	}
	return key
}

func main() {
	// 1. 單純的 SHA-256:同樣輸入永遠同樣輸出,而且太快 —— 不適合存密碼
	a := sha256.Sum256([]byte("secret123"))
	b := sha256.Sum256([]byte("secret123"))
	fmt.Println("SHA-256 兩次相同:", a == b)

	// 2. 加鹽(salt):每個帳號一段隨機資料,和雜湊存在一起(鹽不需要保密)
	salt1, salt2 := make([]byte, 16), make([]byte, 16)
	rand.Read(salt1) // 安全用途一定用 crypto/rand,不是 math/rand
	rand.Read(salt2)
	h1 := hash("secret123", salt1, 1000)
	h2 := hash("secret123", salt2, 1000)
	fmt.Println("同密碼、不同鹽:")
	fmt.Println(" ", hex.EncodeToString(h1))
	fmt.Println(" ", hex.EncodeToString(h2))

	// 3. 刻意放慢:正式系統用 60 萬次
	for _, n := range []int{1, 1000, 600_000} {
		start := time.Now()
		hash("secret123", salt1, n)
		fmt.Printf("%7d 次花費 %v\n", n, time.Since(start).Round(time.Millisecond))
	}

	// 4. 驗證:用同樣的鹽與次數再算一次,比對結果
	check := func(input string) bool {
		// ConstantTimeCompare:不因為「前幾個 byte 對了」而花不同時間
		return subtle.ConstantTimeCompare(hash(input, salt1, 1000), h1) == 1
	}
	fmt.Println(check("secret123"), check("secret124"))

	// 本專案:internal/auth/password.go
}
