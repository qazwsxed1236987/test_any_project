package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"snackpos/internal/domain"
)

func (a *api) salesReport(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	report, err := a.svc.SalesReport(r.Context(), query.Get("from"), query.Get("to"))
	return respond(a, w, http.StatusOK, report, err)
}

func (a *api) salesReportCSV(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()
	report, err := a.svc.SalesReport(r.Context(), query.Get("from"), query.Get("to"))
	if err != nil {
		return err
	}
	// 先寫進記憶體,全部成功才送出;否則寫到一半出錯時狀態碼已經送出去了。
	data, err := reportCSV(report)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`attachment; filename="sales_%s_%s.csv"`, report.From, report.To))
	_, err = w.Write(data)
	if err != nil {
		a.log.Warn("寫入 CSV 失敗", "error", err)
	}
	return nil
}

func reportCSV(report domain.SalesReport) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // UTF-8 BOM:讓 Excel 用 UTF-8 開啟中文

	cw := csv.NewWriter(&buf)
	num := strconv.Itoa

	rows := [][]string{
		{"銷售報表", report.From, report.To},
		{},
		{"訂單數", "來客數", "餐點金額", "折扣", "實收營業額", "平均客單價"},
		{
			num(report.Summary.Orders), num(report.Summary.Guests), num(report.Summary.Subtotal),
			num(report.Summary.Discount), num(report.Summary.Revenue), num(report.Summary.AverageTicket),
		},
		{},
		{"日期", "訂單數", "營業額"},
	}
	for _, d := range report.ByDay {
		rows = append(rows, []string{d.Date, num(d.Orders), num(d.Revenue)})
	}
	rows = append(rows, []string{}, []string{"餐點", "分類", "數量", "金額(折扣前)"})
	for _, i := range report.ByItem {
		rows = append(rows, []string{safeCell(i.Name), safeCell(i.Category), num(i.Qty), num(i.Amount)})
	}

	// 以下的區塊給對帳用,接在原有內容後面,數字和報表畫面相同。
	rows = append(rows, []string{}, []string{"付款方式", "訂單數", "營業額"})
	for _, g := range report.ByPayment {
		rows = append(rows, []string{paymentNames[g.Key], num(g.Orders), num(g.Revenue)})
	}
	rows = append(rows, []string{}, []string{"內用/外帶", "訂單數", "營業額"})
	for _, g := range report.ByType {
		rows = append(rows, []string{orderTypeNames[g.Key], num(g.Orders), num(g.Revenue)})
	}
	rows = append(rows, []string{}, []string{"時段", "訂單數", "營業額"})
	for _, h := range fillHours(report.ByHour) {
		rows = append(rows, []string{num(h.Hour) + "時", num(h.Orders), num(h.Revenue)})
	}
	rows = append(rows, []string{}, []string{"分類", "數量", "金額(折扣前)"})
	for _, c := range report.ByCategory {
		rows = append(rows, []string{safeCell(c.Category), num(c.Qty), num(c.Amount)})
	}
	// 餐點金額 - 折扣 - 點數折抵 = 實收營業額
	rows = append(rows, []string{}, []string{"點數折抵(元)", "用掉點數", "給出點數"},
		[]string{num(report.Summary.PointsDiscount), num(report.Summary.PointsUsed), num(report.Summary.PointsEarned)})
	if err := cw.WriteAll(rows); err != nil { // WriteAll 會自動 Flush
		return nil, err
	}
	return buf.Bytes(), nil
}

// 代碼對應的中文名稱,要和前端 frontend/src/format.js 一致。
var (
	paymentNames   = map[string]string{"cash": "現金", "card": "刷卡", "mobile": "行動支付"}
	orderTypeNames = map[string]string{"dine_in": "內用", "takeout": "外帶"}
)

// fillHours 把第一筆到最後一筆之間沒有訂單的小時補成 0,和報表畫面的時段圖一樣。
// hours 要先依小時由小到大排好(SQL 查詢已經排好)。
func fillHours(hours []domain.HourSales) []domain.HourSales {
	var filled []domain.HourSales
	for _, h := range hours {
		if n := len(filled); n > 0 {
			for hour := filled[n-1].Hour + 1; hour < h.Hour; hour++ {
				filled = append(filled, domain.HourSales{Hour: hour})
			}
		}
		filled = append(filled, h)
	}
	return filled
}

// safeCell 防止「CSV 公式注入」:以 = + - @ 開頭的文字會被試算表當成公式執行。
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
