package service_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"snackpos/internal/domain"
	"snackpos/internal/service"
)

// actor 建立一個店長帳號,回傳 ID,給需要記下「誰操作」的功能使用。
func (f *fixture) actor(t *testing.T) int64 {
	t.Helper()
	user, err := f.svc.CreateUser(t.Context(), service.UserInput{
		Username: "boss", DisplayName: "阿明", Role: domain.RoleAdmin, Active: true, Password: "test-only-password-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return user.ID
}

// join 加入一位會員。號碼都是測試用的假號碼。
func (f *fixture) join(t *testing.T, phone, name string) domain.Member {
	t.Helper()
	member, err := f.svc.JoinMember(t.Context(), 0, service.MemberInput{Phone: phone, Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return member
}

func TestMemberLifecycle(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	boss := f.actor(t)

	member := f.join(t, "0900-000-001", " 王小姐 ")
	if member.ID == 0 || member.Phone != "0900000001" || member.Name != "王小姐" || member.Points != 0 {
		t.Fatalf("加入結果錯誤: %+v", member)
	}
	if _, err := f.svc.JoinMember(ctx, 0, service.MemberInput{Phone: "0900000001", Name: "別人"}); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("同一支號碼不能加入兩次: %v", err)
	}
	if _, err := f.svc.FindMember(ctx, boss, "0900000002"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("還不是會員: %v", err)
	}

	// 調整點數:一加一減,餘額由紀錄加總
	if _, err := f.svc.AdjustPoints(ctx, boss, member.ID, domain.PointAdjustment{Points: 30, Reason: "補上次漏集"}); err != nil {
		t.Fatal(err)
	}
	adjusted, err := f.svc.AdjustPoints(ctx, boss, member.ID, domain.PointAdjustment{Points: -10, Reason: "多補了"})
	if err != nil || adjusted.Points != 20 {
		t.Fatalf("調整後 %+v,%v,預期 20 點", adjusted, err)
	}
	if _, err := f.svc.AdjustPoints(ctx, boss, member.ID, domain.PointAdjustment{Points: -21, Reason: "扣太多"}); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("不能扣成負數: %v", err)
	}
	history, err := f.svc.PointHistory(ctx, member.ID)
	if err != nil || len(history) != 2 {
		t.Fatalf("紀錄 %+v,%v,預期 2 筆(失敗的不算)", history, err)
	}
	if latest := history[0]; latest.Points != -10 || latest.Kind != domain.PointAdjust || latest.Reason != "多補了" ||
		latest.UserName != "阿明" || latest.OrderID != nil {
		t.Errorf("最新一筆紀錄錯誤: %+v", latest)
	}

	// 修改資料不影響點數
	updated, err := f.svc.UpdateMember(ctx, member.ID, service.MemberInput{Phone: "0900-000-003", Name: "王太太"})
	if err != nil || updated.Phone != "0900000003" || updated.Name != "王太太" || updated.Points != 20 {
		t.Fatalf("修改後 %+v,%v", updated, err)
	}
	other := f.join(t, "0900000004", "陳先生")
	if _, err := f.svc.UpdateMember(ctx, other.ID, service.MemberInput{Phone: "0900000003", Name: "陳先生"}); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("不能改成別人的號碼: %v", err)
	}
	if got, err := f.svc.MemberSummary(ctx); err != nil || got != (domain.MemberSummary{Members: 2, Points: 20}) {
		t.Errorf("總計 %+v,%v", got, err)
	}

	// 刪除後查不到,同一支號碼重新加入時從 0 點開始
	if err := f.svc.DeleteMember(ctx, member.ID); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.DeleteMember(ctx, member.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("重複刪除: %v", err)
	}
	if _, err := f.svc.PointHistory(ctx, member.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("刪除後不該還有紀錄: %v", err)
	}
	if again := f.join(t, "0900000003", "王小姐"); again.Points != 0 || again.ID == member.ID {
		t.Errorf("重新加入應該是新的會員: %+v", again)
	}
	if got, err := f.svc.MemberSummary(ctx); err != nil || got != (domain.MemberSummary{Members: 2}) {
		t.Errorf("刪除後總計 %+v,%v", got, err)
	}
}

// 兩台以上裝置同時扣點:只能扣到 0,不會變成負數。
func TestConcurrentAdjustments(t *testing.T) {
	f := newFixture(t)
	member := f.join(t, "0900000001", "王小姐")
	if _, err := f.svc.AdjustPoints(t.Context(), 0, member.ID, domain.PointAdjustment{Points: 50, Reason: "開店禮"}); err != nil {
		t.Fatal(err)
	}

	const n = 10
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			_, err := f.svc.AdjustPoints(context.Background(), 0, member.ID, domain.PointAdjustment{Points: -10, Reason: "同時扣點"})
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
	got, err := f.svc.FindMember(t.Context(), 0, member.Phone)
	if err != nil {
		t.Fatal(err)
	}
	if succeeded != 5 || got.Points != 0 {
		t.Errorf("成功 %d 次、剩 %d 點,預期 5 次、0 點", succeeded, got.Points)
	}
}

func TestSearchMembers(t *testing.T) {
	f := newFixture(t)
	f.join(t, "0900000001", "王小姐")
	f.join(t, "0900000002", "Amy")
	f.join(t, "0911000003", "100%果汁")

	tests := []struct {
		keyword string
		want    []string // 新加入的在前
	}{
		{"", []string{"100%果汁", "Amy", "王小姐"}},
		{"0900", []string{"Amy", "王小姐"}},
		{"0911-000", []string{"100%果汁"}},
		{" 王 ", []string{"王小姐"}},
		{"amy", []string{"Amy"}},
		{"%", []string{"100%果汁"}}, // 不是萬用字元
		{"_", []string{}},
		{"沒有這個人", []string{}},
	}
	for _, tt := range tests {
		list, err := f.svc.Members(t.Context(), tt.keyword)
		if err != nil {
			t.Fatal(err)
		}
		if list.Total != len(tt.want) {
			t.Errorf("搜尋 %q 共 %d 位,預期 %d", tt.keyword, list.Total, len(tt.want))
		}
		got := []string{}
		for _, m := range list.Members {
			got = append(got, m.Name)
		}
		if fmt.Sprint(got) != fmt.Sprint(tt.want) {
			t.Errorf("搜尋 %q = %v,預期 %v", tt.keyword, got, tt.want)
		}
	}
}

// 人數很多時只列出最新加入的一部分,但總人數要正確。
func TestMemberListLimit(t *testing.T) {
	f := newFixture(t)
	for n := range 55 {
		// 每次用不同的帳號加入,才不會碰到次數上限
		_, err := f.svc.JoinMember(t.Context(), int64(n), service.MemberInput{Phone: fmt.Sprintf("09000000%02d", n), Name: fmt.Sprint("會員", n)})
		if err != nil {
			t.Fatal(err)
		}
	}
	list, err := f.svc.Members(t.Context(), "")
	if err != nil || len(list.Members) != 50 || list.Total != 55 || list.Members[0].Name != "會員54" {
		t.Errorf("列出 %d 位、共 %d 位,%v,預期列出最新的 50 位、共 55 位", len(list.Members), list.Total, err)
	}
}

// 外場看不到名單,也不能靠大量查詢把名單湊出來。
func TestMemberLookupLimit(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	f.join(t, "0900000001", "王小姐")

	lookups := 0
	for ; lookups < 1000; lookups++ {
		if _, err := f.svc.FindMember(ctx, 7, "0900000001"); errors.Is(err, domain.ErrTooMany) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
	}
	if lookups != 60 {
		t.Errorf("同一個帳號一分鐘查了 %d 次才被擋下,預期 60", lookups)
	}
	// 加入會員時「號碼重複」的訊息也會透露誰是會員,所以算在同一個額度
	if _, err := f.svc.JoinMember(ctx, 7, service.MemberInput{Phone: "0900000001", Name: "試探"}); !errors.Is(err, domain.ErrTooMany) {
		t.Errorf("超過次數後也不能用加入會員試探: %v", err)
	}
	if _, err := f.svc.FindMember(ctx, 8, "0900000001"); err != nil {
		t.Errorf("其他帳號不受影響: %v", err)
	}
	f.clock = f.clock.Add(time.Minute)
	if _, err := f.svc.FindMember(ctx, 7, "0900000001"); err != nil {
		t.Errorf("一分鐘後應該恢復: %v", err)
	}
}

func TestLoyaltyRule(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()
	want := domain.LoyaltyRule{Earning: true, Redeeming: true, SpendPerPoint: 20, RedeemPoints: 1, RedeemAmount: 1}
	if got, err := f.svc.LoyaltyRule(ctx); err != nil || got != want {
		t.Fatalf("預設方案 %+v,%v", got, err)
	}

	want = domain.LoyaltyRule{Earning: false, Redeeming: true, SpendPerPoint: 50, RedeemPoints: 10, RedeemAmount: 25}
	if _, err := f.svc.SaveLoyaltyRule(ctx, want); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.SaveLoyaltyRule(ctx, domain.LoyaltyRule{SpendPerPoint: 0, RedeemPoints: 1, RedeemAmount: 1}); !errors.Is(err, domain.ErrInvalid) {
		t.Errorf("不合理的方案要拒絕: %v", err)
	}
	if got, err := f.svc.LoyaltyRule(ctx); err != nil || got != want {
		t.Errorf("儲存後 %+v,%v,預期 %+v", got, err, want)
	}
}
