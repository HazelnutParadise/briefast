## ADDED Requirements

### Requirement: Plain-language reader text

The guide SHALL require every reader-facing text field to lead with the conclusion, keep one point per sentence, break three or more points into a list, explain unavoidable jargon in plain words on first use, and keep figures with a comparison only when the comparison comes from data fetched this run. Shortening SHALL remove filler, repetition and promotional wording only; events, figures, dates, conditions, countervailing signals and sources SHALL NOT be dropped. The guide SHALL show an illustrative before-and-after rewrite.

#### Scenario: Dense paragraph rewritten

- **WHEN** a draft summary strings an opening view, a closing view and a risk into one long sentence with unexplained jargon
- **THEN** the published text splits them into separate short points, explains the jargon in brackets, and keeps every figure and condition of the draft

### Requirement: Bulleted market outlook basis

The guide SHALL require `market_outlook.summary_md` to be a Markdown list of three to five items, each opening with one of the labels 開盤：, 收盤：, 要小心：, 看法可能改變： or 政治面：, stating the judgement first and its basis after and avoiding analyst jargon such as 改判 or 改看, because the outlook is displayed in a narrow side column.

#### Scenario: Outlook basis as labelled list

- **WHEN** the workflow composes a market outlook with an opening view, a closing view, one countervailing signal and one condition that would change the view
- **THEN** `summary_md` is a list whose items open with 開盤：, 收盤：, 要小心： and 看法可能改變：

### Requirement: Look-back trend insights

As the last part of composing the report, the guide SHALL direct the workflow to read previously published reports through `GET /api/report/{date}`, starting with the ten most recent before the report date and extending to at most twenty when a theme is still present in the earliest one read, within 45 calendar days, and to omit `trends` when fewer than three reports are found. It SHALL classify each insight as persistent, hidden, delayed (a past event whose effect lands today or later) or outlook (continuation or turn, with conditions and timescale), write three to eight items including at least one outlook, cite the dates behind each item and express frequency in trading days rather than report counts, use conditional language for forecasts, rest only on the past reports and this run's collected material, and treat past judgements as views rather than outcomes. When a delayed event affects today and the market outlook did not weigh it, the workflow SHALL revise `market_outlook.summary_md` and reconsider the direction.

#### Scenario: Persisting theme extends the window

- **WHEN** a theme appears in all ten reports first read
- **THEN** the workflow reads further back, up to twenty reports, to find when it began, and records the actual earliest date, latest date and count read

#### Scenario: Too few past reports

- **WHEN** only two earlier reports exist within 45 calendar days
- **THEN** the report omits `trends` entirely and contains no placeholder

#### Scenario: Delayed event affects today

- **WHEN** an earlier report recorded a tariff taking effect on the report date and today's outlook did not mention it
- **THEN** a delayed item names it with the earlier report date, and `market_outlook.summary_md` is revised to weigh it
