## Why

Briefast 的品牌圖示已經定案：一片躺著的吐司，吐司面印著一頁早報，外形剛好是字母 B。網站目前沒有任何圖示，瀏覽器分頁顯示的是預設圖案，加到手機主畫面也只有網頁縮圖。

Tim 對小尺寸的要求是「小的省略灰線段不好看」，所以每個尺寸都要看得到灰色內文線。

## What Changes

- 所有頁面（含後台）的 head 加上分頁圖示與 iPhone 主畫面圖示的連結。
- `/favicon.ico` 提供 16、24、32、48 像素四個尺寸，每個尺寸都是對齊像素格各自重畫的。
- `/apple-touch-icon.png` 提供 180 像素的主畫面圖示。
- 兩個檔案包進執行檔，沿用插圖的快取與條件式請求做法。
- `syralit.toml` 的 `head_html` 存放全站共用的 head 標籤，公開頁由 `internal/seo` 接在各自的中繼資料後面。

## Non-Goals

- 不提供 SVG 分頁圖示。支援 SVG 的瀏覽器會優先選它，縮到 16 像素時細線落不到像素格上，灰線會糊掉。
- 不新增 web app manifest。網站目前沒有做成可安裝的應用程式。
- 不改報頭、版面、API 與資料庫。

## Capabilities

### Modified Capabilities

- `crawler-metadata`：新增全站圖示的要求。

## Impact

- `main.go`、`syralit.toml`、`internal/site/editorial_assets.go`、`internal/site/assets/`、`internal/seo/meta.go`、`.gitattributes`、`AGENTS.md`、`DESIGN.md` 與對應測試。
- 重新部署後生效。
