// 第 19 課:HTTP 伺服器
//
//	.\learn.ps1 run 19                  自己發請求給自己,看結果
//	go run ./lessons/19_http -serve     真的啟動,瀏覽器開 http://localhost:8090/menu
//	(停止按 Ctrl+C)
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Item struct {
	Name  string `json:"name"`
	Price int    `json:"price"`
}

type server struct {
	mu    sync.Mutex // 每個請求在自己的 goroutine,共用資料要上鎖
	items []Item
}

// handler 的固定樣子:w 用來寫回應,r 是請求內容
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, s.items)
}

func (s *server) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id")) // 路徑參數 {id}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil || id < 0 || id >= len(s.items) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "找不到"})
		return // ★ 回應錯誤後記得 return
	}
	writeJSON(w, http.StatusOK, s.items[id])
}

func (s *server) create(w http.ResponseWriter, r *http.Request) {
	var item Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil || item.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "資料錯誤"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = append(s.items, item)
	writeJSON(w, http.StatusCreated, item)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8") // 先設標頭
	w.WriteHeader(status)                                             // 再送狀態碼
	_ = json.NewEncoder(w).Encode(v)                                  // 最後寫內容
}

// middleware:包住 handler,做共同的事(記錄、驗證…)
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Println(r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	serve := flag.Bool("serve", false, "啟動伺服器")
	flag.Parse()

	s := &server{items: []Item{{"滷肉飯", 35}}}
	mux := http.NewServeMux() // 路由器
	mux.HandleFunc("GET /menu", s.list)
	mux.HandleFunc("GET /menu/{id}", s.get)
	mux.HandleFunc("POST /menu", s.create)
	handler := logging(mux)

	if *serve {
		log.Println("http://localhost:8090/menu")
		log.Fatal(http.ListenAndServe("localhost:8090", handler))
	}

	// 示範模式:httptest 啟動一個臨時伺服器
	ts := httptest.NewServer(handler)
	defer ts.Close()
	show := func(res *http.Response, err error) {
		if err != nil {
			fmt.Println(err)
			return
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(res.Body)
		fmt.Println(res.StatusCode, strings.TrimSpace(string(body)))
	}
	show(http.Get(ts.URL + "/menu"))
	show(http.Post(ts.URL+"/menu", "application/json", strings.NewReader(`{"name":"紅茶","price":20}`)))
	show(http.Get(ts.URL + "/menu/1"))
	show(http.Get(ts.URL + "/menu/99"))
	show(http.Post(ts.URL+"/menu", "application/json", strings.NewReader(`壞資料`)))
}
