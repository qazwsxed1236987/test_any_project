// Package web 把打包好的前端嵌進 Go 執行檔,部署時只需要一個 .exe。
package web

import (
	"embed"
	"io/fs"
)

// dist 由前端的 `npm run build` 產生。all: 前綴讓 . 或 _ 開頭的檔案也被包含。
//
//go:embed all:dist
var dist embed.FS

// Files 回傳以 dist 為根目錄的檔案系統。
func Files() (fs.FS, error) {
	return fs.Sub(dist, "dist")
}
