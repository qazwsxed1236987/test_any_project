// 練習 19:HTTP API   (完成後  .\learn.ps1 check 19)
package ex19

import "net/http"

// NewHandler 回傳提供下列 API 的 handler:
//
//	GET /hello?name=小明   → 200 {"message":"歡迎,小明"}   (逗號是半形)
//	GET /hello             → 400(沒有 name)
//	GET /double/{n}        → 200 {"result":2n}
//	GET /double/abc        → 400
//
// 提示:http.NewServeMux、r.URL.Query().Get、r.PathValue、json.NewEncoder(w)
func NewHandler() http.Handler {
	// TODO
	return http.NotFoundHandler()
}
