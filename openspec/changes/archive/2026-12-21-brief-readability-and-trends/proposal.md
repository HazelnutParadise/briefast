## Why

2026-12-21 Tim 看了正式站，提出四件事：

1. 「今日大盤走勢預測」夾在盤前總覽下方不好找，要移到右欄，和「今日觀察」同樣式。
2. 每天只看當天新聞，看不出幾天下來反覆出現的走向，也抓不到「之前發生、今天或之後才發酵」的事件。每次排程最後要回看前幾天的晨報，寫條列式洞察：持續趨勢、隱含趨勢、趨勢會延續還是轉折。回看天數由流程依資料決定。
3. 新聞條目的標題和內文左右分欄，讀起來吃力，標題要在上方橫跨整列，內文在下面。
4. 新聞內文太長太艱澀。資訊不刪，但說法要短、要白話，外行人一眼抓到重點。

## What Changes

- 版面：大盤走勢預測搬進右欄，放在今日觀察上方，標題用和今日觀察一樣的粗線小標；判斷依據改為條列以適合窄欄。
- 版面：個股新聞詳情與政治與政策的條目改成上下排列：第一列是股名、代號與多空標籤，第二列是橫跨整列的標題，下面是內文。
- 新欄位 `trends`（選填）：回看的期間、份數與條列洞察，每條有 `kind`（`persistent`、`hidden`、`delayed`、`outlook`）、`title`、`detail_md`。API 驗證欄位，前台在盤前總覽與政治與政策之間新增「近期趨勢洞察」區塊，依四類固定順序顯示；舊報告沒有這個欄位就不顯示。
- 流程說明：
  - 新增「白話寫法」共通規則，套用到所有給讀者看的文字，並附改寫前後示意。
  - `market_outlook.summary_md` 改為 3–5 條帶固定標籤的條列。
  - 第 4 步最後新增「回看近期報告寫趨勢洞察」：先讀 10 份、主題延續就往前讀到最多 20 份，最多 45 個日曆天，讀不到 3 份就省略；延後發酵的事件若影響今天，要回頭補進大盤判斷。
  - JSON 範例、送出前檢查清單、README 與 OpenAPI 同步。

## Non-Goals

- 不新增 API 端點：回看用既有的 `GET /api/report/{date}`。
- 不改排程本身：排程每次從 `GET /api/guide` 讀流程，部署後自動照新流程做。
- 不追溯補寫舊報告的 `trends`。

## Capabilities

### Modified Capabilities

- `report-viewing`：大盤預測位置、新聞條目排版、近期趨勢洞察區塊。
- `report-ingest-api`：`trends` 欄位驗證。
- `daily-brief-workflow`：白話寫法、條列式大盤判斷依據、回看趨勢洞察。

## Impact

- `internal/report/schema.go`、`internal/site/site.go`、`internal/site/styles.go`、`internal/api/overview.go`、`internal/guide/daily-brief.md`、`README.md` 與對應測試。
- 部署後才生效（流程說明嵌在程式裡）。
