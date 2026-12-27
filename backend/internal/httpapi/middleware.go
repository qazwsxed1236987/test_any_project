package httpapi

import (
	"mime"
	"net/http"
	"runtime/debug"
	"time"
)

// statusRecorder 包住 ResponseWriter,記下狀態碼供 log 使用。
type statusRecorder struct {
	http.ResponseWriter // 內嵌介面:沒覆寫的方法直接轉給原本的物件
	status              int
}

func (s *statusRecorder) WriteHeader(code int) {
	if s.status == 0 {
		s.status = code
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusRecorder) Write(b []byte) (int, error) {
	if s.status == 0 {
		s.status = http.StatusOK
	}
	return s.ResponseWriter.Write(b)
}

// Unwrap 讓 http.ResponseController 找得到原始的 ResponseWriter(SSE 需要 Flush)。
func (s *statusRecorder) Unwrap() http.ResponseWriter { return s.ResponseWriter }

// middleware 的形式就是「吃一個 Handler、回一個 Handler」。
func (a *api) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(rec, r)
		a.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start).Round(time.Microsecond))
	})
}

// recoverPanic 避免單一請求的 panic 讓使用者看到斷線。
func (a *api) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return
			}
			if v == http.ErrAbortHandler { // 標準函式庫用它來中止回應,照原樣往外丟
				panic(v)
			}
			a.log.Error("panic", "value", v, "stack", string(debug.Stack()))
			a.writeJSON(w, http.StatusInternalServerError, errorBody{Error: "系統發生錯誤,請稍後再試"})
		}()
		next.ServeHTTP(w, r)
	})
}

// securityHeaders 加上瀏覽器的防護設定。
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff") // 不要自行猜測檔案類型
		h.Set("X-Frame-Options", "DENY")           // 不允許被嵌進別人的網頁
		h.Set("Referrer-Policy", "no-referrer")
		// 只載入本站的程式與資源;即使被插入惡意標籤也載不到外部腳本。
		h.Set("Content-Security-Policy",
			"default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
		next.ServeHTTP(w, r)
	})
}

// requireJSON 要求所有會改資料的請求帶 Content-Type: application/json。
//
// 這能擋掉其他網站用 <form> 偷偷對店內伺服器送請求(CSRF):
// 跨網站要送 JSON 類型,瀏覽器會先做 preflight,而本伺服器不允許跨來源。
func (a *api) requireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
		default:
			mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || mediaType != "application/json" {
				a.writeJSON(w, http.StatusUnsupportedMediaType,
					errorBody{Error: "請使用 Content-Type: application/json"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
