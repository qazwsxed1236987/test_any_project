package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	extension   = ".db.enc"
	timeLayout  = "20060102-150405.000" // Go 用這個固定的「參考時間」描述格式
	tempPattern = "snapshot-*"

	keepRecent = 20 // 最近的幾份一定保留
	keepDays   = 30 // 最近幾天內,每天另外保留最後一份

	retryDelay = 10 * time.Minute // 備份失敗後多久再試
)

// Snapshotter 能把資料庫一致的複本寫到指定路徑(由 sqlite.Store 實作)。
type Snapshotter interface {
	Snapshot(ctx context.Context, dest string) error
}

// Config 是 Manager 的設定。
type Config struct {
	Dir      string        // 備份檔放哪裡(可指向隨身碟或雲端同步資料夾)
	TempDir  string        // 加密前的暫存快照,應和資料庫放一起,不要放在 Dir
	Prefix   string        // 檔名開頭,例如 "snackpos"
	KeyPath  string        // 只用來顯示給管理者
	Interval time.Duration // 自動備份間隔,0 代表不自動
	Location *time.Location
}

// File 是一個備份檔。
type File struct {
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

// Status 是管理畫面顯示的備份狀態。
type Status struct {
	Dir           string  `json:"dir"`
	KeyPath       string  `json:"keyPath"`
	IntervalHours float64 `json:"intervalHours"`
	LastError     string  `json:"lastError"`
	Files         []File  `json:"files"` // 新的在前
}

// Manager 管理備份。
type Manager struct {
	source Snapshotter
	key    []byte
	cfg    Config
	now    func() time.Time

	running sync.Mutex // 同一時間只做一份備份

	mu        sync.Mutex // 保護 lastError(查狀態時不必等備份做完)
	lastError string
}

// NewManager 建立 Manager。
func NewManager(source Snapshotter, key []byte, cfg Config) *Manager {
	if cfg.Location == nil {
		cfg.Location = time.Local
	}
	return &Manager{source: source, key: key, cfg: cfg, now: time.Now}
}

// Run 立刻做一份加密備份,並依保留策略刪除舊檔。
func (m *Manager) Run(ctx context.Context) (File, error) {
	m.running.Lock()
	defer m.running.Unlock()

	file, err := m.create(ctx)
	if err == nil {
		err = m.prune()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err != nil {
		m.lastError = err.Error()
		return file, err
	}
	m.lastError = ""
	return file, nil
}

func (m *Manager) create(ctx context.Context) (File, error) {
	if err := os.MkdirAll(m.cfg.Dir, 0o700); err != nil {
		return File{}, fmt.Errorf("建立備份資料夾: %w", err)
	}
	// 1. 在暫存資料夾做快照(未加密),函式結束一定刪掉。
	tempDir, err := os.MkdirTemp(m.cfg.TempDir, tempPattern)
	if err != nil {
		return File{}, fmt.Errorf("建立暫存資料夾: %w", err)
	}
	defer os.RemoveAll(tempDir)

	snapshot := filepath.Join(tempDir, "snapshot.db")
	if err := m.source.Snapshot(ctx, snapshot); err != nil {
		return File{}, fmt.Errorf("建立資料庫快照: %w", err)
	}
	plaintext, err := os.ReadFile(snapshot)
	if err != nil {
		return File{}, err
	}
	// 2. 加密。
	encrypted, err := Encrypt(m.key, plaintext)
	if err != nil {
		return File{}, fmt.Errorf("加密備份: %w", err)
	}
	// 3. 先寫成 .tmp,完整寫完才改名:
	//    中途斷電只會留下 .tmp,不會出現看似正常的半個備份。
	now := m.now().In(m.cfg.Location)
	name := m.cfg.Prefix + "-" + now.Format(timeLayout) + extension
	path := filepath.Join(m.cfg.Dir, name)
	if err := writeFileSync(path+".tmp", encrypted); err != nil {
		os.Remove(path + ".tmp")
		return File{}, fmt.Errorf("寫入備份: %w", err)
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		return File{}, fmt.Errorf("完成備份: %w", err)
	}
	return File{Name: name, Size: int64(len(encrypted)), CreatedAt: now}, nil
}

// writeFileSync 寫檔並要求作業系統真的寫到磁碟。
func writeFileSync(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	return errors.Join(writeErr, f.Sync(), f.Close())
}

// List 回傳本系統的備份檔,新的在前。其他檔案一律忽略(也就不會被刪)。
func (m *Manager) List() ([]File, error) {
	entries, err := os.ReadDir(m.cfg.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []File{}, nil
	}
	if err != nil {
		return nil, err
	}
	files := []File{}
	for _, entry := range entries {
		stamp, ok := strings.CutPrefix(entry.Name(), m.cfg.Prefix+"-")
		if !ok || entry.IsDir() {
			continue
		}
		stamp, ok = strings.CutSuffix(stamp, extension)
		if !ok {
			continue
		}
		created, err := time.ParseInLocation(timeLayout, stamp, m.cfg.Location)
		if err != nil {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		files = append(files, File{Name: entry.Name(), Size: info.Size(), CreatedAt: created})
	}
	slices.SortFunc(files, func(a, b File) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return files, nil
}

// Status 回傳目前狀態。
func (m *Manager) Status() (Status, error) {
	files, err := m.List()
	if err != nil {
		return Status{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return Status{
		Dir:           m.cfg.Dir,
		KeyPath:       m.cfg.KeyPath,
		IntervalHours: m.cfg.Interval.Hours(),
		LastError:     m.lastError,
		Files:         files,
	}, nil
}

// expired 依保留策略挑出可以刪除的檔案。files 必須由新到舊排序。
//
// 寫成純函式(不碰磁碟),刪檔邏輯才能放心測試。
func expired(files []File, now time.Time, recent, days int) []File {
	cutoff := now.AddDate(0, 0, -days)
	seenDay := make(map[string]bool)
	var result []File
	for i, f := range files {
		day := f.CreatedAt.Format(time.DateOnly)
		latestOfDay := !seenDay[day] // 由新到舊,第一個遇到的就是當天最後一份
		seenDay[day] = true
		if i < recent || (latestOfDay && f.CreatedAt.After(cutoff)) {
			continue
		}
		result = append(result, f)
	}
	return result
}

func (m *Manager) prune() error {
	files, err := m.List()
	if err != nil {
		return err
	}
	var errs []error
	for _, f := range expired(files, m.now().In(m.cfg.Location), keepRecent, keepDays) {
		if err := os.Remove(filepath.Join(m.cfg.Dir, f.Name)); err != nil {
			errs = append(errs, fmt.Errorf("刪除舊備份: %w", err))
		}
	}
	return errors.Join(errs...) // 沒有錯誤時回傳 nil
}

// due 回報現在是否該做自動備份。
func (m *Manager) due(lastAttempt time.Time) (bool, error) {
	files, err := m.List()
	if err != nil {
		return false, err
	}
	now := m.now()
	if len(files) > 0 && now.Sub(files[0].CreatedAt) < m.cfg.Interval {
		return false, nil
	}
	return lastAttempt.IsZero() || now.Sub(lastAttempt) >= min(retryDelay, m.cfg.Interval), nil
}

// Schedule 持續執行自動備份,直到 ctx 被取消。請用 goroutine 呼叫。
//
// 每分鐘檢查「距離上次備份是否夠久」,而不是直接用很長的計時器:
// 電腦休眠或系統重開後,也能在一分鐘內補做。
func (m *Manager) Schedule(ctx context.Context, log *slog.Logger) {
	if m.cfg.Interval <= 0 {
		return
	}
	m.removeStaleSnapshots(log)

	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	var lastAttempt time.Time
	for {
		due, err := m.due(lastAttempt)
		if err != nil {
			log.Error("檢查備份失敗", "error", err)
		}
		if due {
			lastAttempt = m.now()
			if file, err := m.Run(ctx); err != nil {
				log.Error("自動備份失敗", "error", err)
			} else {
				log.Info("自動備份完成", "file", file.Name, "bytes", file.Size)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// removeStaleSnapshots 清掉上次當機時可能留下的未加密暫存檔。
func (m *Manager) removeStaleSnapshots(log *slog.Logger) {
	leftovers, err := filepath.Glob(filepath.Join(m.cfg.TempDir, tempPattern))
	if err != nil {
		return
	}
	for _, path := range leftovers {
		if err := os.RemoveAll(path); err != nil {
			log.Warn("無法刪除暫存快照,請手動刪除", "path", path, "error", err)
		}
	}
}
