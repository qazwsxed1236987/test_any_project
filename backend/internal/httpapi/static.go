package httpapi

import (
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

const notBuiltMessage = "前端尚未打包。開發時請開 http://localhost:5173 ,或先執行 build.ps1。"

// spaHandler 提供前端靜態檔案。
//
// Vue Router 的網址(例如 /kitchen)在伺服器上沒有對應檔案,
// 所以沒有副檔名且找不到的路徑一律回 index.html,交給前端路由處理。
func spaHandler(files fs.FS) http.Handler {
	server := http.FileServerFS(files)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

		if name != "" && name != "index.html" {
			if info, err := fs.Stat(files, name); err == nil && !info.IsDir() {
				// 打包後 assets/ 內的檔名含內容雜湊,可以放心長期快取。
				if strings.HasPrefix(name, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				server.ServeHTTP(w, r)
				return
			}
			if path.Ext(name) != "" {
				http.NotFound(w, r)
				return
			}
		}

		index, err := files.Open("index.html")
		if err != nil {
			http.Error(w, notBuiltMessage, http.StatusNotFound)
			return
		}
		defer index.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = io.Copy(w, index) // 失敗代表用戶端已斷線,無事可做
	})
}
