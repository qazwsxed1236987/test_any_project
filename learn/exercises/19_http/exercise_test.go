package ex19

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandler(t *testing.T) {
	handler := NewHandler()
	tests := []struct {
		method, path string
		status       int
		body         string
	}{
		{"GET", "/hello?name=%E5%B0%8F%E6%98%8E", 200, `{"message":"歡迎,小明"}`},
		{"GET", "/hello", 400, ""},
		{"GET", "/double/21", 200, `{"result":42}`},
		{"GET", "/double/abc", 400, ""},
		{"POST", "/double/1", http.StatusMethodNotAllowed, ""},
	}
	for _, tt := range tests {
		// httptest.NewRecorder:不開網路連線就能測 handler
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, nil))
		if rec.Code != tt.status {
			t.Errorf("%s %s 狀態 = %d,預期 %d", tt.method, tt.path, rec.Code, tt.status)
			continue
		}
		if tt.body != "" && strings.TrimSpace(rec.Body.String()) != tt.body {
			t.Errorf("%s 內容 = %s,預期 %s", tt.path, rec.Body.String(), tt.body)
		}
	}
}
