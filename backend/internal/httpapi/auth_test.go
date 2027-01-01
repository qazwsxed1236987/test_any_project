package httpapi

import (
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"snackpos/internal/auth"
	"snackpos/internal/backup"
	"snackpos/internal/domain"
	"snackpos/internal/realtime"
	"snackpos/internal/service"
	"snackpos/internal/store/sqlite"
)

// 只供測試使用的帳號密碼,每次測試都建立在全新的暫存資料庫。
const testPassword = "test-only-password-1"

// testHasher 降低雜湊次數讓測試跑得快;正式環境用預設的 60 萬次。
func testHasher() service.Option { return service.WithHasher(auth.Hasher{Iterations: 1000}) }

// createTestUsers 建立三種角色:boss(店長)、waiter(外場)、cook(廚房)。
func createTestUsers(t *testing.T, svc *service.Service) {
	t.Helper()
	for name, role := range map[string]domain.Role{
		"boss": domain.RoleAdmin, "waiter": domain.RoleStaff, "cook": domain.RoleKitchen,
	} {
		_, err := svc.CreateUser(t.Context(), service.UserInput{
			Username: name, DisplayName: name, Role: role, Active: true, Password: testPassword,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func testDeps(t *testing.T, svc *service.Service, hub *realtime.Hub, store *sqlite.Store, static fs.FS) Deps {
	dir := t.TempDir()
	return Deps{
		Service: svc,
		Hub:     hub,
		Static:  static,
		Log:     slog.New(slog.DiscardHandler),
		Backups: backup.NewManager(store, make([]byte, 32), backup.Config{
			Dir: filepath.Join(dir, "backups"), TempDir: dir, Prefix: "test", Interval: time.Hour,
		}),
	}
}

// loginJar 登入並回傳存有 cookie 的 jar。
func loginJar(t *testing.T, server *httptest.Server, username string) http.CookieJar {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: server.Client().Transport, Jar: jar}
	res, err := client.Post(server.URL+"/api/auth/login", "application/json",
		strings.NewReader(`{"username":"`+username+`","password":"`+testPassword+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("%s 登入失敗: %d", username, res.StatusCode)
	}
	return jar
}

// as 以指定身分送出請求;username 空字串代表未登入。回傳狀態碼。
func as(t *testing.T, server *httptest.Server, jar http.CookieJar, method, path, body string) int {
	t.Helper()
	req, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodGet {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Transport: server.Client().Transport, Jar: jar}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

func TestPermissionMatrix(t *testing.T) {
	server := newTestServer(t)
	jars := map[string]http.CookieJar{
		"anonymous": nil,
		"boss":      loginJar(t, server, "boss"),
		"waiter":    loginJar(t, server, "waiter"),
		"cook":      loginJar(t, server, "cook"),
	}
	// 每一列:請求,以及 未登入 / 店長 / 外場 / 廚房 預期的狀態碼。
	// 寫入類請求故意送空資料:通過權限檢查後會得到 400 或 404,代表「進得去」。
	// (訂單與會員 999 不存在所以是 404。)
	tests := []struct {
		method, path                  string
		anonymous, boss, waiter, cook int
	}{
		{"GET", "/api/kitchen", 401, 200, 200, 200},
		{"GET", "/api/menu", 401, 200, 200, 403},
		{"GET", "/api/tables", 401, 200, 200, 403},
		{"GET", "/api/orders", 401, 200, 200, 403},
		{"GET", "/api/orders/999", 401, 404, 404, 403},
		{"POST", "/api/orders", 401, 400, 400, 403},
		{"POST", "/api/orders/999/checkout", 401, 404, 404, 403},
		{"POST", "/api/orders/999/cancel", 401, 404, 404, 403},
		{"PUT", "/api/orders/999/table", 401, 404, 404, 403},
		{"POST", "/api/orders/999/items", 401, 404, 404, 403},
		{"PUT", "/api/tables/1/state", 401, 400, 400, 403},
		{"GET", "/api/loyalty", 401, 200, 200, 403},
		{"GET", "/api/members/lookup", 401, 400, 400, 403},
		{"POST", "/api/members", 401, 400, 400, 403},
		{"POST", "/api/menu/items", 401, 400, 403, 403},
		{"PUT", "/api/menu/items/1", 401, 400, 403, 403},
		{"POST", "/api/tables", 401, 400, 403, 403},
		{"PUT", "/api/tables/1", 401, 400, 403, 403},
		{"GET", "/api/reports/sales", 401, 200, 403, 403},
		{"GET", "/api/reports/sales.csv", 401, 200, 403, 403},
		{"GET", "/api/users", 401, 200, 403, 403},
		{"POST", "/api/users", 401, 400, 403, 403},
		{"PUT", "/api/users/1", 401, 400, 403, 403},
		{"GET", "/api/backups", 401, 200, 403, 403},
		{"POST", "/api/backups", 401, 201, 403, 403},
		{"PUT", "/api/loyalty", 401, 400, 403, 403},
		{"GET", "/api/members", 401, 200, 403, 403},
		{"GET", "/api/members/summary", 401, 200, 403, 403},
		{"PUT", "/api/members/999", 401, 404, 403, 403},
		{"DELETE", "/api/members/999", 401, 404, 403, 403},
		{"GET", "/api/members/999/points", 401, 404, 403, 403},
		{"POST", "/api/members/999/points", 401, 404, 403, 403},
	}
	for _, tt := range tests {
		want := map[string]int{"anonymous": tt.anonymous, "boss": tt.boss, "waiter": tt.waiter, "cook": tt.cook}
		for who, jar := range jars {
			body := ""
			if tt.method != "GET" {
				body = "{}"
			}
			if got := as(t, server, jar, tt.method, tt.path, body); got != want[who] {
				t.Errorf("%s %s 身分 %s: %d,預期 %d", tt.method, tt.path, who, got, want[who])
			}
		}
	}
}

func TestKitchenCanAdvanceButNotCancel(t *testing.T) {
	server := newTestServer(t)
	call(t, server, "POST", "/api/orders", `{"type":"takeout","items":[{"menuItemId":1,"qty":1}]}`)
	cook := loginJar(t, server, "cook")
	path := "/api/orders/1/items/1/status"
	if got := as(t, server, cook, "PUT", path, `{"status":"cancelled"}`); got != 403 {
		t.Errorf("廚房取消 = %d,預期 403", got)
	}
	if got := as(t, server, cook, "PUT", path, `{"status":"cooking"}`); got != 200 {
		t.Errorf("廚房開始製作 = %d,預期 200", got)
	}
}

func TestLoginCookieAndLogout(t *testing.T) {
	server := newTestServer(t)
	res, err := http.Post(server.URL+"/api/auth/login", "application/json",
		strings.NewReader(`{"username":" BOSS ","password":"`+testPassword+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	cookies := res.Cookies()
	if res.StatusCode != 200 || len(cookies) != 1 {
		t.Fatalf("登入 %d,cookie %d 個", res.StatusCode, len(cookies))
	}
	c := cookies[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Secure || c.MaxAge <= 0 {
		t.Errorf("cookie 屬性錯誤: %+v", c)
	}

	jar := loginJar(t, server, "waiter")
	if got := as(t, server, jar, "POST", "/api/auth/logout", "{}"); got != 204 {
		t.Fatalf("登出 = %d", got)
	}
	if got := as(t, server, jar, "GET", "/api/tables", ""); got != 401 {
		t.Errorf("登出後 = %d,預期 401", got)
	}
}

func TestSecureCookieOverTLS(t *testing.T) {
	handlerServer := newTestServer(t)
	tlsServer := httptest.NewTLSServer(handlerServer.Config.Handler)
	defer tlsServer.Close()
	res, err := tlsServer.Client().Post(tlsServer.URL+"/api/auth/login", "application/json",
		strings.NewReader(`{"username":"boss","password":"`+testPassword+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if cookies := res.Cookies(); len(cookies) != 1 || !cookies[0].Secure {
		t.Errorf("HTTPS 下 cookie 必須有 Secure: %+v", cookies)
	}
}

func TestLoginRateLimit(t *testing.T) {
	server := newTestServer(t)
	attempt := func(user, password string) int {
		return as(t, server, nil, "POST", "/api/auth/login",
			`{"username":"`+user+`","password":"`+password+`"}`)
	}
	for i := range 5 {
		if got := attempt("cook", "wrong-password"); got != 401 {
			t.Fatalf("第 %d 次 = %d,預期 401", i+1, got)
		}
	}
	if got := attempt("cook", testPassword); got != 429 {
		t.Errorf("超過次數後即使密碼正確也應 429,得到 %d", got)
	}
	if got := attempt("waiter", testPassword); got != 200 {
		t.Errorf("其他帳號不受影響,得到 %d", got)
	}
	if got := attempt("nobody", testPassword); got != 401 {
		t.Errorf("不存在的帳號 = %d", got)
	}
}

func TestAccountChangesEndSessions(t *testing.T) {
	server := newTestServer(t)
	waiter, other := loginJar(t, server, "waiter"), loginJar(t, server, "waiter")

	// 改自己的密碼:目前裝置保留,其他裝置登出
	if got := as(t, server, waiter, "PUT", "/api/auth/password", `{"current":"wrong","next":"another-password-2"}`); got != 400 {
		t.Errorf("舊密碼錯誤 = %d", got)
	}
	body := `{"current":"` + testPassword + `","next":"another-password-2"}`
	if got := as(t, server, waiter, "PUT", "/api/auth/password", body); got != 204 {
		t.Fatalf("改密碼 = %d", got)
	}
	if got := as(t, server, waiter, "GET", "/api/tables", ""); got != 200 {
		t.Errorf("目前裝置應保持登入: %d", got)
	}
	if got := as(t, server, other, "GET", "/api/tables", ""); got != 401 {
		t.Errorf("其他裝置應登出: %d", got)
	}

	// 店長停用帳號:立即失效
	status, list := call(t, server, "GET", "/api/users", "")
	if status != 200 || strings.Contains(list, "pbkdf2") {
		t.Fatalf("帳號清單不可包含密碼雜湊: %d %s", status, list)
	}
	var users []domain.User
	if err := json.Unmarshal([]byte(list), &users); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, u := range users {
		data, _ := json.Marshal(u.ID)
		ids[u.Username] = string(data)
	}
	if status, body := call(t, server, "PUT", "/api/users/"+ids["waiter"],
		`{"displayName":"w","role":"staff","active":false}`); status != 200 {
		t.Fatalf("停用 %d %s", status, body)
	}
	if got := as(t, server, waiter, "GET", "/api/tables", ""); got != 401 {
		t.Errorf("停用後 = %d,預期 401", got)
	}

	// 店長不能把自己鎖在門外
	for _, body := range []string{
		`{"displayName":"b","role":"staff","active":true}`,
		`{"displayName":"b","role":"admin","active":false}`,
	} {
		if status, _ := call(t, server, "PUT", "/api/users/"+ids["boss"], body); status != 409 {
			t.Errorf("%s = %d,預期 409", body, status)
		}
	}
	// 弱密碼與重複帳號
	if status, _ := call(t, server, "POST", "/api/users",
		`{"username":"new","displayName":"n","role":"staff","active":true,"password":"12345678"}`); status != 400 {
		t.Errorf("弱密碼 = %d", status)
	}
	if status, _ := call(t, server, "POST", "/api/users",
		`{"username":"Cook","displayName":"n","role":"staff","active":true,"password":"long-enough-password"}`); status != 409 {
		t.Errorf("重複帳號 = %d", status)
	}
}

func TestCrossSiteRequestRejected(t *testing.T) {
	server := newTestServer(t)
	for _, header := range [][2]string{{"Sec-Fetch-Site", "cross-site"}, {"Origin", "https://evil.example"}} {
		req, err := http.NewRequest("POST", server.URL+"/api/orders", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(header[0], header[1])
		res, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 403 {
			t.Errorf("%s: %d,預期 403", header[0], res.StatusCode)
		}
		if res.Header.Get("X-Frame-Options") != "DENY" || res.Header.Get("Content-Security-Policy") == "" {
			t.Error("缺少安全標頭")
		}
	}
}

func TestCACertificateOnlyWhenTLS(t *testing.T) {
	plain := newTestServer(t)
	// 沒有 CA 時 /ca.crt 只是一個不存在的靜態檔。
	if got := as(t, plain, nil, "GET", "/ca.crt", ""); got != 404 {
		t.Errorf("HTTP 模式 /ca.crt = %d", got)
	}
}

func TestFirstRunSetup(t *testing.T) {
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "setup.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	hub := realtime.NewHub()
	svc := service.New(store, testHasher())
	code, err := svc.PrepareSetup(t.Context())
	if err != nil || len(code) != 9 {
		t.Fatalf("設定代碼 %q %v", code, err)
	}
	deps := testDeps(t, svc, hub, store, nil)
	deps.CACert = []byte("-----BEGIN CERTIFICATE-----")
	server := httptest.NewServer(NewHandler(deps))
	t.Cleanup(server.Close)

	status, body := call(t, server, "GET", "/api/auth/status", "")
	if status != 200 || !strings.Contains(body, `"setupRequired":true`) || !strings.Contains(body, `"user":null`) {
		t.Fatalf("狀態 %d %s", status, body)
	}
	if got := as(t, server, nil, "GET", "/ca.crt", ""); got != 200 {
		t.Errorf("/ca.crt = %d", got)
	}
	form := func(code string) string {
		return `{"code":"` + code + `","username":"owner","displayName":"店長","password":"` + testPassword + `"}`
	}
	if got := as(t, server, nil, "POST", "/api/auth/setup", form("AAAA-AAAA")); got != 403 {
		t.Errorf("錯誤代碼 = %d", got)
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	// 代碼不分大小寫,連字號可省略
	if got := as(t, server, jar, "POST", "/api/auth/setup", form(strings.ToLower(strings.ReplaceAll(code, "-", "")))); got != 200 {
		t.Fatalf("設定 = %d", got)
	}
	if got := as(t, server, jar, "GET", "/api/users", ""); got != 200 {
		t.Errorf("設定後應直接是店長: %d", got)
	}
	if got := as(t, server, nil, "POST", "/api/auth/setup", form(code)); got != 403 {
		t.Errorf("代碼只能用一次: %d", got)
	}
	if again, _ := svc.PrepareSetup(t.Context()); again != "" {
		t.Error("已有帳號就不該再產生代碼")
	}
}
