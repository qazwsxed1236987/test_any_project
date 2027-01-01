package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"snackpos/internal/domain"
)

const (
	maxLinesPerRequest = 50
	maxQtyPerLine      = 99
	maxNoteRunes       = 100
)

// ItemRequest 是平板送來的一行點餐。
//
// 注意裡面沒有價格:價格一定由伺服器從菜單查,不能相信用戶端。
type ItemRequest struct {
	MenuItemID int64  `json:"menuItemId"`
	Qty        int    `json:"qty"`
	Note       string `json:"note"`
}

// OrderRequest 是開新訂單的資料。
type OrderRequest struct {
	Type    domain.OrderType `json:"type"`
	TableID *int64           `json:"tableId"`
	Guests  int              `json:"guests"`
	Note    string           `json:"note"`
	Items   []ItemRequest    `json:"items"`
}

func validateNote(note string) (string, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > maxNoteRunes {
		return "", domain.Invalid("備註最多 %d 個字", maxNoteRunes)
	}
	return note, nil
}

// buildItems 把點餐請求轉成訂單明細(查菜單、檢查售完、帶入價格快照)。
func buildItems(ctx context.Context, repo Repository, requests []ItemRequest, now time.Time) ([]domain.OrderItem, error) {
	if len(requests) == 0 {
		return nil, domain.Invalid("請至少點一項餐點")
	}
	if len(requests) > maxLinesPerRequest {
		return nil, domain.Invalid("一次最多送出 %d 項", maxLinesPerRequest)
	}
	categories, err := repo.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	categoryName := make(map[int64]string, len(categories))
	for _, c := range categories {
		categoryName[c.ID] = c.Name
	}

	items := make([]domain.OrderItem, 0, len(requests))
	for _, req := range requests {
		if req.Qty < 1 || req.Qty > maxQtyPerLine {
			return nil, domain.Invalid("數量需介於 1 到 %d", maxQtyPerLine)
		}
		note, err := validateNote(req.Note)
		if err != nil {
			return nil, err
		}
		menuItem, err := repo.GetMenuItem(ctx, req.MenuItemID)
		if err != nil {
			return nil, err
		}
		if !menuItem.Available {
			return nil, domain.Conflict("「%s」已售完", menuItem.Name)
		}
		items = append(items, domain.OrderItem{
			MenuItemID: menuItem.ID,
			Name:       menuItem.Name,
			Category:   categoryName[menuItem.CategoryID],
			UnitPrice:  menuItem.Price,
			Qty:        req.Qty,
			Note:       note,
			Status:     domain.ItemPending,
			CreatedAt:  now,
		})
	}
	return items, nil
}

// appendItems 寫入明細並更新訂單金額。
func appendItems(ctx context.Context, repo Repository, order *domain.Order, items []domain.OrderItem) error {
	for _, item := range items {
		item.OrderID = order.ID
		if err := repo.AddOrderItem(ctx, &item); err != nil {
			return err
		}
		order.Items = append(order.Items, item)
	}
	order.Recalculate()
	return repo.UpdateOrder(ctx, *order)
}

// CreateOrder 開一張新訂單。內用需指定空桌;外帶不需桌子。
func (s *Service) CreateOrder(ctx context.Context, req OrderRequest) (domain.Order, error) {
	note, err := validateNote(req.Note)
	if err != nil {
		return domain.Order{}, err
	}
	switch req.Type {
	case domain.DineIn:
		if req.TableID == nil {
			return domain.Order{}, domain.Invalid("內用訂單需選擇桌號")
		}
		if req.Guests < 1 || req.Guests > 50 {
			return domain.Order{}, domain.Invalid("用餐人數需介於 1 到 50")
		}
	case domain.Takeout:
		req.TableID = nil
		req.Guests = 0
	default:
		return domain.Order{}, domain.Invalid("訂單類型需為內用或外帶")
	}

	var created domain.Order
	err = s.store.InTx(ctx, func(repo Repository) error {
		now := s.localNow()
		order := domain.Order{
			Date:      now.Format(time.DateOnly),
			Type:      req.Type,
			TableID:   req.TableID,
			Guests:    req.Guests,
			Status:    domain.OrderOpen,
			Note:      note,
			CreatedAt: now,
		}
		if req.TableID != nil {
			table, err := repo.GetTable(ctx, *req.TableID)
			if err != nil {
				return err
			}
			if table.State == domain.TableCleaning {
				return domain.Conflict("%s 桌清潔中,請先設為空桌", table.Name)
			}
			if err := ensureNoOpenOrder(ctx, repo, table); err != nil {
				return err
			}
			// 訂位客人入座:清掉保留狀態。
			if table.State == domain.TableReserved {
				table.State = domain.TableFree
				if err := repo.UpdateTable(ctx, table); err != nil {
					return err
				}
			}
		}
		items, err := buildItems(ctx, repo, req.Items, now)
		if err != nil {
			return err
		}
		// 取號與寫入在同一個交易內,兩台平板同時送單也不會拿到相同號碼。
		if order.Seq, err = repo.NextOrderSeq(ctx, order.Date); err != nil {
			return err
		}
		if err := repo.CreateOrder(ctx, &order); err != nil {
			return err
		}
		if err := appendItems(ctx, repo, &order, items); err != nil {
			return err
		}
		created, err = repo.GetOrder(ctx, order.ID)
		return err
	})
	if err != nil {
		return domain.Order{}, err
	}
	s.publish(TopicOrders, TopicTables)
	return created, nil
}

