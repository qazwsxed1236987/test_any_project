// Command demodata 產生過去幾天的示範訂單,讓報表畫面有資料可看。
//
// 它透過和正式系統相同的 service 下單、結帳,只是把時鐘換成假的。
package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"time"
	_ "time/tzdata"

	"snackpos/internal/domain"
	"snackpos/internal/service"
	"snackpos/internal/store/sqlite"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "錯誤:", err)
		os.Exit(1)
	}
}

func run() error {
	dbPath := flag.String("db", "data/demo.db", "要寫入的資料庫(請勿指向正式資料)")
	days := flag.Int("days", 14, "產生最近幾天的資料(含今天)")
	flag.Parse()

	if *days < 1 || *days > 366 {
		return fmt.Errorf("days 需介於 1 到 366")
	}
	ctx := context.Background()
	loc, err := time.LoadLocation("Asia/Taipei")
	if err != nil {
		return err
	}
	store, err := sqlite.Open(ctx, *dbPath)
	if err != nil {
		return err
	}
	defer store.Close()
	if _, err := store.SeedIfEmpty(ctx); err != nil {
		return err
	}

	// clock 是閉包捕捉的變數,改它就等於改 service 看到的時間。
	var clock time.Time
	svc := service.New(store, service.WithLocation(loc), service.WithClock(func() time.Time { return clock }))

	// 避免把假訂單混進已經有資料的資料庫。
	clock = time.Now().In(loc)
	existing, err := svc.SalesReport(ctx, clock.AddDate(0, 0, -365).Format(time.DateOnly), clock.Format(time.DateOnly))
	if err != nil {
		return err
	}
	open, err := svc.Orders(ctx, domain.OrderOpen, "")
	if err != nil {
		return err
	}
	if existing.Summary.Orders > 0 || len(open) > 0 {
		return fmt.Errorf("%s 已經有訂單,為避免污染資料而停止", *dbPath)
	}

	menu, err := svc.Menu(ctx)
	if err != nil {
		return err
	}
	tables, err := svc.Tables(ctx)
	if err != nil {
		return err
	}
	if len(menu.Items) == 0 || len(tables) == 0 {
		return fmt.Errorf("資料庫沒有菜單或桌位")
	}

	now := time.Now().In(loc)
	hours := []int{11, 11, 12, 12, 12, 13, 17, 18, 18, 18, 19, 19, 20} // 重複的時段代表尖峰
	methods := []domain.PaymentMethod{domain.PayCash, domain.PayCash, domain.PayCash, domain.PayMobile, domain.PayCard}
	created := 0

	for d := *days - 1; d >= 0; d-- {
		day := now.AddDate(0, 0, -d)
		for range 15 + rand.IntN(25) {
			clock = time.Date(day.Year(), day.Month(), day.Day(),
				hours[rand.IntN(len(hours))], rand.IntN(60), 0, 0, loc)
			if clock.After(now) {
				continue // 今天還沒到的時段不產生
			}
			req := service.OrderRequest{Type: domain.Takeout}
			if rand.IntN(3) > 0 {
				table := tables[rand.IntN(len(tables))]
				req = service.OrderRequest{Type: domain.DineIn, TableID: &table.ID, Guests: 1 + rand.IntN(table.Seats)}
			}
			for range 1 + rand.IntN(4) {
				item := menu.Items[rand.IntN(len(menu.Items))]
				if item.Available {
					req.Items = append(req.Items, service.ItemRequest{MenuItemID: item.ID, Qty: 1 + rand.IntN(2)})
				}
			}
			if len(req.Items) == 0 {
				continue
			}
			order, err := svc.CreateOrder(ctx, req)
			if err != nil {
				return fmt.Errorf("建立示範訂單: %w", err)
			}
			for _, item := range order.Items {
				for _, status := range []domain.ItemStatus{domain.ItemReady, domain.ItemServed} {
					if _, err := svc.SetItemStatus(ctx, order.ID, item.ID, status); err != nil {
						return fmt.Errorf("更新示範餐點: %w", err)
					}
				}
			}
			payment := domain.Payment{Method: methods[rand.IntN(len(methods))]}
			if order.Total > 200 && rand.IntN(8) == 0 {
				payment.Discount = 10
			}
			payment.Received = (order.Total + 99) / 100 * 100 // 現金以百元鈔付款
			if _, err := svc.Checkout(ctx, 0, order.ID, payment); err != nil {
				return fmt.Errorf("示範訂單結帳: %w", err)
			}
			created++
		}
	}
	fmt.Printf("已在 %s 產生 %d 筆已結帳訂單\n", *dbPath, created)
	return nil
}
