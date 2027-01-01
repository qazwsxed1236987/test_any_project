package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"snackpos/internal/domain"
	"snackpos/internal/realtime"
	"snackpos/internal/service"
	"snackpos/internal/store/sqlite"
)

func TestMembersOverHTTP(t *testing.T) {
	server := newTestServer(t)
	waiter := loginJar(t, server, "waiter")

	// 外場可以加入會員,再用完整的手機號碼查回來
	if got := as(t, server, waiter, "POST", "/api/members", `{"phone":"0900-000-001","name":"王小姐"}`); got != 201 {
		t.Fatalf("加入會員 = %d", got)
	}
	if got := as(t, server, waiter, "GET", "/api/members/lookup?phone=0900-000-001", ""); got != 200 {
		t.Errorf("查會員 = %d", got)
	}
	tests := []struct {
		name, method, path, body string
		want                     int
	}{
		{"只給部分號碼", "GET", "/api/members/lookup?phone=0900", "", 400},
		{"還不是會員", "GET", "/api/members/lookup?phone=0900000009", "", 404},
		{"號碼重複", "POST", "/api/members", `{"phone":"0900000001","name":"別人"}`, 409},
		{"加入時不能自己帶點數", "POST", "/api/members", `{"phone":"0900000002","name":"陳先生","points":999}`, 400},
		{"沒寫原因", "POST", "/api/members/1/points", `{"points":5}`, 400},
		{"扣成負數", "POST", "/api/members/1/points", `{"points":-1,"reason":"扣太多"}`, 409},
		{"點數不是整數", "POST", "/api/members/1/points", `{"points":1.5,"reason":"小數"}`, 400},
		{"方案不合理", "PUT", "/api/loyalty", `{"earning":true,"redeeming":true,"spendPerPoint":1,"redeemPoints":1,"redeemAmount":2}`, 400},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if status, body := call(t, server, tt.method, tt.path, tt.body); status != tt.want {
				t.Errorf("status = %d,預期 %d(%s)", status, tt.want, body)
			}
		})
	}

	// 錯誤訊息不帶出號碼:系統錯誤的訊息會寫進紀錄檔,一律不放個資最保險
	if _, body := call(t, server, "POST", "/api/members", `{"phone":"0900000001","name":"別人"}`); strings.TrimSpace(body) != `{"error":"手機號碼重複"}` {
		t.Errorf("號碼重複的訊息 = %s", body)
	}

	// 店長調整點數,紀錄看得出是誰調的
	status, body := call(t, server, "POST", "/api/members/1/points", `{"points":5,"reason":"補上次漏集"}`)
	var member domain.Member
	if err := json.Unmarshal([]byte(body), &member); status != 200 || err != nil || member.Points != 5 {
		t.Fatalf("調整點數 %d %s", status, body)
	}
	status, body = call(t, server, "GET", "/api/members/1/points", "")
	if status != 200 || !strings.Contains(body, `"username":"boss"`) || !strings.Contains(body, "補上次漏集") ||
		!strings.HasPrefix(body, `{"member":{"id":1,`) || !strings.HasSuffix(strings.TrimSpace(body), `}],"total":1}`) {
		t.Errorf("點數紀錄 %d %s", status, body)
	}
	// 欄位名稱是和前端的約定,改了畫面就會壞
	status, body = call(t, server, "GET", "/api/members?q=0900", "")
	if status != 200 || !strings.HasPrefix(body, `{"members":[{"id":1,"phone":"0900000001","name":"王小姐","points":5,`) || !strings.HasSuffix(strings.TrimSpace(body), `}],"total":1}`) {
		t.Errorf("會員名單 %d %s", status, body)
	}
	if status, body = call(t, server, "GET", "/api/members/summary", ""); status != 200 || strings.TrimSpace(body) != `{"members":1,"points":5,"worth":5}` {
		t.Errorf("總計 %d %s", status, body)
	}

	// 改方案前估算:只有 5 點,每 10 點才能折抵時就折不了
	for _, tt := range []struct {
		query string
		want  int
		worth string
	}{
		{"spendPerPoint=50&redeemPoints=10&redeemAmount=25", 200, `"worth":0}`},
		{"spendPerPoint=50&redeemPoints=5&redeemAmount=3", 200, `"worth":3}`}, // 三個數字都不同,才看得出有沒有對調
		{"spendPerPoint=50&redeemPoints=abc&redeemAmount=1", 400, ""},
		{"spendPerPoint=50&redeemPoints=0&redeemAmount=1", 400, ""},
		{"redeemPoints=10", 400, ""},
	} {
		status, body := call(t, server, "GET", "/api/members/summary?"+tt.query, "")
		if status != tt.want || !strings.Contains(body, tt.worth) {
			t.Errorf("估算 %s:%d %s,預期 %d %s", tt.query, status, body, tt.want, tt.worth)
		}
	}

	// 店長修改集點方案,外場查得到新的設定
	rule := `{"earning":true,"redeeming":false,"spendPerPoint":50,"redeemPoints":10,"redeemAmount":25}`
	if status, body = call(t, server, "PUT", "/api/loyalty", rule); status != 200 {
		t.Fatalf("修改方案 %d %s", status, body)
	}
	if status, body = call(t, server, "GET", "/api/loyalty", ""); status != 200 || strings.TrimSpace(body) != rule {
		t.Errorf("修改後的方案 %d %s", status, body)
	}

	if status, body = call(t, server, "DELETE", "/api/members/1", "{}"); status != http.StatusNoContent {
		t.Fatalf("刪除會員 %d %s", status, body)
	}
	if got := as(t, server, waiter, "GET", "/api/members/lookup?phone=0900000001", ""); got != 404 {
		t.Errorf("刪除後 = %d,預期 404", got)
	}
}

