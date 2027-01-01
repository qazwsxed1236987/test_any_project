package domain

import (
	"errors"
	"testing"
	"time"
)

// newOrder 建立測試用訂單:滷肉飯 35x2 + 紅茶 20x1 = 90,另有一項已取消。
func newOrder() Order {
	o := Order{
		Status: OrderOpen,
		Items: []OrderItem{
			{ID: 1, Name: "滷肉飯", UnitPrice: 35, Qty: 2, Status: ItemPending},
			{ID: 2, Name: "紅茶", UnitPrice: 20, Qty: 1, Status: ItemReady},
			{ID: 3, Name: "牛肉麵", UnitPrice: 140, Qty: 1, Status: ItemCancelled},
		},
	}
	o.Recalculate()
	return o
}

func TestRecalculateSkipsCancelledItems(t *testing.T) {
	o := newOrder()
	if o.Subtotal != 90 || o.Total != 90 {
		t.Fatalf("subtotal=%d total=%d,預期皆為 90", o.Subtotal, o.Total)
	}
}

// 表格驅動測試(table-driven test)是 Go 最常見的測試寫法:
// 把每個情境寫成一筆資料,用同一段程式跑過。
func TestCheckout(t *testing.T) {
	expected := func(n int) *int { return &n }
	now := time.Date(2026, 11, 27, 12, 30, 0, 0, time.UTC)

	tests := []struct {
		name       string
		payment    Payment
		wantErr    error // nil 代表應該成功
		wantTotal  int
		wantChange int
	}{
		{name: "現金找零", payment: Payment{Method: PayCash, Received: 100}, wantTotal: 90, wantChange: 10},
		{name: "刷卡不需實收", payment: Payment{Method: PayCard}, wantTotal: 90},
		{name: "整單折扣", payment: Payment{Method: PayCash, Discount: 10, Received: 80}, wantTotal: 80},
		{name: "全額折扣", payment: Payment{Method: PayCash, Discount: 90}, wantTotal: 0},
		{name: "金額相符", payment: Payment{Method: PayMobile, ExpectedTotal: expected(90)}, wantTotal: 90},
		{name: "金額不符", payment: Payment{Method: PayMobile, ExpectedTotal: expected(70)}, wantErr: ErrConflict},
		{name: "現金不足", payment: Payment{Method: PayCash, Received: 89}, wantErr: ErrInvalid},
		{name: "實收異常", payment: Payment{Method: PayCash, Received: 2_000_000}, wantErr: ErrInvalid},
		{name: "折扣超過金額", payment: Payment{Method: PayCard, Discount: 91}, wantErr: ErrInvalid},
		{name: "負折扣", payment: Payment{Method: PayCard, Discount: -1}, wantErr: ErrInvalid},
		{name: "未知付款方式", payment: Payment{Method: "iou"}, wantErr: ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := newOrder()
			err := o.Checkout(tt.payment, nil, now)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v,預期 %v", err, tt.wantErr)
				}
				if o.Status != OrderOpen || o.Discount != 0 || o.Total != 90 {
					t.Fatalf("結帳失敗時訂單不該被修改: %+v", o)
				}
				return
			}
			if err != nil {
				t.Fatalf("不預期的錯誤: %v", err)
			}
			if o.Status != OrderPaid || o.Total != tt.wantTotal || o.Change != tt.wantChange {
				t.Errorf("status=%s total=%d change=%d", o.Status, o.Total, o.Change)
			}
			if o.PaidDate != "2026-11-27" || o.PaidHour != 12 || o.ClosedAt == nil {
				t.Errorf("結帳時間記錄錯誤: %s %d", o.PaidDate, o.PaidHour)
			}
		})
	}
}

func TestCheckoutRejectsEmptyAndClosedOrders(t *testing.T) {
	empty := Order{Status: OrderOpen}
	if err := empty.Checkout(Payment{Method: PayCard}, nil, time.Now()); !errors.Is(err, ErrConflict) {
		t.Errorf("空訂單: err = %v", err)
	}
	o := newOrder()
	if err := o.Checkout(Payment{Method: PayCard}, nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := o.Checkout(Payment{Method: PayCard}, nil, time.Now()); !errors.Is(err, ErrConflict) {
		t.Errorf("重複結帳: err = %v", err)
	}
	if err := o.Cancel(time.Now()); !errors.Is(err, ErrConflict) {
		t.Errorf("取消已結帳訂單: err = %v", err)
	}
}

func TestItemTransitions(t *testing.T) {
	all := []ItemStatus{ItemPending, ItemCooking, ItemReady, ItemServed, ItemCancelled}
	allowed := map[[2]ItemStatus]bool{
		{ItemPending, ItemCooking}:   true,
		{ItemPending, ItemReady}:     true,
		{ItemPending, ItemCancelled}: true,
		{ItemCooking, ItemReady}:     true,
		{ItemReady, ItemServed}:      true,
	}
	for _, from := range all {
		for _, to := range all {
			if got, want := from.CanTransitionTo(to), allowed[[2]ItemStatus{from, to}]; got != want {
				t.Errorf("%s → %s = %v,預期 %v", from, to, got, want)
			}
		}
	}
}

func TestSetItemStatus(t *testing.T) {
	o := newOrder()
	if _, err := o.SetItemStatus(1, ItemCancelled); err != nil {
		t.Fatal(err)
	}
	if o.Total != 20 {
		t.Errorf("取消後金額 = %d,預期 20", o.Total)
	}
	if _, err := o.SetItemStatus(99, ItemReady); !errors.Is(err, ErrNotFound) {
		t.Errorf("不存在的品項: err = %v", err)
	}

	paid := newOrder()
	paid.Status = OrderPaid
	if _, err := paid.SetItemStatus(1, ItemCancelled); !errors.Is(err, ErrConflict) {
		t.Errorf("已結帳訂單不能取消品項: err = %v", err)
	}
	if _, err := paid.SetItemStatus(1, ItemCooking); err != nil {
		t.Errorf("已結帳訂單仍可推進製作進度: %v", err)
	}
}
