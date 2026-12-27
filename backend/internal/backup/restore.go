package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// RestoreRequest 是還原備份的參數。
type RestoreRequest struct {
	File   string // 加密備份檔
	Key    []byte
	Target string // 要還原成哪個資料庫檔
	// Verify 檢查解密出來的資料庫是否完好。
	Verify func(ctx context.Context, path string) error
	Now    time.Time
}

// Restore 把備份還原成資料庫。必須在系統停止時執行。
//
// 原本的資料庫不會刪除,而是改名保留;回傳它的新路徑(原本沒有資料庫時為空字串)。
// 任何一步失敗,原本的資料都維持原狀。
func Restore(ctx context.Context, req RestoreRequest) (previous string, err error) {
	data, err := os.ReadFile(req.File)
	if err != nil {
		return "", fmt.Errorf("讀取備份檔: %w", err)
	}
	plaintext, err := Decrypt(req.Key, data)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(req.Target)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	tempDir, err := os.MkdirTemp(dir, tempPattern)
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tempDir)

	restored := filepath.Join(tempDir, "restored.db")
	if err := writeFileSync(restored, plaintext); err != nil {
		return "", err
	}
	// 先確認內容完好,才動現有的資料。
	if err := req.Verify(ctx, restored); err != nil {
		return "", fmt.Errorf("備份內容檢查失敗: %w", err)
	}

	aside := req.Target + ".before-restore-" + req.Now.Format("20060102-150405")
	moved, err := moveDatabase(req.Target, aside)
	if err != nil {
		return "", fmt.Errorf("無法移開現有資料庫(系統是否還在執行?): %w", err)
	}
	if err := os.Rename(restored, req.Target); err != nil {
		_, undo := moveDatabase(aside, req.Target)
		return "", errors.Join(err, undo)
	}
	if !moved {
		return "", nil
	}
	return aside, nil
}

// moveDatabase 把資料庫和它的 -wal、-shm 檔一起改名。
//
// 三個必須一起移動:舊的 -wal 若留在原地,會被套用到還原的資料庫上而毀損資料。
// 中途失敗時把已移動的改回去。
func moveDatabase(from, to string) (moved bool, err error) {
	var done []string
	for _, suffix := range []string{"", "-wal", "-shm"} {
		err := os.Rename(from+suffix, to+suffix)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			for _, s := range done {
				err = errors.Join(err, os.Rename(to+s, from+s))
			}
			return false, err
		}
		done = append(done, suffix)
	}
	return len(done) > 0, nil
}
