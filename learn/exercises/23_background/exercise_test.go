package ex23

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveSafely(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "backup.txt")
	for _, content := range []string{"v1", "v2"} {
		if err := SaveSafely(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != content {
			t.Fatalf("內容 %q %v,預期 %q", got, err, content)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Errorf("不應留下暫存檔,目前有 %d 個檔案", len(entries))
	}
	// 讓暫存檔寫不進去:在暫存檔的位置放一個資料夾
	if err := os.Mkdir(path+".tmp", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := SaveSafely(path, []byte("v3")); err == nil {
		t.Error("寫入失敗應回傳錯誤")
	}
	if got, _ := os.ReadFile(path); string(got) != "v2" {
		t.Errorf("失敗時原檔被改成 %q", got)
	}
}

func TestEvery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runs := make(chan struct{}, 100)
	done := make(chan struct{})
	go func() {
		Every(ctx, 10*time.Millisecond, func() {
			select {
			case runs <- struct{}{}:
			default:
			}
		})
		close(done)
	}()
	for i := range 3 {
		select {
		case <-runs:
		case <-time.After(time.Second):
			t.Fatalf("第 %d 次執行沒有發生", i+1)
		}
	}
	select {
	case <-done:
		t.Fatal("ctx 還沒取消就返回了")
	default:
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("取消後沒有返回")
	}

	// 間隔很長時,第一次仍要立刻執行
	ctx2, cancel2 := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel2()
	count := 0
	Every(ctx2, time.Hour, func() { count++ })
	if count != 1 {
		t.Errorf("執行 %d 次,預期立刻執行 1 次", count)
	}
}
