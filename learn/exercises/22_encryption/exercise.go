// 練習 22:AES-GCM 加密   (完成後  .\learn.ps1 check 22)
package ex22

// Seal 用 32 bytes 金鑰加密,回傳含 nonce 的密文。
// 步驟:aes.NewCipher → cipher.NewGCMWithRandomNonce → gcm.Seal(nil, nil, plain, nil)
// 金鑰長度不是 32 時回傳錯誤。
func Seal(key, plain []byte) ([]byte, error) {
	// TODO
	return nil, nil
}

// Open 解密 Seal 的結果;金鑰錯誤或資料被改過要回傳錯誤。
func Open(key, sealed []byte) ([]byte, error) {
	// TODO:兩個函式建立 gcm 的步驟一樣,可以抽成一個小函式
	return nil, nil
}
