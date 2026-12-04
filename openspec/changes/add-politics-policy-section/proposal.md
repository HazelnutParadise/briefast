## Why

晨報沒有地方放政治與政策事件。外電只能寫進盤前總覽，大盤判斷也沒有被要求衡量政治事件。2026-12-04 的晨報只在總覽帶過一句輝達執行長在美國參議院聽證會承認晶片可能遭走私，大盤判斷只依據費半大漲與夜盤收高喊偏多。這類事件 2026 年 11 月曾與台股大跌同步發生，讀者需要看到它，判斷也需要交代它。

## What Changes

- 報告 JSON 新增選填欄位 `politics`：每個事件有 `headline`、`summary_md`、`impact_md`（可能受影響的台股產業或個股）、`sources`。API 驗證非空白與來源網址，舊報告不帶這個欄位仍然有效。
- 報告頁在今日觀察之後、個股多空判斷之前顯示「政治與政策」章節；空陣列顯示一行無事件，舊報告不顯示。
- 每日流程新增第三輪「政治與政策」判讀，批次 4 加入中央社國內政治與國際焦點 RSS，批次 5 加入 BBC 國際與商業、半島電視台（可抓全文），以及紐時政治與國際 RSS、美聯社（Google 新聞搜尋 RSS）當只有標題的線索；全部免費、不需金鑰，外電可用於 `politics` 與大盤判斷；`politics` 有事件時，大盤判斷要交代它們對開盤與收盤的影響。
- OpenAPI 文件、README 與 DESIGN.md 同步。

## Non-Goals

不改歷史報告、不改 `calls` 與 `stock_news` 的證據規則（外電仍不能建立個股判斷）、不新增端點或資料表、不改排程。

## Capabilities

### Modified Capabilities

- `report-ingest-api`：新增 `politics` 驗證。
- `report-viewing`：版面插入政治與政策章節。
- `daily-brief-workflow`：第三輪判讀、批次 4 新來源、外電與外國政治動向的去處、大盤判斷要衡量政治事件、同日重跑比對加入政治事件數。

## Impact

- Modified: `internal/report/schema.go`, `internal/site/site.go`, `internal/api/overview.go`, `internal/guide/daily-brief.md`, `README.md`, `DESIGN.md` 與對應測試
- 無資料庫遷移；報告以原始 JSON 儲存，舊資料不受影響。
- 部署後雲端排程下一次讀取 `GET /api/guide` 就會照新流程產出 `politics`。部署前排程送出的報告不帶這個欄位，仍會被接受。
