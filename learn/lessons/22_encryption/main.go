// 第 22 課:加密
//
// 雜湊和加密不一樣:
//
//	雜湊:不可逆。用在「只需要比對」的資料(密碼)。
//	加密:有金鑰就能還原。用在「之後要讀回來」的資料(備份)。
package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func main() {
	// AES-256 的金鑰是 32 bytes 亂數。誰拿到金鑰就能解密,遺失金鑰就永遠打不開。
	key := make([]byte, 32)
	rand.Read(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		fmt.Println(err)
		return
	}
	// GCM 模式同時提供「保密」與「防竄改」。
	// 每次加密需要不重複的 nonce;這個函式會自動產生並附在密文前面。
	gcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		fmt.Println(err)
		return
	}

	plain := []byte("今日營業額 12,345 元")
	first := gcm.Seal(nil, nil, plain, nil)
	second := gcm.Seal(nil, nil, plain, nil)
	fmt.Println("密文 1:", hex.EncodeToString(first))
	fmt.Println("密文 2:", hex.EncodeToString(second))
	fmt.Println("同樣內容,密文不同;長度比明文多", len(first)-len(plain), "bytes")

	decrypted, err := gcm.Open(nil, nil, first, nil)
	fmt.Println("解密:", string(decrypted), err)

	// 改掉任何一個 bit,解密就會失敗,不會得到錯誤的資料
	first[len(first)-1] ^= 1
	_, err = gcm.Open(nil, nil, first, nil)
	fmt.Println("竄改後:", err)

	// 附加認證資料(AAD):不加密,但同樣防竄改。本專案用它保護檔頭。
	sealed := gcm.Seal(nil, nil, plain, []byte("版本1"))
	_, err = gcm.Open(nil, nil, sealed, []byte("版本2"))
	fmt.Println("檔頭不符:", err)

	// 原則:使用標準函式庫的現成方法,不要自己設計加密演算法。
	// 本專案:internal/backup/crypto.go
	// HTTPS 也是加密,保護「傳輸中」的資料:internal/tlscert
}
