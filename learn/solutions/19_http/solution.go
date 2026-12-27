// 練習 19 參考解答
package ex19

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// NewHandler 建立 API。
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "缺少 name", http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]string{"message": "歡迎," + name})
	})
	mux.HandleFunc("GET /double/{n}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("n"))
		if err != nil {
			http.Error(w, "n 必須是整數", http.StatusBadRequest)
			return
		}
		writeJSON(w, map[string]int{"result": n * 2})
	})
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
