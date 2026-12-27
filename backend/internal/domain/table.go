package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// TableState 是桌位狀態。
type TableState string

const (
	TableFree     TableState = "free"     // 空桌
	TableReserved TableState = "reserved" // 已保留(訂位)
	TableCleaning TableState = "cleaning" // 清潔中
	TableOccupied TableState = "occupied" // 用餐中
)

// Manual 回報這個狀態能否由店員手動設定。
//
// 「用餐中」不能手動設定:它是由「這桌有沒有未結帳訂單」推算出來的。
// 同一件事只存一份,就不會發生兩邊資料不一致。
func (s TableState) Manual() bool {
	switch s {
	case TableFree, TableReserved, TableCleaning:
		return true
	}
	return false
}

// Table 是店內的一張桌子。
type Table struct {
	ID    int64      `json:"id"`
	Name  string     `json:"name"`
	Zone  string     `json:"zone"`
	Seats int        `json:"seats"`
	State TableState `json:"state"` // 店員手動設定的狀態
}

// Validate 檢查並整理桌位欄位。
func (t *Table) Validate() error {
	t.Name = strings.TrimSpace(t.Name)
	t.Zone = strings.TrimSpace(t.Zone)
	if n := utf8.RuneCountInString(t.Name); n < 1 || n > 10 {
		return Invalid("桌號需為 1 到 10 個字")
	}
	if utf8.RuneCountInString(t.Zone) > 20 {
		return Invalid("區域名稱最多 20 個字")
	}
	if t.Seats < 1 || t.Seats > 50 {
		return Invalid("座位數需介於 1 到 50")
	}
	return nil
}

// TableView 是座位圖畫面需要的資料:桌子本身 + 目前實際狀態 + 目前訂單摘要。
//
// 內嵌(embedding)Table 之後,Table 的欄位在 JSON 中會直接攤平在同一層。
type TableView struct {
	Table
	Status TableState    `json:"status"`
	Order  *OrderSummary `json:"order,omitempty"`
}

// OrderSummary 是訂單的精簡版。
type OrderSummary struct {
	ID           int64     `json:"id"`
	Number       string    `json:"number"`
	Guests       int       `json:"guests"`
	Total        int       `json:"total"`
	PendingItems int       `json:"pendingItems"` // 還沒出餐完畢的品項數
	CreatedAt    time.Time `json:"createdAt"`
}
