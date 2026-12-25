## Why

Tim 發現晨報的夜盤漲跌總是跟看到的實際數字差一點。核對 2026-11-17 至 12-24 有寫夜盤點數的 22 份晨報，夜盤收盤價與契約都正確，差別在比較基準：網站拿前一日盤的收盤價（最後一筆成交價）當基準，期交所公布的漲跌用前一日盤的結算價。22 份的差距是 1 至 104 點，中位數 26 點。2026-12-22 的方向還相反，晨報寫漲 7 點，期交所公布跌 12 點。

## What Changes

- `POST /api/tx-night` 改以前一交易日同契約日盤的結算價計算漲跌、百分比與方向。
- **BREAKING** 回應欄位 `previous_regular_close` 改為 `previous_settlement`。唯一的使用者是照流程說明執行的晨報排程，說明與程式一起部署。
- 流程說明寫明公開報告的夜盤漲跌以結算價為準。

## Non-Goals

- 不回頭改寫已發布的報告。
- 夜盤收盤價、契約選擇與日期配對的規則不變。

## Capabilities

### Modified Capabilities

- `tx-night-api`：夜盤漲跌的比較基準與回應欄位。
- `daily-brief-workflow`：大盤判斷使用的夜盤漲跌基準。

## Impact

- `internal/txnight`、`internal/api/routes.go`、`internal/guide/daily-brief.md`。重新部署後生效，排程不用改。
