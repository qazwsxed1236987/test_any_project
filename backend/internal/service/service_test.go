// 套件名稱加上 _test 代表「從外部使用者的角度」測試,
// 也避免 service → sqlite → service 的循環匯入。
package service_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"snackpos/internal/auth"
	"snackpos/internal/domain"
	"snackpos/internal/service"
	"snackpos/internal/store/sqlite"
)

type fixture struct {
	svc    *service.Service
	items  map[string]domain.MenuItem
	tables map[string]domain.TableView
	clock  time.Time
	topics topicLog

	lookups int64 // points 查過幾次會員
}

// topicLog 記下 service 發出的通知。有些測試會從多個 goroutine 同時呼叫,所以要上鎖。
type topicLog struct {
	mu     sync.Mutex
	topics []string
}

func (l *topicLog) Publish(topic string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.topics = append(l.topics, topic)
}

// take 取出到目前為止的通知,並重新開始記。
func (l *topicLog) take() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	topics := l.topics
	l.topics = nil
	return topics
}

// newFixture 為每個測試建立全新的資料庫,測試之間互不影響。
func newFixture(t *testing.T) *fixture {
	t.Helper() // 失敗時回報呼叫端的行號
	ctx := context.Background()

	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() }) // 測試結束自動執行
	if _, err := store.SeedIfEmpty(ctx); err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		clock:  time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC),
		items:  map[string]domain.MenuItem{},
		tables: map[string]domain.TableView{},
	}
	f.svc = service.New(store,
		service.WithLocation(time.UTC),
		service.WithClock(func() time.Time { return f.clock }),
		service.WithNotifier(&f.topics),
		service.WithHasher(auth.Hasher{Iterations: 1000}))

	menu, err := f.svc.Menu(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range menu.Items {
		f.items[item.Name] = item
	}
	tables, err := f.svc.Tables(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		f.tables[table.Name] = table
	}
	return f
}

func (f *fixture) line(name string, qty int) service.ItemRequest {
	return service.ItemRequest{MenuItemID: f.items[name].ID, Qty: qty}
}

func (f *fixture) dineIn(table string, lines ...service.ItemRequest) service.OrderRequest {
	id := f.tables[table].ID
	return service.OrderRequest{Type: domain.DineIn, TableID: &id, Guests: 2, Items: lines}
}

func (f *fixture) table(t *testing.T, name string) domain.TableView {
	t.Helper()
	tables, err := f.svc.Tables(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if table.Name == name {
			return table
		}
	}
	t.Fatalf("找不到桌位 %s", name)
	return domain.TableView{}
}

