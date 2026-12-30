package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"snackpos/internal/domain"
	"snackpos/internal/realtime"
	"snackpos/internal/service"
	"snackpos/internal/store/sqlite"
)

// newTestServer 啟動一個真的 HTTP 伺服器(隨機連接埠),資料庫用暫存檔。
func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if _, err := store.SeedIfEmpty(ctx); err != nil {
		t.Fatal(err)
	}
	hub := realtime.NewHub()
	svc := service.New(store, service.WithNotifier(hub), testHasher())
	createTestUsers(t, svc)
	// fstest.MapFS 是記憶體內的假檔案系統。
	static := fstest.MapFS{
		"index.html":    {Data: []byte("<html>app</html>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	server := httptest.NewServer(NewHandler(testDeps(t, svc, hub, store, static)))
	t.Cleanup(server.Close)
	t.Cleanup(hub.Close) // Cleanup 後進先出:先關 hub,SSE 連線才會結束
	// 讓預設的 client 以店長身分登入,下面的測試就不用各自處理登入。
	server.Client().Jar = loginJar(t, server, "boss")
	return server
}

// call 送出請求並回傳狀態碼與內容。
func call(t *testing.T, server *httptest.Server, method, path, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res.StatusCode, string(data)
}

func TestOrderOverHTTP(t *testing.T) {
	server := newTestServer(t)

	status, body := call(t, server, "POST", "/api/orders",
		`{"type":"dine_in","tableId":1,"guests":2,"items":[{"menuItemId":1,"qty":2,"note":"少油"}]}`)
	if status != http.StatusCreated {
		t.Fatalf("開單 %d %s", status, body)
	}
	var order domain.Order
	if err := json.Unmarshal([]byte(body), &order); err != nil {
		t.Fatal(err)
	}
	if order.Total != 70 || order.Items[0].Note != "少油" {
		t.Fatalf("訂單內容錯誤: %s", body)
	}

	status, body = call(t, server, "PUT", "/api/orders/1/items/1/status", `{"status":"cooking"}`)
	if status != http.StatusOK {
		t.Fatalf("更新狀態 %d %s", status, body)
	}
	status, body = call(t, server, "POST", "/api/orders/1/checkout",
		`{"method":"cash","received":100,"expectedTotal":70}`)
	if status != http.StatusOK || !strings.Contains(body, `"change":30`) {
		t.Fatalf("結帳 %d %s", status, body)
	}
	status, body = call(t, server, "GET", "/api/reports/sales", "")
	if status != http.StatusOK || !strings.Contains(body, `"revenue":70`) {
		t.Fatalf("報表 %d %s", status, body)
	}
	status, body = call(t, server, "GET", "/api/reports/sales.csv", "")
	if status != http.StatusOK || !strings.HasPrefix(body, "\xef\xbb\xbf") || !strings.Contains(body, "滷肉飯") {
		t.Fatalf("CSV %d %q", status, body)
	}
}

// 菜單告訴前端的備註上限,必須和下單時實際檢查的上限相同。
func TestMenuNoteLimitMatchesOrders(t *testing.T) {
	server := newTestServer(t)
	status, body := call(t, server, "GET", "/api/menu", "")
	var menu domain.Menu
	if err := json.Unmarshal([]byte(body), &menu); status != http.StatusOK || err != nil {
		t.Fatalf("菜單 %d %v", status, err)
	}
	limit := menu.MaxNoteLength
	if limit <= 0 {
		t.Fatalf("maxNoteLength = %d,預期大於 0", limit)
	}

	// 😀 要算 1 個字。前端用同樣的算法(note.js 的 countChars),由 frontend/tests/note.test.js 驗證。
	for _, char := range []string{"字", "😀"} {
		fits, tooLong := strings.Repeat(char, limit), strings.Repeat(char, limit+1)
		tests := []struct {
			name, orderNote, itemNote string
			want                      int
		}{
			{"剛好到上限", fits, fits, http.StatusCreated},
			{"訂單備註超過", tooLong, "", http.StatusBadRequest},
			{"餐點備註超過", "", tooLong, http.StatusBadRequest},
		}
		for _, tt := range tests {
			t.Run(char+tt.name, func(t *testing.T) {
				order := `{"type":"takeout","note":"` + tt.orderNote + `","items":[{"menuItemId":1,"qty":1,"note":"` + tt.itemNote + `"}]}`
				if status, body := call(t, server, "POST", "/api/orders", order); status != tt.want {
					t.Errorf("status = %d,預期 %d(%s)", status, tt.want, body)
				}
			})
		}
	}
}

func TestErrorStatusCodes(t *testing.T) {
	server := newTestServer(t)
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"壞掉的 JSON", "POST", "/api/orders", `{`, 400},
		{"未知欄位", "POST", "/api/orders", `{"type":"takeout","price":1}`, 400},
		{"兩個 JSON 值", "POST", "/api/orders", `{"type":"takeout"}{}`, 400},
		{"內容過大", "POST", "/api/orders", `{"note":"` + strings.Repeat("a", maxBodyBytes) + `"}`, 400},
		{"ID 不是數字", "GET", "/api/orders/abc", "", 400},
		{"訂單不存在", "GET", "/api/orders/999", "", 404},
		{"API 不存在", "GET", "/api/nope", "", 404},
		{"桌號重複", "POST", "/api/tables", `{"name":"A1","seats":2}`, 409},
		{"更新不存在的品項", "PUT", "/api/menu/items/999", `{"categoryId":1,"name":"x","price":1,"available":true}`, 404},
		{"新增品項", "POST", "/api/menu/items", `{"categoryId":1,"name":"控肉飯","price":60,"available":true}`, 201},
		{"設定桌位狀態", "PUT", "/api/tables/1/state", `{"state":"reserved"}`, 204},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status, body := call(t, server, tt.method, tt.path, tt.body); status != tt.want {
				t.Errorf("status = %d,預期 %d(%s)", status, tt.want, body)
			}
		})
	}
}

