package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"snackpos/internal/domain"
)

const maxBodyBytes = 64 << 10 // 64 KiB

// handlerFunc 讓 handler 直接回傳 error,錯誤處理集中在 handle,
// 不必在每個 handler 重複寫狀態碼。
type handlerFunc func(w http.ResponseWriter, r *http.Request) error

func (a *api) handle(h handlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			a.writeError(w, r, err)
		}
	}
}

type errorBody struct {
	Error string `json:"error"`
}

func (a *api) writeError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusConflict
	case isUnauthorized(err):
		status = http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		status = http.StatusForbidden
	case errors.Is(err, domain.ErrTooMany):
		status = http.StatusTooManyRequests
	}
	message := err.Error()
	if status == http.StatusInternalServerError {
		// 內部錯誤只寫進 log,不要把 SQL 等細節回給用戶端。
		a.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		message = "系統發生錯誤,請稍後再試"
	}
	a.writeJSON(w, status, errorBody{Error: message})
}

func isUnauthorized(err error) bool { return errors.Is(err, domain.ErrUnauthorized) }

func (a *api) writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status) // 必須在寫入 body 之前
	if err := json.NewEncoder(w).Encode(v); err != nil {
		a.log.Warn("寫入回應失敗", "error", err)
	}
}

// respond 是「成功就回 JSON,失敗就回 error」的泛型輔助函式。
func respond[T any](a *api, w http.ResponseWriter, status int, v T, err error) error {
	if err != nil {
		return err
	}
	a.writeJSON(w, status, v)
	return nil
}

// decodeJSON 嚴格解析請求內容:限制大小、拒絕未知欄位、只接受一個 JSON 值。
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return domain.Invalid("請求內容格式錯誤")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return domain.Invalid("請求內容格式錯誤")
	}
	return nil
}

// pathID 讀取路徑參數(例如 /api/orders/{id})。
func pathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		return 0, domain.Invalid("ID 格式錯誤")
	}
	return id, nil
}