// 查會員的次數上限是每個帳號分開算:外場亂猜號碼被擋下時,店長仍能使用。
func TestLookupLimitPerAccount(t *testing.T) {
	server := newTestServer(t)
	waiter, boss := loginJar(t, server, "waiter"), loginJar(t, server, "boss")
	const lookup = "/api/members/lookup?phone=0900000009"
	for range 60 {
		if got := as(t, server, waiter, "GET", lookup, ""); got != 404 {
			t.Fatalf("還沒到上限 = %d,預期 404", got)
		}
	}
	tests := []struct {
		name               string
		jar                http.CookieJar
		method, path, body string
		want               int
	}{
		{"外場再查", waiter, "GET", lookup, "", 429},
		{"外場改用加入會員試探", waiter, "POST", "/api/members", `{"phone":"0900000009","name":"試探"}`, 429},
		{"店長不受影響", boss, "GET", lookup, "", 404},
		{"店長可以加入會員", boss, "POST", "/api/members", `{"phone":"0900000009","name":"王小姐"}`, 201},
	}
	for _, tt := range tests {
		if got := as(t, server, tt.jar, tt.method, tt.path, tt.body); got != tt.want {
			t.Errorf("%s = %d,預期 %d", tt.name, got, tt.want)
		}
	}
}

