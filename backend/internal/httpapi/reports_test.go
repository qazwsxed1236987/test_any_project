package httpapi

import (
	"strings"
	"testing"

	"snackpos/internal/domain"
)

// 比對整份 CSV:原有區塊的內容與順序不能變,對帳用的區塊接在最後。
func TestReportCSV(t *testing.T) {
	report := domain.SalesReport{
		From: "2026-12-01",
		To:   "2026-12-02",
		Summary: domain.SalesSummary{
			Orders: 3, Guests: 4, Subtotal: 302, Discount: 10, PointsDiscount: 2, PointsUsed: 20, PointsEarned: 14,
			Revenue: 290, AverageTicket: 97,
		},
		ByDay:  []domain.DaySales{{Date: "2026-12-01", Orders: 3, Revenue: 290}},
		ByHour: []domain.HourSales{{Hour: 11, Orders: 2, Revenue: 200}, {Hour: 14, Orders: 1, Revenue: 90}},
		ByPayment: []domain.GroupSales{
			{Key: "cash", Orders: 1, Revenue: 150},
			{Key: "card", Orders: 1, Revenue: 90},
			{Key: "mobile", Orders: 1, Revenue: 50},
		},
		ByType: []domain.GroupSales{
			{Key: "dine_in", Orders: 2, Revenue: 200},
			{Key: "takeout", Orders: 1, Revenue: 90},
		},
		ByCategory: []domain.CategorySales{{Category: "=1+1", Qty: 5, Amount: 300}},
		ByItem:     []domain.ItemSales{{Name: "+滷肉飯", Category: "=1+1", Qty: 5, Amount: 300}},
	}
	want := strings.Join([]string{
		"\ufeff銷售報表,2026-12-01,2026-12-02",
		"",
		"訂單數,來客數,餐點金額,折扣,實收營業額,平均客單價",
		"3,4,302,10,290,97",
		"",
		"日期,訂單數,營業額",
		"2026-12-01,3,290",
		"",
		"餐點,分類,數量,金額(折扣前)",
		"'+滷肉飯,'=1+1,5,300",
		"",
		"付款方式,訂單數,營業額",
		"現金,1,150",
		"刷卡,1,90",
		"行動支付,1,50",
		"",
		"內用/外帶,訂單數,營業額",
		"內用,2,200",
		"外帶,1,90",
		"",
		"時段,訂單數,營業額",
		"11時,2,200",
		"12時,0,0",
		"13時,0,0",
		"14時,1,90",
		"",
		"分類,數量,金額(折扣前)",
		"'=1+1,5,300",
		"",
		"點數折抵(元),用掉點數,給出點數",
		"2,20,14",
		"",
	}, "\n")

	got, err := reportCSV(report)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("CSV 內容不符\n實際:\n%s\n預期:\n%s", got, want)
	}
}

// 沒有任何訂單時,四個分組區塊只有標題列,點數都是 0。
func TestReportCSVEmpty(t *testing.T) {
	got, err := reportCSV(domain.SalesReport{})
	if err != nil {
		t.Fatal(err)
	}
	want := "\n\n付款方式,訂單數,營業額\n\n內用/外帶,訂單數,營業額\n\n時段,訂單數,營業額\n\n分類,數量,金額(折扣前)\n\n點數折抵(元),用掉點數,給出點數\n0,0,0\n"
	if !strings.HasSuffix(string(got), want) {
		t.Errorf("空報表的 CSV 不符:\n%s", got)
	}
}
