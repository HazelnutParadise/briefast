## Why

「讀新聞預測台股」排程要拿當天晨報當輸入。現在它只能在固定時間自己去讀網站，晨報晚出（中位數 07:47，最晚 08:35）時它會讀不到，或要等到 08:07 的備援。讓 Briefast 在晨報第一次成功發布的當下觸發它，並把晨報全文放進觸發內容，預測就能接在晨報後面跑，不必再渲染網頁。

## What Changes

- `POST /api/report` 成功寫入後，若這是該日期第一次發布、且日期是台北今天，就在背景呼叫 Claude Code 排程的 `/fire` API 一次，`text` 是晨報純文字（第一行日期與標題，上限 65,536 字元，超過截斷）。同日覆寫與補發過去日期不觸發。
- 呼叫不影響晨報回應：網路錯誤或 5xx 最多重試一次；429 等 `Retry-After`（沒有就等 1 分鐘，超過 15 分鐘就放棄）後重試一次；其他 4xx 不重試。結果寫進 update_log（`routine_fire_ok`／`routine_fire_failed`）與程式 log，不含 token。
- 新增部署變數 `CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_URL`、`CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_TOKEN`；任一個沒設就不觸發。`.env.example`、Compose、README 同步。

## Non-Goals

不改報告格式、版面、每日流程說明與雲端排程；不做重複觸發的去重（下游排程自己只登記同一進場日的第一批，也有 08:07 備援）；不提供手動重新觸發。

## Capabilities

### Modified Capabilities

- `report-ingest-api`：成功發布後觸發下游排程。
- `deployment`：部署變數加入排程網址與 token。

## Impact

- New: `internal/routinefire/`
- Modified: `internal/api/report.go`、`internal/api/routes.go`、`internal/store/store.go`（`IngestReport` 回報是否為首次發布）、`main.go`、`docker-compose.yml`、`.env.example`、`README.md`、`AGENTS.md` 與對應測試
- 無資料庫遷移。沒設兩個變數時行為與現在相同。
