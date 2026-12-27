package httpapi

import (
	"fmt"
	"net/http"
	"time"
)

const heartbeatInterval = 25 * time.Second

// events 是 Server-Sent Events 端點:連線保持開啟,伺服器持續推送事件。
// 瀏覽器端用 EventSource,斷線會自動重連。
func (a *api) events(w http.ResponseWriter, r *http.Request) error {
	rc := http.NewResponseController(w)
	token := sessionToken(r)
	// 這是長連線,要取消 http.Server 的 WriteTimeout。
	if err := rc.SetWriteDeadline(time.Time{}); err != nil {
		a.log.Warn("無法取消寫入期限", "error", err)
	}

	events, cancel := a.hub.Subscribe()
	defer cancel() // handler 結束一定要取消訂閱,否則會洩漏

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")

	// send 寫出一段 SSE 訊息並立刻送出;回傳 false 代表連線已經壞掉。
	send := func(format string, args ...any) bool {
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			return false
		}
		return rc.Flush() == nil
	}
	// 開始串流後狀態碼已送出,之後的問題只能結束連線,所以一律回傳 nil。
	if !send(": connected\n\n") {
		return nil
	}

	heartbeat := time.NewTicker(heartbeatInterval)
	defer heartbeat.Stop()

	// select 同時等待多個 channel,哪個先有動靜就處理哪個。
	for {
		select {
		case <-r.Context().Done(): // 用戶端斷線
			return nil
		case topic, ok := <-events:
			if !ok { // Hub 已關閉(伺服器正在停止)
				return nil
			}
			if !send("data: %s\n\n", topic) {
				return nil
			}
		case <-heartbeat.C:
			// 長連線期間登入可能過期或帳號被停用,定期重新確認。
			if _, err := a.svc.Authenticate(r.Context(), token); err != nil {
				return nil
			}
			// 註解行,瀏覽器會忽略;用來避免閒置連線被切斷。
			if !send(": ping\n\n") {
				return nil
			}
		}
	}
}
