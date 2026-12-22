## MODIFIED Requirements

### Requirement: Bulleted market outlook basis

The guide SHALL require `market_outlook.summary_md` to be a Markdown list of three to six items, each opening with one of the labels 開盤：, 收盤：, 近期趨勢：, 政治面：, 要小心： or 看法可能改變：, stating the judgement first and its basis after and avoiding analyst jargon such as 改判 or 改看, because the outlook is displayed in a narrow side column.

#### Scenario: Outlook basis as labelled list

- **WHEN** the workflow composes a market outlook with an opening view, a closing view, one countervailing signal and one condition that would change the view
- **THEN** `summary_md` is a list whose items open with 開盤：, 收盤：, 要小心： and 看法可能改變：

### Requirement: Look-back trend insights

After collection and before any judgement, the guide SHALL direct the workflow to read previously published reports through `GET /api/report/{date}`, starting with the ten most recent before the report date and extending to at most twenty when a theme is still present in the earliest one read, within 45 calendar days, to keep working notes of running themes, events falling due and open watch points, and to omit `trends` when fewer than three reports are found. It SHALL write `trends` after the industry, stock, politics and conference work and before the market outlook. It SHALL classify each insight as persistent, hidden, delayed (a past event whose effect lands today or later) or outlook (continuation or turn, with conditions and timescale), write three to eight items including at least one outlook, cite the dates behind each item and express frequency in trading days rather than report counts, use conditional language for forecasts, rest only on the past reports and this run's collected material, and treat past judgements as views rather than outcomes. The market outlook SHALL weigh any delayed event that affects today.

#### Scenario: Persisting theme extends the window

- **WHEN** a theme appears in all ten reports first read
- **THEN** the workflow reads further back, up to twenty reports, to find when it began, and records the actual earliest date, latest date and count read

#### Scenario: Too few past reports

- **WHEN** only two earlier reports exist within 45 calendar days
- **THEN** the report omits `trends` entirely and contains no placeholder

#### Scenario: Delayed event affects today

- **WHEN** an earlier report recorded a tariff taking effect on the report date
- **THEN** a delayed item names it with the earlier report date, and the market outlook written afterwards weighs it

## ADDED Requirements

### Requirement: Report blocks inform one another

The guide SHALL state, for each report block, which other blocks and look-back notes to consult before writing it. After the politics pass it SHALL send the workflow back to the industries and stocks that political events name. Today's watch, overview and headline SHALL be written after the market outlook, followed by a whole-report consistency check. One event appearing in several blocks SHALL count as one piece of evidence, and cross-referencing SHALL NOT admit a stock without news in the current window.

#### Scenario: Political event changes a stock judgement

- **WHEN** a political event names a company that already has a stock entry written without considering it
- **THEN** the workflow revisits that entry and adds the effect or changes its call

#### Scenario: Trend does not admit a stock

- **WHEN** a multi-day trend favours a company with no news in the current window
- **THEN** no calls or stock_news entry is created for it

### Requirement: Recent trends weighed in the market outlook

When a report carries `trends`, the guide SHALL require `market_outlook.summary_md` to include a 近期趨勢： item stating whether the most relevant trend lifts, weighs on or barely affects today, with the reason. A trend SHALL NOT by itself decide `direction`, its length SHALL NOT be treated as evidence that it continues today, and past reports' judgements SHALL NOT be cited as evidence for today's.

#### Scenario: Trend conflicts with today's news

- **WHEN** foreign investors bought for several days but today's verified news points to selling
- **THEN** the 近期趨勢： item states the conflict and its weighting, and the direction rests on today's evidence

#### Scenario: Trends irrelevant today

- **WHEN** none of the trends bears on today's session
- **THEN** the 近期趨勢： item says the effect today is small
