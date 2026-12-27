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
	if err := cw.WriteAll(rows); err != nil { // WriteAll 會自動 Flush
		return nil, err
	}
	return buf.Bytes(), nil
}

// safeCell 防止「CSV 公式注入」:以 = + - @ 開頭的文字會被試算表當成公式執行。
func safeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
