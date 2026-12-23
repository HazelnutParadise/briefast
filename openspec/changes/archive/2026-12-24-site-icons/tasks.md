## 1. 圖示檔案

- [x] 1.1 `favicon.ico`（16、24、32、48）與 `apple-touch-icon.png`（180）包進執行檔
- [x] 1.2 `/favicon.ico` 與 `/apple-touch-icon.png` 回傳正確型別、快取標頭與 304

## 2. 頁面標籤

- [x] 2.1 `syralit.toml` 的 `head_html` 宣告兩個圖示連結
- [x] 2.2 公開頁的 `DocumentFunc` 接上共用標籤
- [x] 2.3 AGENTS 與 DESIGN 同步

## 3. 驗證

- [x] 3.1 `go vet ./...` 與 `go test ./...`
- [x] 3.2 啟動伺服器，從四種頁面取出圖示網址並實際下載比對
- [x] 3.3 淺色與深色分頁底色上檢查 16、24、32、48 像素
