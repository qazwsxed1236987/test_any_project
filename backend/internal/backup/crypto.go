// Package backup 負責加密備份:定時產生資料庫快照、加密、保留策略與還原。
package backup

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const keySize = 32 // AES-256

// magic 寫在每個備份檔開頭,標示格式版本。
var magic = []byte("SPBK1\n")

// ErrDecrypt 代表金鑰不對,或檔案被修改、損壞。
var ErrDecrypt = errors.New("無法解密:金鑰不正確,或備份檔已損壞")

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != keySize {
		return nil, fmt.Errorf("金鑰長度需為 %d bytes", keySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	// GCM 是「認證加密」:除了保密,還能偵測資料是否被改過。
	// 這個版本會自動產生隨機 nonce 並放在密文前面,避免自己管理 nonce 出錯。
	return cipher.NewGCMWithRandomNonce(block)
}

// Encrypt 回傳 magic + 密文。
func Encrypt(key, plaintext []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	// magic 作為「附加認證資料」:不加密,但被改過一樣會解密失敗。
	// bytes.Clone 讓結果寫在新的記憶體,不會改到全域變數 magic。
	return gcm.Seal(bytes.Clone(magic), nil, plaintext, magic), nil
}

// Decrypt 是 Encrypt 的反向操作。
func Decrypt(key, data []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	body, ok := bytes.CutPrefix(data, magic)
	if !ok {
		return nil, errors.New("不是本系統的備份檔")
	}
	plaintext, err := gcm.Open(nil, nil, body, magic)
	if err != nil {
		return nil, ErrDecrypt
	}
	return plaintext, nil
}

// LoadKey 讀取金鑰檔(64 個十六進位字元)。
func LoadKey(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("讀取備份金鑰: %w", err)
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(data)))
	if err != nil || len(key) != keySize {
		return nil, fmt.Errorf("備份金鑰檔 %s 格式錯誤", path)
	}
	return key, nil
}

// LoadOrCreateKey 讀取金鑰;檔案不存在時產生新的。created 表示是否剛產生。
//
// 金鑰遺失 = 備份永遠打不開。所以:
//   - 已存在但格式錯誤時回傳錯誤,絕不覆蓋
//   - 用 O_EXCL 建立,即使同時啟動兩個程式也不會互相蓋掉
func LoadOrCreateKey(path string) (key []byte, created bool, err error) {
	if _, err := os.Stat(path); err == nil {
		key, err := LoadKey(path)
		return key, false, err
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, false, err
	}

	key = make([]byte, keySize)
	rand.Read(key)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, false, err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, false, fmt.Errorf("建立備份金鑰: %w", err)
	}
	// 寫入檔案時,Close 的錯誤也要檢查,資料可能到這時才寫失敗。
	_, writeErr := f.WriteString(hex.EncodeToString(key) + "\n")
	if err := errors.Join(writeErr, f.Sync(), f.Close()); err != nil {
		os.Remove(path)
		return nil, false, fmt.Errorf("寫入備份金鑰: %w", err)
	}
	return key, true, nil
}
