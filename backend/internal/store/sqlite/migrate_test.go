package sqlite

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"snackpos/internal/domain"
)

// oldDatabase 建立只做到 002 的舊版資料庫,裡面有一張已結帳訂單。
func oldDatabase(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "old.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	for i, name := range []string{"001_init.sql", "002_auth.sql"} {
		script, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err := applyMigration(t.Context(), conn, i+1, string(script)); err != nil {
			t.Fatal(err)
		}
	}
	_, err = conn.ExecContext(t.Context(), `
		INSERT INTO categories (id, name) VALUES (1, '飯麵');
		INSERT INTO menu_items (id, category_id, name, price) VALUES (1, 1, '滷肉飯', 35);
		INSERT INTO orders (id, order_date, seq, type, status, subtotal, discount, total,
			payment_method, received, change_due, created_at, closed_at, paid_date, paid_hour)
		VALUES (1, '2026-12-01', 1, 'takeout', 'paid', 70, 5, 65, 'cash', 100, 35, 1000, 2000, '2026-12-01', 12);
		INSERT INTO order_items (order_id, menu_item_id, name, category, unit_price, qty, status, created_at)
		VALUES (1, 1, '滷肉飯', '飯麵', 35, 2, 'served', 1000);`)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// 更新程式後第一次啟動會升級舊資料庫:原本的訂單與報表數字不能變。
func TestUpgradeKeepsOrders(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, oldDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	order, err := store.GetOrder(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != domain.OrderPaid || order.Subtotal != 70 || order.Discount != 5 || order.Total != 65 ||
		order.Received != 100 || order.Change != 35 || len(order.Items) != 1 ||
		order.MemberID != nil || order.PointsUsed != 0 || order.PointsDiscount != 0 || order.PointsEarned != 0 || order.PointsBalance != nil {
		t.Errorf("升級後訂單變了: %+v", order)
	}
	report, err := store.SalesReport(ctx, "2026-12-01", "2026-12-01")
	if err != nil {
		t.Fatal(err)
	}
	if want := (domain.SalesSummary{Orders: 1, Subtotal: 70, Discount: 5, Revenue: 65}); report.Summary != want {
		t.Errorf("升級後報表 = %+v,預期 %+v", report.Summary, want)
	}
	if rule, err := store.GetLoyaltyRule(ctx); err != nil || rule.Validate() != nil {
		t.Errorf("升級後要有可用的集點方案: %+v,%v", rule, err)
	}
	// 舊訂單沒有會員,也沒有用過點數
	var n int
	err = store.conn.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM orders WHERE member_id IS NULL AND points_balance IS NULL
			AND points_used = 0 AND points_discount = 0 AND points_earned = 0`).Scan(&n)
	if err != nil || n != 1 {
		t.Errorf("舊訂單的點數欄位應該是空的: %d,%v", n, err)
	}
	// 集點方案全店只有一份
	_, err = store.conn.ExecContext(ctx, `
		INSERT INTO loyalty_rules (id, earning, redeeming, spend_per_point, redeem_points, redeem_amount) VALUES (2, 1, 1, 1, 1, 1)`)
	if err == nil {
		t.Error("不應該能新增第二份集點方案")
	}
}

// 刪除會員後,個資不能還留在資料庫檔案裡。SQLite 預設只把刪掉的空間標記成可以重複使用,內容還在。
func TestDeletedMemberLeavesNoTrace(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "test.db")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	var target domain.Member
	for n := range 9 {
		member := domain.Member{Phone: fmt.Sprintf("09000000%02d", n), Name: fmt.Sprintf("客人%d號", n)}
		if err := store.CreateMember(ctx, &member); err != nil {
			t.Fatal(err)
		}
		if n == 4 { // 前後都有別的會員,比較接近實際的情況
			target = member
		}
	}
	entry := domain.PointEntry{MemberID: target.ID, Kind: domain.PointAdjust, Points: 1, Reason: "調整的原因"}
	if err := store.AddPointEntry(ctx, entry); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteMember(ctx, target.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil { // 關閉時才會把 -wal 檔寫回主檔
		t.Fatal(err)
	}

	files, err := filepath.Glob(path + "*")
	if err != nil || len(files) == 0 {
		t.Fatalf("找不到資料庫檔案: %v", err)
	}
	var data []byte
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, content...)
	}
	if !bytes.Contains(data, []byte("客人5號")) {
		t.Fatal("連沒刪除的會員都找不到,這個測試就沒有意義")
	}
	for _, text := range []string{target.Phone, target.Name, entry.Reason} {
		if bytes.Contains(data, []byte(text)) {
			t.Errorf("刪除後檔案裡還有 %q", text)
		}
	}
}

// 刪除會員時,點數紀錄一起刪掉;訂單與金額要留著,只是不再連到會員。
func TestDeleteMemberKeepsOrders(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, oldDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	member := domain.Member{Phone: "0900000001", Name: "王小姐"}
	if err := store.CreateMember(ctx, &member); err != nil {
		t.Fatal(err)
	}
	orderID := int64(1)
	if err := store.AddPointEntry(ctx, domain.PointEntry{MemberID: member.ID, OrderID: &orderID, Kind: domain.PointEarn, Points: 3}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.conn.ExecContext(ctx, `UPDATE orders SET member_id = ?, points_earned = 3 WHERE id = 1`, member.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteMember(ctx, member.ID); err != nil {
		t.Fatal(err)
	}

	count := func(query string) (n int) {
		t.Helper()
		if err := store.conn.QueryRowContext(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(`SELECT COUNT(*) FROM point_entries`); n != 0 {
		t.Errorf("還留著 %d 筆點數紀錄", n)
	}
	if n := count(`SELECT COUNT(*) FROM orders WHERE id = 1 AND total = 65 AND points_earned = 3 AND member_id IS NULL`); n != 1 {
		t.Error("訂單應該保留金額與點數,但不再連到會員")
	}
}

// 資料庫的最後一道防線:同一張訂單不能給點兩次。
func TestOrderEarnsPointsOnce(t *testing.T) {
	ctx := context.Background()
	store, err := Open(ctx, oldDatabase(t))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	member := domain.Member{Phone: "0900000001", Name: "王小姐"}
	if err := store.CreateMember(ctx, &member); err != nil {
		t.Fatal(err)
	}
	orderID := int64(1)
	add := func(orderID *int64, kind domain.PointKind, points int) error {
		return store.AddPointEntry(ctx, domain.PointEntry{MemberID: member.ID, OrderID: orderID, Kind: kind, Points: points})
	}
	if err := add(&orderID, domain.PointEarn, 3); err != nil {
		t.Fatal(err)
	}
	if err := add(&orderID, domain.PointEarn, 3); err == nil {
		t.Error("同一張訂單給點兩次,應該被資料庫擋下")
	}
	if err := add(&orderID, domain.PointRedeem, -1); err != nil {
		t.Errorf("同一張訂單可以同時折抵與給點: %v", err)
	}
	for range 2 {
		if err := add(nil, domain.PointAdjust, 1); err != nil {
			t.Errorf("手動調整沒有次數限制: %v", err)
		}
	}
}
