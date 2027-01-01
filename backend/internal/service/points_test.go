package service_test

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"

	"snackpos/internal/domain"
	"snackpos/internal/service"
)

// takeout 開一張外帶單。滷肉飯一碗 35 元。
func (f *fixture) takeout(t *testing.T, bowls int) domain.Order {
	t.Helper()
	order, err := f.svc.CreateOrder(t.Context(), service.OrderRequest{
		Type: domain.Takeout, Items: []service.ItemRequest{f.line("滷肉飯", bowls)},
	})
	if err != nil {
		t.Fatal(err)
	}
	return order
}

func (f *fixture) points(t *testing.T, phone string) int {
	t.Helper()
	// 每次用不同的帳號查,才不會碰到次數上限
	f.lookups++
	member, err := f.svc.FindMember(t.Context(), 1000+f.lookups, phone)
	if err != nil {
		t.Fatal(err)
	}
	return member.Points
}

func card(phone string, usePoints int) domain.Payment {
	return domain.Payment{Method: domain.PayCard, MemberPhone: phone, UsePoints: usePoints}
}

// 從集點、折抵到報表走一遍。
func TestEarnAndRedeem(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	boss := f.actor(t)
	member := f.join(t, "0900000001", "王小姐")

	// 第一張 280 元:得 14 點
	first, err := f.svc.Checkout(ctx, boss, f.takeout(t, 8).ID, card("0900-000-001", 0))
	if err != nil {
		t.Fatal(err)
	}
	if first.Total != 280 || first.PointsEarned != 14 || first.PointsBalance == nil || *first.PointsBalance != 14 {
		t.Fatalf("第一張訂單: %+v", first)
	}

	// 第二張 70 元:折扣 5 元,用 14 點折 14 元,實付 51 元,得 2 點
	payment := card("0900000001", 14)
	payment.Discount = 5
	second, err := f.svc.Checkout(ctx, boss, f.takeout(t, 2).ID, payment)
	if err != nil {
		t.Fatal(err)
	}
	if second.Total != 51 || second.PointsDiscount != 14 || second.PointsEarned != 2 || *second.PointsBalance != 2 {
		t.Fatalf("第二張訂單: %+v", second)
	}
	if got := f.points(t, member.Phone); got != 2 {
		t.Errorf("餘額 %d 點,預期 2", got)
	}

	// 紀錄:新的在前,看得出單號與操作的人
	history, err := f.svc.PointHistory(ctx, member.ID)
	if err != nil || len(history.Entries) != 3 {
		t.Fatalf("紀錄 %+v,%v,預期 3 筆", history, err)
	}
	for i, want := range []struct {
		kind   domain.PointKind
		points int
		order  string
	}{{domain.PointEarn, 2, "2026-11-27 002"}, {domain.PointRedeem, -14, "2026-11-27 002"}, {domain.PointEarn, 14, "2026-11-27 001"}} {
		if got := history.Entries[i]; got.Kind != want.kind || got.Points != want.points || got.OrderName != want.order || got.Username != "boss" {
			t.Errorf("第 %d 筆 = %+v,預期 %+v", i, got, want)
		}
	}

	// 先付款的外帶還在製作:廚房更新進度會重算金額,點數折抵不能不見
	advanced, err := f.svc.SetItemStatus(ctx, second.ID, second.Items[0].ID, domain.ItemReady)
	if err != nil || advanced.Total != 51 || advanced.PointsDiscount != 14 {
		t.Errorf("更新製作進度後金額變了: %+v,%v", advanced, err)
	}

	// 報表:餐點 350 - 折扣 5 - 點數 14 = 實收 331。刪除會員後,歷史數字也不變
	want := domain.SalesSummary{
		Orders: 2, Subtotal: 350, Discount: 5, PointsDiscount: 14, PointsUsed: 14, PointsEarned: 16, Revenue: 331, AverageTicket: 166,
	}
	for _, step := range []string{"結帳後", "刪除會員後"} {
		report, err := f.svc.SalesReport(ctx, "", "")
		if err != nil || report.Summary != want {
			t.Errorf("%s的報表 = %+v,%v,預期 %+v", step, report.Summary, err, want)
		}
		if step == "結帳後" {
			if err := f.svc.DeleteMember(ctx, member.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// 集點卡形式:點數和折抵金額是不同的數字,存進資料庫、讀出來、算報表都不能對調。
func TestCardRuleKeepsPointsAndMoneyApart(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	member := f.join(t, "0900000001", "王小姐")
	if _, err := f.svc.AdjustPoints(ctx, 0, member.ID, domain.PointAdjustment{Points: 25, Reason: "開店禮"}); err != nil {
		t.Fatal(err)
	}
	rule := domain.LoyaltyRule{Earning: true, Redeeming: true, SpendPerPoint: 50, RedeemPoints: 10, RedeemAmount: 25}
	if _, err := f.svc.SaveLoyaltyRule(ctx, rule); err != nil {
		t.Fatal(err)
	}
	// 105 元,用 20 點折 50 元,實付 55 元,得 1 點,剩 6 點
	paid, err := f.svc.Checkout(ctx, 0, f.takeout(t, 3).ID, card(member.Phone, 20))
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.Order(ctx, paid.ID)
	if err != nil || got.Total != 55 || got.PointsUsed != 20 || got.PointsDiscount != 50 || got.PointsEarned != 1 || *got.PointsBalance != 6 {
		t.Errorf("讀回的訂單 %+v,%v", got, err)
	}
	report, err := f.svc.SalesReport(ctx, "", "")
	want := domain.SalesSummary{Orders: 1, Subtotal: 105, PointsDiscount: 50, PointsUsed: 20, PointsEarned: 1, Revenue: 55, AverageTicket: 55}
	if err != nil || report.Summary != want {
		t.Errorf("報表 %+v,%v,預期 %+v", report.Summary, err, want)
	}
	if left := f.points(t, member.Phone); left != 6 {
		t.Errorf("餘額 %d 點,預期 6", left)
	}
}

// 用到會員的結帳要通知會員相關的畫面;沒有會員的結帳不用。
func TestCheckoutNotifies(t *testing.T) {
	f := newFixture(t)
	member := f.join(t, "0900000001", "王小姐")
	for _, tt := range []struct {
		name, phone string
		want        []string
	}{
		{"有會員", member.Phone, []string{"orders", "tables", "members"}},
		{"沒有會員", "", []string{"orders", "tables"}},
	} {
		order := f.takeout(t, 1)
		f.topics.take()
		if _, err := f.svc.Checkout(t.Context(), 0, order.ID, card(tt.phone, 0)); err != nil {
			t.Fatal(err)
		}
		if got := f.topics.take(); !slices.Equal(got, tt.want) {
			t.Errorf("%s:通知 %v,預期 %v", tt.name, got, tt.want)
		}
	}
}

// 結帳失敗時,點數和訂單都要維持原狀。
func TestFailedCheckoutKeepsPoints(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	member := f.join(t, "0900000001", "王小姐")
	if _, err := f.svc.AdjustPoints(ctx, 0, member.ID, domain.PointAdjustment{Points: 10, Reason: "開店禮"}); err != nil {
		t.Fatal(err)
	}
	order := f.takeout(t, 2) // 70 元
	wrongTotal := card(member.Phone, 10)
	wrongTotal.ExpectedTotal = new(int)
	tests := []struct {
		name    string
		payment domain.Payment
		want    error
	}{
		{"點數不夠", card(member.Phone, 11), domain.ErrConflict},
		{"還不是會員", card("0900000009", 0), domain.ErrNotFound},
		{"號碼格式錯誤", card("0900", 0), domain.ErrInvalid},
		{"現金不足", domain.Payment{Method: domain.PayCash, Received: 59, MemberPhone: member.Phone, UsePoints: 10}, domain.ErrInvalid},
		{"畫面金額不符", wrongTotal, domain.ErrConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.svc.Checkout(ctx, 0, order.ID, tt.payment); !errors.Is(err, tt.want) {
				t.Errorf("err = %v,預期 %v", err, tt.want)
			}
		})
	}
	if got, err := f.svc.Order(ctx, order.ID); err != nil || got.Status != domain.OrderOpen || got.Total != 70 || got.PointsUsed != 0 {
		t.Errorf("訂單應該還沒結帳: %+v,%v", got, err)
	}
	if got := f.points(t, member.Phone); got != 10 {
		t.Errorf("餘額 %d 點,預期 10", got)
	}
}

// 手指連點或兩台平板同時結同一張單:只結帳一次、只給一次點。
func TestConcurrentCheckoutSameOrder(t *testing.T) {
	f := newFixture(t)
	member := f.join(t, "0900000001", "王小姐")
	order := f.takeout(t, 2) // 70 元,得 3 點
	if succeeded := f.checkoutTogether(t, []int64{order.ID, order.ID, order.ID, order.ID, order.ID}, card(member.Phone, 0)); succeeded != 1 {
		t.Errorf("結帳成功 %d 次,預期 1 次", succeeded)
	}
	if got := f.points(t, member.Phone); got != 3 {
		t.Errorf("餘額 %d 點,預期 3", got)
	}
}

// 同一位會員的點數,不能在兩張單上同時用掉。
func TestConcurrentRedeemSameMember(t *testing.T) {
	f := newFixture(t)
	member := f.join(t, "0900000001", "王小姐")
	if _, err := f.svc.AdjustPoints(t.Context(), 0, member.ID, domain.PointAdjustment{Points: 30, Reason: "開店禮"}); err != nil {
		t.Fatal(err)
	}
	// 每張 35 元折 30 點,實付 5 元,不會得到新的點數
	orders := []int64{}
	for range 5 {
		orders = append(orders, f.takeout(t, 1).ID)
	}
	if succeeded := f.checkoutTogether(t, orders, card(member.Phone, 30)); succeeded != 1 {
		t.Errorf("折抵成功 %d 次,預期 1 次", succeeded)
	}
	if got := f.points(t, member.Phone); got != 0 {
		t.Errorf("餘額 %d 點,預期 0", got)
	}
}

// checkoutTogether 同時結帳多張訂單,回傳成功幾次。失敗的都必須是 ErrConflict。
func (f *fixture) checkoutTogether(t *testing.T, orders []int64, payment domain.Payment) int {
	t.Helper()
	errs := make(chan error, len(orders))
	var wg sync.WaitGroup
	for _, id := range orders {
		wg.Go(func() {
			_, err := f.svc.Checkout(context.Background(), 0, id, payment)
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
	return succeeded
}

// 店長改了方案,從下一筆結帳生效,之前的點數與訂單不變。
func TestRuleChangeAffectsNextCheckout(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	member := f.join(t, "0900000001", "王小姐")
	pay := func(usePoints int) (domain.Order, error) {
		payment := card(member.Phone, usePoints)
		payment.Discount = 5 // 105 - 5 = 100 元
		return f.svc.Checkout(ctx, 0, f.takeout(t, 3).ID, payment)
	}

	before, err := pay(0)
	if err != nil || before.Total != 100 || before.PointsEarned != 5 {
		t.Fatalf("每滿 20 元:%+v,%v,預期 100 元得 5 點", before, err)
	}
	rule := domain.LoyaltyRule{Earning: true, Redeeming: true, SpendPerPoint: 50, RedeemPoints: 1, RedeemAmount: 1}
	if _, err := f.svc.SaveLoyaltyRule(ctx, rule); err != nil {
		t.Fatal(err)
	}
	if got := f.points(t, member.Phone); got != 5 {
		t.Errorf("改方案後餘額 %d 點,預期維持 5", got)
	}
	if after, err := pay(0); err != nil || after.PointsEarned != 2 || *after.PointsBalance != 7 {
		t.Errorf("每滿 50 元:%+v,%v,預期 100 元得 2 點、剩 7 點", after, err)
	}
	if old, err := f.svc.Order(ctx, before.ID); err != nil || old.PointsEarned != 5 {
		t.Errorf("舊訂單的點數變了: %+v,%v", old, err)
	}

	// 關閉後不能折抵也不給點,但點數保留;重新開啟後可以繼續用
	rule.Earning, rule.Redeeming = false, false
	if _, err := f.svc.SaveLoyaltyRule(ctx, rule); err != nil {
		t.Fatal(err)
	}
	if _, err := pay(7); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("關閉後不能折抵: %v", err)
	}
	if closed, err := pay(0); err != nil || closed.PointsEarned != 0 || *closed.PointsBalance != 7 {
		t.Errorf("關閉後結帳:%+v,%v,預期不給點、剩 7 點", closed, err)
	}
	rule.Earning, rule.Redeeming = true, true
	if _, err := f.svc.SaveLoyaltyRule(ctx, rule); err != nil {
		t.Fatal(err)
	}
	if reopened, err := pay(7); err != nil || reopened.Total != 93 || *reopened.PointsBalance != 1 {
		t.Errorf("重新開啟後:%+v,%v,預期實付 93 元、剩 1 點", reopened, err)
	}
}

// 結帳也會透露一支號碼是不是會員,所以和查會員共用次數上限。沒有會員的結帳不受影響。
func TestCheckoutSharesLookupLimit(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	order := f.takeout(t, 1)
	tries := 0
	for ; tries < 1000; tries++ {
		if _, err := f.svc.Checkout(ctx, 7, order.ID, card("0900000009", 0)); errors.Is(err, domain.ErrTooMany) {
			break
		} else if !errors.Is(err, domain.ErrNotFound) {
			t.Fatal(err)
		}
	}
	if tries != 60 {
		t.Errorf("試了 %d 次才被擋下,預期 60", tries)
	}
	if _, err := f.svc.Checkout(ctx, 7, order.ID, domain.Payment{Method: domain.PayCard}); err != nil {
		t.Errorf("沒有會員的結帳不該被擋: %v", err)
	}
}
