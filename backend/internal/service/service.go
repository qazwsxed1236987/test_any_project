// Package service 是「使用案例」層:把一個操作需要的讀取、規則檢查、寫入串起來,
// 並決定哪些步驟必須放在同一個資料庫交易裡。
package service

import (
	"context"
	"sync"
	"time"

	"snackpos/internal/auth"
	"snackpos/internal/domain"
)

// Repository 是 service 需要的資料存取能力。
//
// Go 的慣例是「介面定義在使用端」:service 宣告自己需要什麼,
// sqlite 套件只要剛好有這些方法就算實作了介面,完全不需要宣告 implements。
type Repository interface {
	ListCategories(ctx context.Context) ([]domain.Category, error)
	ListMenuItems(ctx context.Context) ([]domain.MenuItem, error)
	GetMenuItem(ctx context.Context, id int64) (domain.MenuItem, error)
	CreateMenuItem(ctx context.Context, item *domain.MenuItem) error
	UpdateMenuItem(ctx context.Context, item domain.MenuItem) error

	ListTables(ctx context.Context) ([]domain.Table, error)
	GetTable(ctx context.Context, id int64) (domain.Table, error)
	CreateTable(ctx context.Context, table *domain.Table) error
	UpdateTable(ctx context.Context, table domain.Table) error

	NextOrderSeq(ctx context.Context, date string) (int, error)
	CreateOrder(ctx context.Context, order *domain.Order) error
	AddOrderItem(ctx context.Context, item *domain.OrderItem) error
	GetOrder(ctx context.Context, id int64) (domain.Order, error)
	// ListOrders 依狀態查訂單;date 為空字串代表不限開單日。
	ListOrders(ctx context.Context, status domain.OrderStatus, date string) ([]domain.Order, error)
	UpdateOrder(ctx context.Context, order domain.Order) error
	UpdateOrderItemStatus(ctx context.Context, itemID int64, status domain.ItemStatus) error
	ListKitchenItems(ctx context.Context) ([]domain.KitchenItem, error)

	SalesReport(ctx context.Context, from, to string) (domain.SalesReport, error)

	UserRepository   // 介面可以內嵌介面,定義在 auth.go
	MemberRepository // 定義在 members.go
}

// Store 是 Repository 加上交易能力。
type Store interface {
	Repository
	// InTx 在交易中執行 fn:fn 回傳 nil 就 commit,否則 rollback。
	// fn 裡面必須使用傳入的 repo,不能用外層的 Store。
	InTx(ctx context.Context, fn func(repo Repository) error) error
}

// Notifier 用來通知其他裝置「資料變了,請重新抓取」。
type Notifier interface {
	Publish(topic string)
}

// 通知主題。
const (
	TopicMenu    = "menu"
	TopicTables  = "tables"
	TopicOrders  = "orders"
	TopicMembers = "members" // 會員、點數或集點方案
)

type noopNotifier struct{}

func (noopNotifier) Publish(string) {}

// Service 提供系統所有操作,可被多個 goroutine 同時使用。
// 會變動的欄位(限制器、setupCode)各自有鎖保護。
type Service struct {
	store  Store
	notify Notifier
	now    func() time.Time
	loc    *time.Location

	hasher       auth.Hasher
	decoyHash    string // 帳號不存在時拿來比對的假雜湊
	loginLimit   *auth.Limiter
	addressLimit *auth.Limiter
	lookupLimit  *auth.Limiter // 查會員的次數

	setupMu   sync.Mutex
	setupCode string
}

// Option 是 functional options 模式:New 的選填參數。
type Option func(*Service)

// WithNotifier 設定即時通知的實作。
func WithNotifier(n Notifier) Option { return func(s *Service) { s.notify = n } }

// WithClock 替換時間來源(測試與產生示範資料時使用)。
func WithClock(now func() time.Time) Option { return func(s *Service) { s.now = now } }

// WithLocation 設定營業日與時段所用的時區。
func WithLocation(loc *time.Location) Option { return func(s *Service) { s.loc = loc } }

// WithHasher 調整密碼雜湊強度(只應在測試中調低)。
func WithHasher(h auth.Hasher) Option { return func(s *Service) { s.hasher = h } }

// New 建立 Service。
func New(store Store, opts ...Option) *Service {
	s := &Service{
		store:        store,
		notify:       noopNotifier{},
		now:          time.Now,
		loc:          time.Local,
		hasher:       auth.Hasher{Iterations: auth.DefaultIterations},
		loginLimit:   auth.NewLimiter(loginAttempts, attemptWindow),
		addressLimit: auth.NewLimiter(addressAttempts, attemptWindow),
		lookupLimit:  auth.NewLimiter(memberLookups, memberLookupWindow),
	}
	for _, opt := range opts {
		opt(s)
	}
	// 失敗只可能發生在次數設定錯誤;此時假雜湊是空字串,驗證一樣回 false。
	s.decoyHash, _ = s.hasher.Hash(auth.NewToken())
	return s
}

// localNow 回傳營業時區的現在時間。
func (s *Service) localNow() time.Time { return s.now().In(s.loc) }

// publish 只能在資料「成功寫入之後」呼叫,否則別的裝置可能抓到舊資料。
func (s *Service) publish(topics ...string) {
	for _, t := range topics {
		s.notify.Publish(t)
	}
}