// 結帳集點走真正的 HTTP。廚房更新進度時會收到整張訂單,裡面不能有會員的點數。
func TestCheckoutWithMemberOverHTTP(t *testing.T) {
	server := newTestServer(t)
	waiter, cook := loginJar(t, server, "waiter"), loginJar(t, server, "cook")
	call(t, server, "POST", "/api/members", `{"phone":"0900000001","name":"王小姐"}`)
	call(t, server, "POST", "/api/members/1/points", `{"points":10,"reason":"開店禮"}`)
	call(t, server, "POST", "/api/orders", `{"type":"takeout","items":[{"menuItemId":1,"qty":2}]}`)

	checkout := `{"method":"cash","received":100,"expectedTotal":60,"memberPhone":"0900000001","usePoints":10}`
	if got := as(t, server, cook, "POST", "/api/orders/1/checkout", checkout); got != 403 {
		t.Errorf("廚房結帳 = %d,預期 403", got)
	}
	if got := as(t, server, waiter, "POST", "/api/orders/1/checkout", checkout); got != 200 {
		t.Fatalf("外場結帳 = %d", got)
	}
	_, body := call(t, server, "GET", "/api/orders/1", "")
	for _, want := range []string{`"total":60`, `"pointsUsed":10`, `"pointsDiscount":10`, `"pointsEarned":3`, `"pointsBalance":3`} {
		if !strings.Contains(body, want) {
			t.Errorf("訂單沒有 %s: %s", want, body)
		}
	}
	if _, history := call(t, server, "GET", "/api/members/1/points", ""); !strings.Contains(history, `"username":"waiter"`) {
		t.Errorf("點數紀錄應該記下結帳的帳號: %s", history)
	}
	if _, report := call(t, server, "GET", "/api/reports/sales", ""); !strings.Contains(report, `"pointsDiscount":10`) || !strings.Contains(report, `"revenue":60`) {
		t.Errorf("報表錯誤: %s", report)
	}

	server.Client().Jar = cook
	status, body := call(t, server, "PUT", "/api/orders/1/items/1/status", `{"status":"cooking"}`)
	if status != 200 {
		t.Fatalf("廚房更新進度 %d %s", status, body)
	}
	for _, want := range []string{`"subtotal":70,"discount":10,"total":60`, `"pointsUsed":0,"pointsDiscount":0,"pointsEarned":0,"pointsBalance":null`} {
		if !strings.Contains(body, want) {
			t.Errorf("廚房不該看得出會員用了點數,回應沒有 %s: %s", want, body)
		}
	}
	// 只是不給廚房看,訂單本身沒有被改掉
	server.Client().Jar = waiter
	if _, body := call(t, server, "GET", "/api/orders/1", ""); !strings.Contains(body, `"discount":0,"total":60`) || !strings.Contains(body, `"pointsDiscount":10`) {
		t.Errorf("廚房更新進度後,訂單的點數變了: %s", body)
	}
}

// 手機號碼與稱呼是個資,不可以寫進紀錄檔。
func TestMemberDataNotLogged(t *testing.T) {
	store, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if _, err := store.SeedIfEmpty(t.Context()); err != nil { // 要有菜單才能點餐結帳
		t.Fatal(err)
	}
	hub := realtime.NewHub()
	svc := service.New(store, testHasher())
	createTestUsers(t, svc)

	var log bytes.Buffer
	deps := testDeps(t, svc, hub, store, nil)
	deps.Log = slog.New(slog.NewTextHandler(&log, nil))
	server := httptest.NewServer(NewHandler(deps))
	boss := loginJar(t, server, "boss")
	for _, request := range [][3]string{
		{"POST", "/api/members", `{"phone":"0900000001","name":"王小姐"}`},
		{"POST", "/api/members", `{"phone":"0900000001","name":"王小姐"}`}, // 號碼重複的錯誤
		{"GET", "/api/members/lookup?phone=0900000001", ""},
		{"GET", "/api/members?q=0900000001", ""},
		{"PUT", "/api/members/1", `{"phone":"0900000001","name":"王小姐"}`},
		{"GET", "/api/members/1/points", ""},
		{"POST", "/api/orders", `{"type":"takeout","items":[{"menuItemId":1,"qty":2}]}`},
		{"POST", "/api/orders/1/checkout", `{"method":"card","memberPhone":"0900000002"}`}, // 還不是會員
		{"POST", "/api/orders/1/checkout", `{"method":"card","memberPhone":"0900000001"}`}, // 結帳並給點
	} {
		as(t, server, boss, request[0], request[1], request[2])
	}
	if member, err := svc.FindMember(t.Context(), 0, "0900000001"); err != nil || member.Points != 3 {
		t.Fatalf("結帳應該要成功並給點,這個測試才有意義: %+v,%v", member, err)
	}
	server.Close() // 等所有請求結束,紀錄才寫完整

	if !strings.Contains(log.String(), "/api/members/lookup") {
		t.Fatalf("沒有記到請求,這個測試就沒有意義: %s", log.String())
	}
	for _, secret := range []string{"0900000001", "0900000002", "王小姐"} {
		if strings.Contains(log.String(), secret) {
			t.Errorf("紀錄檔出現會員個資 %q: %s", secret, log.String())
		}
	}
}
