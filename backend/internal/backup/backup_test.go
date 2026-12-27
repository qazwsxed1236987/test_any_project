package backup

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"snackpos/internal/store/sqlite"
)

func testKey(b byte) []byte { return bytes.Repeat([]byte{b}, keySize) }

func TestEncryptDecrypt(t *testing.T) {
	plain := []byte("營業額 12345 元")
	a, err := Encrypt(testKey(1), plain)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Encrypt(testKey(1), plain)
	if bytes.Equal(a, b) || bytes.Contains(a, plain) {
		t.Error("密文每次都應不同,且不含明文")
	}
	got, err := Decrypt(testKey(1), a)
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("解密 %q %v", got, err)
	}
	if _, err := Decrypt(testKey(2), a); !errors.Is(err, ErrDecrypt) {
		t.Errorf("錯誤金鑰: %v", err)
	}
	// 任何一個 byte 被改動都要被發現
	for i := range a {
		tampered := bytes.Clone(a)
		tampered[i] ^= 1
		if _, err := Decrypt(testKey(1), tampered); err == nil {
			t.Fatalf("第 %d 個 byte 被改卻沒發現", i)
		}
	}
	for _, bad := range [][]byte{nil, []byte("SPBK1\n"), a[:len(a)-1]} {
		if _, err := Decrypt(testKey(1), bad); err == nil {
			t.Errorf("不完整的資料 %d bytes 應失敗", len(bad))
		}
	}
	if _, err := Encrypt([]byte("short"), plain); err == nil {
		t.Error("金鑰長度錯誤應失敗")
	}
}

func TestKeyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secrets", "backup.key")
	first, created, err := LoadOrCreateKey(path)
	if err != nil || !created || len(first) != keySize {
		t.Fatalf("建立金鑰: %v %v", created, err)
	}
	second, created, err := LoadOrCreateKey(path)
	if err != nil || created || !bytes.Equal(first, second) {
		t.Fatalf("應讀回同一把金鑰: %v %v", created, err)
	}
	// 壞掉的金鑰檔絕對不能被覆蓋
	if err := os.WriteFile(path, []byte("oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadOrCreateKey(path); err == nil {
		t.Error("格式錯誤應回傳錯誤")
	}
	if data, _ := os.ReadFile(path); string(data) != "oops" {
		t.Error("原檔案被覆蓋了")
	}
}

func TestExpired(t *testing.T) {
	now := time.Date(2026, 11, 27, 20, 0, 0, 0, time.UTC)
	at := func(daysAgo, hour int) File {
		d := now.AddDate(0, 0, -daysAgo)
		created := time.Date(d.Year(), d.Month(), d.Day(), hour, 0, 0, 0, time.UTC)
		return File{Name: created.Format("01-02 15"), CreatedAt: created}
	}
	files := []File{at(0, 18), at(0, 12), at(1, 21), at(1, 9), at(5, 21), at(5, 9), at(40, 21)}
	var names []string
	for _, f := range expired(files, now, 2, 30) {
		names = append(names, f.Name)
	}
	// 保留:最近 2 份、30 天內每天最後一份。
	want := []string{at(1, 9).Name, at(5, 9).Name, at(40, 21).Name}
	if !slices.Equal(names, want) {
		t.Errorf("要刪除 %v,預期 %v", names, want)
	}
	if got := expired(files, now, 100, 0); len(got) != 0 {
		t.Errorf("在保留數量內不應刪除: %v", got)
	}
}

type env struct {
	dir     string
	dbPath  string
	store   *sqlite.Store
	manager *Manager
}