// modifyOrder 是多數訂單操作共用的骨架:交易內讀出訂單 → 套用變更 → 重新讀出結果。
func (s *Service) modifyOrder(ctx context.Context, id int64, change func(repo Repository, order *domain.Order) error) (domain.Order, error) {
	var result domain.Order
	err := s.store.InTx(ctx, func(repo Repository) error {
		order, err := repo.GetOrder(ctx, id)
		if err != nil {
			return err
		}
		if err := change(repo, &order); err != nil {
			return err
		}
		result, err = repo.GetOrder(ctx, id)
		return err
	})
	if err != nil {
		return domain.Order{}, err
	}
	s.publish(TopicOrders, TopicTables)
	return result, nil
}

// AddItems 加點。
func (s *Service) AddItems(ctx context.Context, orderID int64, requests []ItemRequest) (domain.Order, error) {
	return s.modifyOrder(ctx, orderID, func(repo Repository, order *domain.Order) error {
		if err := order.RequireOpen(); err != nil {
			return err
		}
		items, err := buildItems(ctx, repo, requests, s.localNow())
		if err != nil {
			return err
		}
		return appendItems(ctx, repo, order, items)
	})
}

// SetItemStatus 更新某一道餐點的製作進度或取消它。
func (s *Service) SetItemStatus(ctx context.Context, orderID, itemID int64, status domain.ItemStatus) (domain.Order, error) {
	return s.modifyOrder(ctx, orderID, func(repo Repository, order *domain.Order) error {
		item, err := order.SetItemStatus(itemID, status)
		if err != nil {
			return err
		}
		if err := repo.UpdateOrderItemStatus(ctx, item.ID, item.Status); err != nil {
			return err
		}
		return repo.UpdateOrder(ctx, *order)
	})
}

// MoveTable 換桌。
func (s *Service) MoveTable(ctx context.Context, orderID, tableID int64) (domain.Order, error) {
	return s.modifyOrder(ctx, orderID, func(repo Repository, order *domain.Order) error {
		if err := order.RequireOpen(); err != nil {
			return err
		}
		if order.Type != domain.DineIn {
			return domain.Invalid("外帶訂單沒有桌號")
		}
		table, err := repo.GetTable(ctx, tableID)
		if err != nil {
			return err
		}
		if table.State != domain.TableFree {
			return domain.Conflict("%s 桌目前不是空桌", table.Name)
		}
		if err := ensureNoOpenOrder(ctx, repo, table); err != nil {
			return err
		}
		order.TableID = &table.ID
		return repo.UpdateOrder(ctx, *order)
	})
}

// Checkout 結帳。有會員時,折抵、給點與結帳在同一個交易內完成:要嘛全部成功,要嘛全部沒發生。
// actorID 是操作的帳號,會記在點數紀錄裡。
func (s *Service) Checkout(ctx context.Context, actorID, orderID int64, payment domain.Payment) (domain.Order, error) {
	hasMember := payment.MemberPhone != ""
	if hasMember {
		// 結帳也會透露這支號碼是不是會員,所以和查會員共用次數上限。
		if err := s.limitLookups(actorID); err != nil {
			return domain.Order{}, err
		}
	}
	order, err := s.modifyOrder(ctx, orderID, func(repo Repository, order *domain.Order) error {
		member, err := payingMember(ctx, repo, payment.MemberPhone)
		if err != nil {
			return err
		}
		now := s.localNow()
		if err := order.Checkout(payment, member, now); err != nil {
			return err
		}
		if err := repo.UpdateOrder(ctx, *order); err != nil {
			return err
		}
		return addOrderPoints(ctx, repo, actorID, *order, now)
	})
	if err == nil && hasMember {
		s.publish(TopicMembers)
	}
	return order, err
}

// CancelOrder 取消整張訂單。
func (s *Service) CancelOrder(ctx context.Context, orderID int64) (domain.Order, error) {
	return s.modifyOrder(ctx, orderID, func(repo Repository, order *domain.Order) error {
		if err := order.Cancel(s.localNow()); err != nil {
			return err
		}
		for _, item := range order.Items {
			if err := repo.UpdateOrderItemStatus(ctx, item.ID, item.Status); err != nil {
				return err
			}
		}
		return repo.UpdateOrder(ctx, *order)
	})
}

// Order 查單一訂單。
func (s *Service) Order(ctx context.Context, id int64) (domain.Order, error) {
	var order domain.Order
	err := s.store.InTx(ctx, func(repo Repository) (err error) {
		order, err = repo.GetOrder(ctx, id)
		return err
	})
	return order, err
}

// Orders 查訂單清單。未指定狀態時查未結帳;查歷史訂單時日期預設為今天。
func (s *Service) Orders(ctx context.Context, status domain.OrderStatus, date string) ([]domain.Order, error) {
	switch status {
	case "":
		status = domain.OrderOpen
	case domain.OrderOpen, domain.OrderPaid, domain.OrderCancelled:
	default:
		return nil, domain.Invalid("不支援的訂單狀態")
	}
	if date != "" {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return nil, domain.Invalid("日期格式需為 YYYY-MM-DD")
		}
	} else if status != domain.OrderOpen {
		date = s.localNow().Format(time.DateOnly)
	}
	var orders []domain.Order
	err := s.store.InTx(ctx, func(repo Repository) (err error) {
		orders, err = repo.ListOrders(ctx, status, date)
		return err
	})
	return orders, err
}

// Kitchen 回傳廚房待處理的餐點,最早點的排最前面。
func (s *Service) Kitchen(ctx context.Context) ([]domain.KitchenItem, error) {
	return s.store.ListKitchenItems(ctx)
}
