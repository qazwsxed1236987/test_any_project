package service

import (
	"context"

	"snackpos/internal/domain"
)

// Tables 回傳座位圖:每張桌子的實際狀態與目前訂單。
func (s *Service) Tables(ctx context.Context) ([]domain.TableView, error) {
	var views []domain.TableView
	// 兩次查詢放在同一個交易,看到的是同一個時間點的資料。
	err := s.store.InTx(ctx, func(repo Repository) error {
		tables, err := repo.ListTables(ctx)
		if err != nil {
			return err
		}
		open, err := repo.ListOrders(ctx, domain.OrderOpen, "")
		if err != nil {
			return err
		}
		// 先用 map 以桌號建索引,避免雙層迴圈。
		byTable := make(map[int64]domain.OrderSummary, len(open))
		for _, o := range open {
			if o.TableID != nil {
				byTable[*o.TableID] = o.Summary()
			}
		}
		views = make([]domain.TableView, 0, len(tables))
		for _, t := range tables {
			view := domain.TableView{Table: t, Status: t.State}
			if summary, ok := byTable[t.ID]; ok {
				view.Status = domain.TableOccupied
				view.Order = &summary
			}
			views = append(views, view)
		}
		return nil
	})
	return views, err
}

// SaveTable 新增(ID 為 0)或修改桌位基本資料;不會改變手動狀態。
func (s *Service) SaveTable(ctx context.Context, table domain.Table) (domain.Table, error) {
	if err := table.Validate(); err != nil {
		return domain.Table{}, err
	}
	err := s.store.InTx(ctx, func(repo Repository) error {
		if table.ID == 0 {
			table.State = domain.TableFree
			return repo.CreateTable(ctx, &table)
		}
		current, err := repo.GetTable(ctx, table.ID)
		if err != nil {
			return err
		}
		table.State = current.State
		return repo.UpdateTable(ctx, table)
	})
	if err != nil {
		return domain.Table{}, err
	}
	s.publish(TopicTables)
	return table, nil
}

// SetTableState 讓店員把空桌標成保留或清潔中。
func (s *Service) SetTableState(ctx context.Context, id int64, state domain.TableState) error {
	if !state.Manual() {
		return domain.Invalid("不支援的桌位狀態")
	}
	err := s.store.InTx(ctx, func(repo Repository) error {
		table, err := repo.GetTable(ctx, id)
		if err != nil {
			return err
		}
		if err := ensureNoOpenOrder(ctx, repo, table); err != nil {
			return err
		}
		table.State = state
		return repo.UpdateTable(ctx, table)
	})
	if err != nil {
		return err
	}
	s.publish(TopicTables)
	return nil
}

// ensureNoOpenOrder 確認桌子目前沒有未結帳訂單。
func ensureNoOpenOrder(ctx context.Context, repo Repository, table domain.Table) error {
	open, err := repo.ListOrders(ctx, domain.OrderOpen, "")
	if err != nil {
		return err
	}
	for _, o := range open {
		if o.TableID != nil && *o.TableID == table.ID {
			return domain.Conflict("%s 桌目前用餐中(單號 %s)", table.Name, o.Number)
		}
	}
	return nil
}