func newEnv(t *testing.T) env {
	t.Helper()
	dir := t.TempDir()
	e := env{dir: dir, dbPath: filepath.Join(dir, "data", "pos.db")}
	store, err := sqlite.Open(t.Context(), e.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if _, err := store.SeedIfEmpty(t.Context()); err != nil {
		t.Fatal(err)
	}
	e.store = store
	e.manager = NewManager(store, testKey(7), Config{
		Dir: filepath.Join(dir, "backups"), TempDir: filepath.Join(dir, "data"),
		Prefix: "pos", Interval: time.Hour, Location: time.UTC,
	})
	return e
}

func menuCount(t *testing.T, path string) int {
	t.Helper()
	store, err := sqlite.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	items, err := store.ListMenuItems(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return len(items)
}

func TestBackupAndRestore(t *testing.T) {
	e := newEnv(t)
	file, err := e.manager.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(e.dir, "backups", file.Name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("SQLite format 3")) || bytes.Contains(data, []byte("滷肉飯")) {
		t.Error("備份檔含有明文")
	}
	if left, _ := filepath.Glob(filepath.Join(e.dir, "data", tempPattern)); len(left) != 0 {
		t.Errorf("未加密的暫存檔沒有刪除: %v", left)
	}
	entries, _ := os.ReadDir(filepath.Join(e.dir, "backups"))
	if len(entries) != 1 {
		t.Errorf("備份資料夾應只有加密檔,實際 %d 個", len(entries))
	}

	target := filepath.Join(e.dir, "restore", "pos.db")
	req := RestoreRequest{File: path, Key: testKey(7), Target: target, Verify: sqlite.Check, Now: time.Now()}
	previous, err := Restore(t.Context(), req)
	if err != nil || previous != "" {
		t.Fatalf("還原到新位置: %q %v", previous, err)
	}
	want := menuCount(t, e.dbPath)
	if got := menuCount(t, target); got != want || got == 0 {
		t.Errorf("品項 %d,預期 %d", got, want)
	}

	// 覆蓋現有資料庫:舊檔要保留下來
	previous, err = Restore(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(previous); err != nil {
		t.Errorf("原資料庫沒有保留: %v", err)
	}

	// 金鑰錯誤:不可以動到現有資料
	before, _ := os.ReadFile(target)
	req.Key = testKey(8)
	if _, err := Restore(t.Context(), req); !errors.Is(err, ErrDecrypt) {
		t.Errorf("err = %v", err)
	}
	if after, _ := os.ReadFile(target); !bytes.Equal(before, after) {
		t.Error("還原失敗卻改到資料庫")
	}
}

func TestRestoreRejectsNonDatabase(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string][]byte{"garbage": []byte("not a database"), "empty": nil} {
		data, err := Encrypt(testKey(1), content)
		if err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, name+".db.enc")
		if err := os.WriteFile(file, data, 0o600); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(dir, name+".db")
		_, err = Restore(t.Context(), RestoreRequest{File: file, Key: testKey(1), Target: target, Verify: sqlite.Check, Now: time.Now()})
		if err == nil {
			t.Errorf("%s 應被拒絕", name)
		}
		if _, err := os.Stat(target); err == nil {
			t.Errorf("%s 不應產生資料庫", name)
		}
	}
}

func TestListIgnoresOtherFilesAndDue(t *testing.T) {
	e := newEnv(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	e.manager.now = func() time.Time { return now }

	if due, err := e.manager.due(time.Time{}); err != nil || !due {
		t.Fatalf("沒有備份時應該要做: %v %v", due, err)
	}
	if due, _ := e.manager.due(now.Add(-time.Minute)); due {
		t.Error("剛失敗過不應立刻重試")
	}
	if _, err := e.manager.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"important.docx", "other-20261127-120000.000.db.enc", "pos-notadate.db.enc"} {
		if err := os.WriteFile(filepath.Join(e.dir, "backups", name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	files, err := e.manager.List()
	if err != nil || len(files) != 1 {
		t.Fatalf("List = %v %v", files, err)
	}
	if due, _ := e.manager.due(time.Time{}); due {
		t.Error("剛備份完不需要再做")
	}
	now = now.Add(time.Hour)
	if due, _ := e.manager.due(time.Time{}); !due {
		t.Error("超過間隔應該要做")
	}
}

func TestScheduleRunsAtStartAndStops(t *testing.T) {
	e := newEnv(t)
	leftover := filepath.Join(e.dir, "data", "snapshot-crashed")
	if err := os.MkdirAll(leftover, 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		e.manager.Schedule(ctx, slog.New(slog.DiscardHandler))
		close(done)
	}()
	deadline := time.After(5 * time.Second)
	for {
		files, err := e.manager.List()
		if err != nil {
			t.Fatal(err)
		}
		if len(files) == 1 {
			break
		}
		select {
		case <-deadline:
			t.Fatal("啟動後沒有自動備份")
		case <-time.After(10 * time.Millisecond):
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("取消後沒有停止")
	}
	if _, err := os.Stat(leftover); err == nil {
		t.Error("舊的暫存快照沒有清掉")
	}
}
