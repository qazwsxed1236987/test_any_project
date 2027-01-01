package domain

import (
	"fmt"
	"slices"
	"time"
)

// OrderType 區分內用與外帶。
type OrderType string

const (
	DineIn  OrderType = "dine_in"
	Takeout OrderType = "takeout"
)

// OrderStatus 是訂單狀態。open 之後只能走向 paid 或 cancelled,且不可回頭。
type OrderStatus string

const (
	OrderOpen      OrderStatus = "open"
	OrderPaid      OrderStatus = "paid"
	OrderCancelled OrderStatus = "cancelled"
)

// ItemStatus 是單一餐點在廚房的進度。
type ItemStatus string

const (
	ItemPending   ItemStatus = "pending"   // 待製作
	ItemCooking   ItemStatus = "cooking"   // 製作中
	ItemReady     ItemStatus = "ready"     // 可出餐
	ItemServed    ItemStatus = "served"    // 已出餐
	ItemCancelled ItemStatus = "cancelled" // 已取消
)

// itemTransitions 是餐點狀態機:key 是目前狀態,value 是允許前往的狀態。
// 把規則寫成資料表,比一長串 if/else 容易閱讀與修改。
var itemTransitions = map[ItemStatus][]ItemStatus{
	ItemPending: {ItemCooking, ItemReady, ItemCancelled},
	ItemCooking: {ItemReady},
	ItemReady:   {ItemServed},
}

// CanTransitionTo 回報能否從目前狀態變成 next。
func (s ItemStatus) CanTransitionTo(next ItemStatus) bool {
	// 查不到的 key 會得到 nil slice,slices.Contains(nil, x) 安全地回 false。
	return slices.Contains(itemTransitions[s], next)
}

// PaymentMethod 是付款方式。
type PaymentMethod string

const (
	PayCash   PaymentMethod = "cash"
	PayCard   PaymentMethod = "card"
	PayMobile PaymentMethod = "mobile"
)

// Valid 回報是否為支援的付款方式。
func (m PaymentMethod) Valid() bool {
	return m == PayCash || m == PayCard || m == PayMobile
}

// OrderItem 是訂單中的一行。
//
// Name、Category、UnitPrice 是「下單當下」的快照:
// 之後菜單改名或漲價,不會改到歷史訂單與報表。
type OrderItem struct {
	ID         int64      `json:"id"`
	OrderID    int64      `json:"orderId"`
	MenuItemID int64      `json:"menuItemId"`
	Name       string     `json:"name"`
	Category   string     `json:"category"`
	UnitPrice  int        `json:"unitPrice"`
	Qty        int        `json:"qty"`
	Note       string     `json:"note"`
	Status     ItemStatus `json:"status"`
	CreatedAt  time.Time  `json:"createdAt"`
}

// Order 是一張訂單。
type Order struct {
	ID            int64         `json:"id"`
	Date          string        `json:"date"` // 開單營業日 YYYY-MM-DD
	Seq           int           `json:"seq"`  // 當日流水號
	Number        string        `json:"number"`
	Type          OrderType     `json:"type"`
	TableID       *int64        `json:"tableId"` // 外帶沒有桌子,所以用指標表示「可以沒有值」
	TableName     string        `json:"tableName"`
	Guests        int           `json:"guests"`
	Status        OrderStatus   `json:"status"`
	Note          string        `json:"note"`
	Subtotal      int           `json:"subtotal"`
	Discount      int           `json:"discount"`
	Total         int           `json:"total"`
	PaymentMethod PaymentMethod `json:"paymentMethod"`
	Received      int           `json:"received"`
	Change        int           `json:"change"`
	CreatedAt     time.Time     `json:"createdAt"`
	ClosedAt      *time.Time    `json:"closedAt"`
	PaidDate      string        `json:"paidDate"` // 結帳營業日,報表以此歸帳
	PaidHour      int           `json:"paidHour"`
	Items         []OrderItem   `json:"items"`

	// 會員集點。和單價一樣是結帳當下的快照,之後改集點方案或刪除會員都不影響。
	MemberID       *int64 `json:"-"`              // 前端用不到會員編號,所以不輸出
	PointsUsed     int    `json:"pointsUsed"`     // 折抵用掉的點數
	PointsDiscount int    `json:"pointsDiscount"` // 點數折抵的金額
	PointsEarned   int    `json:"pointsEarned"`   // 這次得到的點數
	PointsBalance  *int   `json:"pointsBalance"`  // 結帳後剩餘的點數;null 代表沒有會員
}

// FormatNumber 把流水號變成顯示用的單號。
func FormatNumber(seq int) string { return fmt.Sprintf("%03d", seq) }

// Recalculate 依未取消的品項重算金額。
func (o *Order) Recalculate() {
	subtotal := 0
	for _, item := range o.Items {
		if item.Status != ItemCancelled {
			subtotal += item.UnitPrice * item.Qty
		}
	}
	o.Subtotal = subtotal
	o.Total = subtotal - o.Discount - o.PointsDiscount
}

// Summary 產生座位圖用的摘要。
func (o *Order) Summary() OrderSummary {
	pending := 0
	for _, item := range o.Items {
		switch item.Status {
		case ItemPending, ItemCooking, ItemReady:
			pending++
		}
	}
	return OrderSummary{
		ID:           o.ID,
		Number:       o.Number,
		Guests:       o.Guests,
		Total:        o.Total,
		PendingItems: pending,
		CreatedAt:    o.CreatedAt,
	}
}

