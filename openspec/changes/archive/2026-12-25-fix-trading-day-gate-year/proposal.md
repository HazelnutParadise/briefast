## Why

2026-12-25（行憲紀念日）台股休市，但流程說明指定的端點 `openapi.twse.com.tw/v1/holidaySchedule/holidaySchedule` 當天只回傳 2027 年的 29 筆資料。照「平日沒有對到休市條目就是交易日」的規則，會把 12/25 當成交易日並發布晨報。

## What Changes

- 交易日閘門改查證交所指定年度的開休市表，年度依報告日期決定。
- 使用前先核對回應的年份，年份不符視為端點失敗。

## Non-Goals

- 端點重試後仍失敗時照常執行的規則不變。

## Capabilities

### Modified Capabilities

- `daily-brief-workflow`：交易日閘門的查證端點與年份核對。

## Impact

- `internal/guide/daily-brief.md`。重新部署後生效，排程不用改。
