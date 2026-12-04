## 1. 觸發

- [x] 1.1 `IngestReport` 回報該日期是否第一次寫入
- [x] 1.2 `ReportHandler` 在台北今天的首次發布後呼叫 `PublishHook`，覆寫、補發與驗證失敗都不呼叫
- [x] 1.3 `internal/routinefire`：晨報純文字、UTF-16 計算的 65,536 字元截斷、標頭、重試規則、結果寫 update_log 且不含 token
- [x] 1.4 `main.go` 讀兩個環境變數接上 hook

## 2. 部署與文件

- [x] 2.1 `docker-compose.yml`、`.env.example` 加入兩個變數
- [x] 2.2 README、AGENTS.md 說明觸發條件與設定方式

## 3. 驗證

- [x] 3.1 `go test ./...`
- [x] 3.2 `openspec validate fire-forecast-routine-on-publish --strict`