func TestDineInFlowAndReport(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	order, err := f.svc.CreateOrder(ctx, f.dineIn("A1", f.line("滷肉飯", 2)))
	if err != nil {
		t.Fatal(err)
	}
	if order.Number != "001" || order.Total != 70 || order.TableName != "A1" {
		t.Fatalf("開單結果錯誤: %+v", order)
	}
	if got := f.table(t, "A1"); got.Status != domain.TableOccupied || got.Order.Total != 70 {
		t.Fatalf("座位圖錯誤: %+v", got)
	}

	// 加點
	order, err = f.svc.AddItems(ctx, order.ID, []service.ItemRequest{f.line("貢丸湯", 1)})
	if err != nil {
		t.Fatal(err)
	}
	if order.Total != 100 || len(order.Items) != 2 {
		t.Fatalf("加點後 total=%d items=%d", order.Total, len(order.Items))
	}

	order, err = f.svc.Checkout(ctx, 0, order.ID, domain.Payment{Method: domain.PayCash, Discount: 5, Received: 100})
	if err != nil {
		t.Fatal(err)
	}
	if order.Total != 95 || order.Change != 5 {
		t.Fatalf("結帳 total=%d change=%d", order.Total, order.Change)
	}
	if got := f.table(t, "A1"); got.Status != domain.TableFree || got.Order != nil {
		t.Fatalf("結帳後桌位應清空: %+v", got)
	}

	// 先付款的餐點仍要留在廚房清單
	kitchen, err := f.svc.Kitchen(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(kitchen) != 2 {
		t.Fatalf("廚房清單 %d 筆,預期 2", len(kitchen))
	}

	// 取消的訂單不可計入營收
	cancelled, err := f.svc.CreateOrder(ctx, f.dineIn("A2", f.line("牛肉麵", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CancelOrder(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}

	report, err := f.svc.SalesReport(ctx, "2026-11-26", "2026-11-27")
	if err != nil {
		t.Fatal(err)
	}
	want := domain.SalesSummary{Orders: 1, Guests: 2, Subtotal: 100, Discount: 5, Revenue: 95, AverageTicket: 95}
	if report.Summary != want {
		t.Errorf("總計 = %+v,預期 %+v", report.Summary, want)
	}
	if len(report.ByDay) != 2 || report.ByDay[0].Revenue != 0 || report.ByDay[1].Revenue != 95 {
		t.Errorf("每日資料應補零: %+v", report.ByDay)
	}
	if len(report.ByItem) != 2 || report.ByItem[0].Name != "滷肉飯" || report.ByItem[0].Qty != 2 {
		t.Errorf("餐點排行錯誤: %+v", report.ByItem)
	}
	if len(report.ByHour) != 1 || report.ByHour[0].Hour != 12 {
		t.Errorf("時段錯誤: %+v", report.ByHour)
	}
}

func TestPriceSnapshot(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	order, err := f.svc.CreateOrder(ctx, f.dineIn("A1", f.line("滷肉飯", 1)))
	if err != nil {
		t.Fatal(err)
	}
	item := f.items["滷肉飯"]
	item.Price = 99
	if _, err := f.svc.SaveMenuItem(ctx, item); err != nil {
		t.Fatal(err)
	}
	order, err = f.svc.Order(ctx, order.ID)
	if err != nil {
		t.Fatal(err)
	}
	if order.Total != 35 {
		t.Errorf("漲價不應影響已下的訂單,total=%d", order.Total)
	}
}

func TestRejectedOrdersLeaveNoData(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	soldOut := f.items["牛肉麵"]
	soldOut.Available = false
	if _, err := f.svc.SaveMenuItem(ctx, soldOut); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		req  service.OrderRequest
		want error
	}{
		{"沒有餐點", f.dineIn("A1"), domain.ErrInvalid},
		{"數量為零", f.dineIn("A1", f.line("滷肉飯", 0)), domain.ErrInvalid},
		{"品項不存在", f.dineIn("A1", service.ItemRequest{MenuItemID: 9999, Qty: 1}), domain.ErrNotFound},
		{"已售完", f.dineIn("A1", f.line("滷肉飯", 1), f.line("牛肉麵", 1)), domain.ErrConflict},
		{"內用沒選桌", service.OrderRequest{Type: domain.DineIn, Guests: 1}, domain.ErrInvalid},
		{"類型錯誤", service.OrderRequest{Type: "drive_thru"}, domain.ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.svc.CreateOrder(ctx, tt.req); !errors.Is(err, tt.want) {
				t.Errorf("err = %v,預期 %v", err, tt.want)
			}
		})
	}
	// 交易有正確 rollback:沒有任何訂單殘留
	orders, err := f.svc.Orders(ctx, domain.OrderOpen, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 0 {
		t.Errorf("殘留 %d 張訂單", len(orders))
	}
}

func TestTableRules(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	a1, a2 := f.tables["A1"].ID, f.tables["A2"].ID

	if err := f.svc.SetTableState(ctx, a2, domain.TableCleaning); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.CreateOrder(ctx, f.dineIn("A2", f.line("滷蛋", 1))); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("清潔中不可開單: %v", err)
	}
	order, err := f.svc.CreateOrder(ctx, f.dineIn("A1", f.line("滷蛋", 1)))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.SetTableState(ctx, a1, domain.TableReserved); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("用餐中不可改狀態: %v", err)
	}
	if err := f.svc.SetTableState(ctx, a1, domain.TableOccupied); !errors.Is(err, domain.ErrInvalid) {
		t.Errorf("不可手動設成用餐中: %v", err)
	}
	if _, err := f.svc.MoveTable(ctx, order.ID, a2); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("不可換到清潔中的桌: %v", err)
	}
	if err := f.svc.SetTableState(ctx, a2, domain.TableFree); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.MoveTable(ctx, order.ID, a2); err != nil {
		t.Fatal(err)
	}
	if f.table(t, "A1").Status != domain.TableFree || f.table(t, "A2").Status != domain.TableOccupied {
		t.Error("換桌後狀態錯誤")
	}
}

// 模擬兩台以上平板同時對同一桌送單:只能成功一次。
func TestConcurrentOrdersSameTable(t *testing.T) {
	f := newFixture(t)
	req := f.dineIn("A1", f.line("滷肉飯", 1))

	const n = 10
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			_, err := f.svc.CreateOrder(context.Background(), req)
			errs <- err
		})
	}
	wg.Wait()
	close(errs)

	succeeded := 0
	for err := range errs {
		switch {
		case err == nil:
			succeeded++
		case !errors.Is(err, domain.ErrConflict):
			t.Errorf("不預期的錯誤: %v", err)
		}
	}
	if succeeded != 1 {
		t.Errorf("成功 %d 次,預期 1 次", succeeded)
	}
}

// 同時開多張外帶單,單號不可重複。
func TestConcurrentOrderNumbers(t *testing.T) {
	f := newFixture(t)
	req := service.OrderRequest{Type: domain.Takeout, Items: []service.ItemRequest{f.line("豆漿", 1)}}

	const n = 20
	numbers := make(chan string, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			order, err := f.svc.CreateOrder(context.Background(), req)
			if err != nil {
				t.Error(err) // goroutine 裡不能用 t.Fatal
				return
			}
			numbers <- order.Number
		})
	}
	wg.Wait()
	close(numbers)

	seen := map[string]bool{}
	for number := range numbers {
		if seen[number] {
			t.Errorf("單號 %s 重複", number)
		}
		seen[number] = true
	}
	if len(seen) != n {
		t.Errorf("取得 %d 個單號,預期 %d", len(seen), n)
	}

	// 隔天重新從 001 開始
	f.clock = f.clock.AddDate(0, 0, 1)
	order, err := f.svc.CreateOrder(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if order.Number != "001" {
		t.Errorf("隔日單號 = %s", order.Number)
	}
}

func TestReportValidation(t *testing.T) {
	f := newFixture(t)
	for _, r := range [][2]string{{"2026/11/01", ""}, {"2026-11-02", "2026-11-01"}, {"2025-01-01", "2026-11-01"}} {
		if _, err := f.svc.SalesReport(context.Background(), r[0], r[1]); !errors.Is(err, domain.ErrInvalid) {
			t.Errorf("%v: err = %v", r, err)
		}
	}
	empty, err := f.svc.SalesReport(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if empty.Summary.Orders != 0 || empty.ByItem == nil || len(empty.ByDay) != 1 {
		t.Errorf("空報表錯誤: %+v", empty)
	}
}
