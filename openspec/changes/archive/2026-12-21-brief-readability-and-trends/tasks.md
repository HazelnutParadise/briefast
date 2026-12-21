## 1. 資料與驗證

- [x] 1.1 `report.Report` 加 `trends`（`TrendInsights`、`TrendInsight`）與驗證
- [x] 1.2 OpenAPI 的 Report schema 加 `trends`

## 2. 版面

- [x] 2.1 大盤走勢預測移到右欄、今日觀察上方，標題樣式與今日觀察相同
- [x] 2.2 個股新聞與政治事件改為標題橫跨整列、內文在下
- [x] 2.3 新增「近期趨勢洞察」區塊，依四類固定順序顯示

## 3. 流程說明

- [x] 3.1 新增白話寫法共通規則與改寫示意
- [x] 3.2 `market_outlook.summary_md` 改為帶標籤的條列
- [x] 3.3 第 4 步最後新增回看近期報告寫趨勢洞察
- [x] 3.4 JSON 範例、檢查清單、README 同步

## 4. 驗證

- [x] 4.1 `go test ./...`
- [x] 4.2 桌機（1366px）與手機（390px）截圖確認版面
- [x] 4.3 `openspec validate brief-readability-and-trends --strict`
