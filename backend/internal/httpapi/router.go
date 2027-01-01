// Package httpapi 負責 HTTP:解析請求、呼叫 service、輸出 JSON。
// 這一層不寫商業規則。
package httpapi

import (
	"context"
	"io/fs"
	"log/slog"
	"net/http"

	"snackpos/internal/backup"
	"snackpos/internal/domain"
	"snackpos/internal/realtime"
	"snackpos/internal/service"
)

// Backups 是 API 需要的備份功能(由 backup.Manager 實作)。
type Backups interface {
	Run(ctx context.Context) (backup.File, error)
	Status() (backup.Status, error)
}

// Deps 是組出 handler 需要的元件。參數多時用 struct,呼叫端比較好讀。
type Deps struct {
	Service *service.Service
	Hub     *realtime.Hub
	Static  fs.FS // 前端打包後的檔案
	Log     *slog.Logger
	Backups Backups
	CACert  []byte // HTTPS 模式下供平板下載的 CA 憑證;HTTP 模式為 nil
}

type api struct {
	svc     *service.Service
	hub     *realtime.Hub
	log     *slog.Logger
	backups Backups
}

// NewHandler 組出整個網站的路由。
func NewHandler(d Deps) http.Handler {
	a := &api{svc: d.Service, hub: d.Hub, log: d.Log, backups: d.Backups}
	mux := http.NewServeMux()

	// 公開:不需登入
	mux.HandleFunc("GET /api/auth/status", a.handle(a.status))
	mux.HandleFunc("POST /api/auth/setup", a.handle(a.setup))
	mux.HandleFunc("POST /api/auth/login", a.handle(a.login))

	// 任何已登入的帳號
	mux.HandleFunc("POST /api/auth/logout", a.allow(anyRole, a.logout))
	mux.HandleFunc("PUT /api/auth/password", a.allow(anyRole, a.changePassword))
	mux.HandleFunc("GET /api/kitchen", a.allow(anyRole, a.kitchen))
	mux.HandleFunc("PUT /api/orders/{id}/items/{itemID}/status", a.allow(anyRole, a.setItemStatus))
	mux.HandleFunc("GET /api/events", a.allow(anyRole, a.events))

	// 外場與店長
	// Go 1.22 起標準函式庫的路由支援「方法 + 路徑參數」,不一定需要第三方框架。
	mux.HandleFunc("GET /api/menu", a.allow(floorRole, a.getMenu))
	mux.HandleFunc("GET /api/tables", a.allow(floorRole, a.listTables))
	mux.HandleFunc("PUT /api/tables/{id}/state", a.allow(floorRole, a.setTableState))
	mux.HandleFunc("GET /api/orders", a.allow(floorRole, a.listOrders))
	mux.HandleFunc("POST /api/orders", a.allow(floorRole, a.createOrder))
	mux.HandleFunc("GET /api/orders/{id}", a.allow(floorRole, a.getOrder))
	mux.HandleFunc("POST /api/orders/{id}/items", a.allow(floorRole, a.addItems))
	mux.HandleFunc("PUT /api/orders/{id}/table", a.allow(floorRole, a.moveTable))
	mux.HandleFunc("POST /api/orders/{id}/checkout", a.allow(floorRole, a.checkout))
	mux.HandleFunc("POST /api/orders/{id}/cancel", a.allow(floorRole, a.cancelOrder))
	mux.HandleFunc("GET /api/loyalty", a.allow(floorRole, a.getLoyaltyRule))
	mux.HandleFunc("GET /api/members/lookup", a.allow(floorRole, a.lookupMember))
	mux.HandleFunc("POST /api/members", a.allow(floorRole, a.createMember))

	// 僅店長
	mux.HandleFunc("POST /api/menu/items", a.allow(adminRole, a.createMenuItem))
	mux.HandleFunc("PUT /api/menu/items/{id}", a.allow(adminRole, a.updateMenuItem))
	mux.HandleFunc("POST /api/tables", a.allow(adminRole, a.createTable))
	mux.HandleFunc("PUT /api/tables/{id}", a.allow(adminRole, a.updateTable))
	mux.HandleFunc("GET /api/reports/sales", a.allow(adminRole, a.salesReport))
	mux.HandleFunc("GET /api/reports/sales.csv", a.allow(adminRole, a.salesReportCSV))
	mux.HandleFunc("GET /api/users", a.allow(adminRole, a.listUsers))
	mux.HandleFunc("POST /api/users", a.allow(adminRole, a.createUser))
	mux.HandleFunc("PUT /api/users/{id}", a.allow(adminRole, a.updateUser))
	mux.HandleFunc("GET /api/backups", a.allow(adminRole, a.backupStatus))
	mux.HandleFunc("POST /api/backups", a.allow(adminRole, a.runBackup))
	mux.HandleFunc("PUT /api/loyalty", a.allow(adminRole, a.updateLoyaltyRule))
	mux.HandleFunc("GET /api/members", a.allow(adminRole, a.listMembers))
	mux.HandleFunc("GET /api/members/summary", a.allow(adminRole, a.memberSummary))
	mux.HandleFunc("PUT /api/members/{id}", a.allow(adminRole, a.updateMember))
	mux.HandleFunc("DELETE /api/members/{id}", a.allow(adminRole, a.deleteMember))
	mux.HandleFunc("GET /api/members/{id}/points", a.allow(adminRole, a.pointHistory))
	mux.HandleFunc("POST /api/members/{id}/points", a.allow(adminRole, a.adjustPoints))

	// 較精確的路徑優先,所以這裡只會接到上面沒有定義的 API。
	mux.HandleFunc("/api/", a.handle(func(http.ResponseWriter, *http.Request) error {
		return domain.NotFound("沒有這個 API")
	}))
	if d.CACert != nil {
		mux.HandleFunc("GET /ca.crt", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/x-x509-ca-cert")
			w.Header().Set("Content-Disposition", `attachment; filename="snackpos-ca.crt"`)
			_, _ = w.Write(d.CACert) // 失敗代表用戶端已斷線
		})
	}
	mux.Handle("/", spaHandler(d.Static))

	// 擋跨網站請求偽造(CSRF):瀏覽器會附上來源資訊,其他網站發來的寫入請求一律拒絕。
	crossOrigin := http.NewCrossOriginProtection()
	crossOrigin.SetDenyHandler(a.handle(func(http.ResponseWriter, *http.Request) error {
		return domain.Forbidden("拒絕跨網站請求")
	}))

	// middleware 由外到內:記錄 → 攔截 panic → 安全標頭 → 跨站檢查 → JSON 檢查 → 路由。
	return a.logRequests(a.recoverPanic(securityHeaders(crossOrigin.Handler(a.requireJSON(mux)))))
}