func TestRejectsNonJSONWrites(t *testing.T) {
	server := newTestServer(t)
	res, err := server.Client().Post(server.URL+"/api/orders/1/cancel", "text/plain", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnsupportedMediaType {
		t.Errorf("status = %d,預期 415", res.StatusCode)
	}
}

func TestStaticFiles(t *testing.T) {
	server := newTestServer(t)
	tests := []struct {
		path     string
		status   int
		contains string
	}{
		{"/", 200, "app"},
		{"/kitchen", 200, "app"}, // 前端路由交給 index.html
		{"/index.html", 200, "app"},
		{"/assets/app.js", 200, "console"},
		{"/assets/missing.js", 404, ""},
	}
	for _, tt := range tests {
		status, body := call(t, server, "GET", tt.path, "")
		if status != tt.status || !strings.Contains(body, tt.contains) {
			t.Errorf("%s: %d %q", tt.path, status, body)
		}
	}
}

// 有平板連著 SSE 時,伺服器仍要能快速正常關閉。
func TestShutdownClosesEventStreams(t *testing.T) {
	hub := realtime.NewHub()
	a := &api{hub: hub, log: slog.New(slog.DiscardHandler)}
	streaming := httptest.NewServer(a.handle(a.events))
	defer streaming.Close()
	streaming.Config.RegisterOnShutdown(hub.Close)

	res, err := streaming.Client().Get(streaming.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if _, err := bufio.NewReader(res.Body).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := streaming.Config.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown 沒有在時限內完成: %v", err)
	}
}

func TestEventsPushAfterOrder(t *testing.T) {
	server := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", server.URL+"/api/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := bufio.NewScanner(res.Body)
	if !lines.Scan() || lines.Text() != ": connected" {
		t.Fatalf("沒有收到連線訊息: %q %v", lines.Text(), lines.Err())
	}

	if status, body := call(t, server, "POST", "/api/orders",
		`{"type":"takeout","items":[{"menuItemId":1,"qty":1}]}`); status != 201 {
		t.Fatalf("開單 %d %s", status, body)
	}
	for lines.Scan() {
		if lines.Text() == "data: orders" {
			return
		}
	}
	t.Fatalf("沒有收到 orders 事件: %v", lines.Err())
}