// RequireOpen 確認訂單仍可修改。
func (o *Order) RequireOpen() error {
	switch o.Status {
	case OrderOpen:
		return nil
	case OrderPaid:
		return Conflict("訂單 %s 已結帳,無法修改", o.Number)
	default:
		return Conflict("訂單 %s 已取消,無法修改", o.Number)
	}
}

// SetItemStatus 依狀態機變更某一行餐點,回傳變更後的內容。
//
// 外帶常常先付款再製作,所以已結帳訂單仍可推進製作進度,但不能取消品項。
func (o *Order) SetItemStatus(itemID int64, next ItemStatus) (OrderItem, error) {
	if o.Status == OrderCancelled {
		return OrderItem{}, o.RequireOpen()
	}
	idx := slices.IndexFunc(o.Items, func(i OrderItem) bool { return i.ID == itemID })
	if idx < 0 {
		return OrderItem{}, NotFound("訂單中沒有這個品項")
	}
	// 取 slice 元素的指標,才能改到原本那一筆(range 的變數只是複本)。
	item := &o.Items[idx]
	if next == ItemCancelled {
		if err := o.RequireOpen(); err != nil {
			return OrderItem{}, err
		}
	}
	if !item.Status.CanTransitionTo(next) {
		return OrderItem{}, Conflict("「%s」目前狀態無法變更為指定狀態,請重新整理畫面", item.Name)
	}
	item.Status = next
	o.Recalculate()
	return *item, nil
}

// Payment 是結帳時收銀端送來的資料。
type Payment struct {
	Method   PaymentMethod `json:"method"`
	Discount int           `json:"discount"`
	Received int           `json:"received"` // 現金實收;非現金可不填
	// ExpectedTotal 是收銀畫面上顯示的應收金額。
	// 如果結帳瞬間有人加點,金額對不上就拒絕,避免少收錢(樂觀鎖的簡化版)。
	ExpectedTotal *int `json:"expectedTotal"`

	MemberPhone string `json:"memberPhone"` // 要集點的會員;空字串代表不集點
	UsePoints   int    `json:"usePoints"`   // 要折抵的點數
}

// Checkout 把訂單結帳。所有檢查通過後才修改 o,失敗時 o 保持原狀。
//
// member 是要集點的會員,nil 代表沒有會員。
// now 由呼叫端傳入(而不是在裡面呼叫 time.Now),測試才能控制時間。
func (o *Order) Checkout(p Payment, member *PayingMember, now time.Time) error {
	if err := o.RequireOpen(); err != nil {
		return err
	}
	if !slices.ContainsFunc(o.Items, func(i OrderItem) bool { return i.Status != ItemCancelled }) {
		return Conflict("訂單沒有任何餐點,請改用「取消訂單」")
	}
	if !p.Method.Valid() {
		return Invalid("不支援的付款方式")
	}

	next := *o // 先在複本上計算
	next.Discount = 0
	next.Recalculate()
	if p.Discount < 0 || p.Discount > next.Subtotal {
		return Invalid("折扣金額需介於 0 到 %d 元", next.Subtotal)
	}
	next.Discount = p.Discount
	next.Recalculate()
	if err := next.applyPoints(member, p.UsePoints); err != nil {
		return err
	}

	if p.ExpectedTotal != nil && *p.ExpectedTotal != next.Total {
		return Conflict("訂單金額已變動為 %d 元,請確認後再結帳", next.Total)
	}
	received := next.Total
	if p.Method == PayCash {
		if p.Received < next.Total {
			return Invalid("實收金額不足,應收 %d 元", next.Total)
		}
		if p.Received > next.Total+1_000_000 {
			return Invalid("實收金額異常,請重新輸入")
		}
		received = p.Received
	}

	next.Status = OrderPaid
	next.PaymentMethod = p.Method
	next.Received = received
	next.Change = received - next.Total
	next.ClosedAt = &now
	next.PaidDate = now.Format(time.DateOnly)
	next.PaidHour = now.Hour()
	*o = next
	return nil
}

// applyPoints 套用點數:先扣掉折抵的金額,再用實付的金額計算這次得到幾點。
// 要在整單折扣算完之後呼叫。
func (o *Order) applyPoints(m *PayingMember, use int) error {
	if m == nil {
		if use != 0 {
			return Invalid("請先選擇會員,才能折抵點數")
		}
		return nil
	}
	discount, err := m.Rule.DiscountFor(use, m.Member.Points, o.Total)
	if err != nil {
		return err
	}
	o.MemberID = &m.Member.ID
	o.PointsUsed = use
	o.PointsDiscount = discount
	o.Recalculate()
	o.PointsEarned = m.Rule.PointsFor(o.Total)
	balance := m.Member.Points - o.PointsUsed + o.PointsEarned
	o.PointsBalance = &balance
	return nil
}

// Cancel 取消整張訂單,尚未取消的品項一併作廢。
func (o *Order) Cancel(now time.Time) error {
	if err := o.RequireOpen(); err != nil {
		return err
	}
	for i := range o.Items {
		o.Items[i].Status = ItemCancelled
	}
	o.Status = OrderCancelled
	o.ClosedAt = &now
	o.Recalculate()
	return nil
}

// KitchenItem 是廚房畫面上的一張工作卡。
type KitchenItem struct {
	OrderItem
	OrderNumber string    `json:"orderNumber"`
	OrderType   OrderType `json:"orderType"`
	TableName   string    `json:"tableName"`
}
