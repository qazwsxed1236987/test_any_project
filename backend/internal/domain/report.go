package domain

// SalesReport 是某段期間(含首尾兩天)的銷售報表,只計算「已結帳」訂單。
type SalesReport struct {
	From       string          `json:"from"`
	To         string          `json:"to"`
	Summary    SalesSummary    `json:"summary"`
	ByDay      []DaySales      `json:"byDay"`
	ByHour     []HourSales     `json:"byHour"`
	ByPayment  []GroupSales    `json:"byPayment"`
	ByType     []GroupSales    `json:"byType"`
	ByCategory []CategorySales `json:"byCategory"`
	ByItem     []ItemSales     `json:"byItem"`
}

// SalesSummary 是總計。Revenue = Subtotal - Discount - PointsDiscount。
type SalesSummary struct {
	Orders         int `json:"orders"`
	Guests         int `json:"guests"`
	Subtotal       int `json:"subtotal"`
	Discount       int `json:"discount"`
	PointsDiscount int `json:"pointsDiscount"` // 點數折抵的金額
	PointsUsed     int `json:"pointsUsed"`     // 折抵用掉的點數
	PointsEarned   int `json:"pointsEarned"`   // 給出去的點數
	Revenue        int `json:"revenue"`
	AverageTicket  int `json:"averageTicket"` // 平均客單價(四捨五入到元)
}

// DaySales 是單日營收。
type DaySales struct {
	Date    string `json:"date"`
	Orders  int    `json:"orders"`
	Revenue int    `json:"revenue"`
}

// HourSales 是各時段營收,用來看尖峰時間。
type HourSales struct {
	Hour    int `json:"hour"`
	Orders  int `json:"orders"`
	Revenue int `json:"revenue"`
}

// GroupSales 是依付款方式或內用/外帶分組的營收。
type GroupSales struct {
	Key     string `json:"key"`
	Orders  int    `json:"orders"`
	Revenue int    `json:"revenue"`
}

// CategorySales 是分類銷售額(折扣是整單折扣,所以這裡是折扣前金額)。
type CategorySales struct {
	Category string `json:"category"`
	Qty      int    `json:"qty"`
	Amount   int    `json:"amount"`
}

// ItemSales 是單一餐點的銷售數量與金額(折扣前)。
type ItemSales struct {
	Name     string `json:"name"`
	Category string `json:"category"`
	Qty      int    `json:"qty"`
	Amount   int    `json:"amount"`
}
