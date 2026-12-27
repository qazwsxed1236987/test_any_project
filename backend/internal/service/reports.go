package service

import (
	"context"
	"time"

	"snackpos/internal/domain"
)

const maxReportDays = 366

// SalesReport 產生 from 到 to(YYYY-MM-DD,含首尾)的銷售報表。
// 兩者留空代表今天;只給一個代表單日。
func (s *Service) SalesReport(ctx context.Context, from, to string) (domain.SalesReport, error) {
	if from == "" && to == "" {
		from = s.localNow().Format(time.DateOnly)
	}
	if from == "" {
		from = to
	}
	if to == "" {
		to = from
	}
	start, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return domain.SalesReport{}, domain.Invalid("起始日期格式需為 YYYY-MM-DD")
	}
	end, err := time.Parse(time.DateOnly, to)
	if err != nil {
		return domain.SalesReport{}, domain.Invalid("結束日期格式需為 YYYY-MM-DD")
	}
	if end.Before(start) {
		return domain.SalesReport{}, domain.Invalid("結束日期不能早於起始日期")
	}
	if end.After(start.AddDate(0, 0, maxReportDays-1)) {
		return domain.SalesReport{}, domain.Invalid("查詢區間最多 %d 天", maxReportDays)
	}

	var report domain.SalesReport
	// 報表由多個 SQL 組成,放在同一個交易裡,各區塊的數字才對得起來。
	err = s.store.InTx(ctx, func(repo Repository) (err error) {
		report, err = repo.SalesReport(ctx, from, to)
		return err
	})
	if err != nil {
		return domain.SalesReport{}, err
	}

	if n := report.Summary.Orders; n > 0 {
		// 整數四捨五入:先加上除數的一半再整除。
		report.Summary.AverageTicket = (report.Summary.Revenue + n/2) / n
	}
	report.ByDay = fillDays(report.ByDay, start, end)
	return report, nil
}

// fillDays 把沒有營業額的日期補 0,讓圖表的時間軸連續。
func fillDays(days []domain.DaySales, start, end time.Time) []domain.DaySales {
	found := make(map[string]domain.DaySales, len(days))
	for _, d := range days {
		found[d.Date] = d
	}
	filled := []domain.DaySales{}
	for day := start; !day.After(end); day = day.AddDate(0, 0, 1) {
		key := day.Format(time.DateOnly)
		entry, ok := found[key]
		if !ok {
			entry = domain.DaySales{Date: key}
		}
		filled = append(filled, entry)
	}
	return filled
}
