# daily-brief-workflow Specification

## Purpose

每日盤前晨報的工作流程：交易日檢查、新聞蒐集與去重、產業與個股判讀、法說會處理、報告 JSON 組成與發布。流程說明由 `GET /api/guide` 提供。

## Requirements

### Requirement: Daily workflow guide served by the API

The daily pre-market workflow SHALL be served by GET /api/guide as ordered steps: collect industry and stock market news, judge stock calls from the news, compose the report JSON, and POST it to the site API. The repo SHALL NOT ship a separate daily-brief skill package. The README SHALL provide the one-line Cowork task instruction that tells the agent to read the workspace .env and then follow GET /api/guide.

#### Scenario: Guide discoverable

- **WHEN** an agent configured only with the site URL and an API key calls GET /api/guide
- **THEN** it receives the daily-brief workflow with the four workflow steps documented

#### Scenario: No skill package left

- **WHEN** the repo is checked after this change
- **THEN** skills/daily-brief/ does not exist and no file refers to its SKILL.md or scripts

---

### Requirement: Guide output contract

The guide SHALL embed the full report JSON schema with a filled example and SHALL instruct the agent to produce a payload conforming to it. The guide SHALL require that every stock call carries a one-line reason and at least one news source, and that stocks with major news but no clear direction are emitted as stock_news entries with call none.

#### Scenario: Unclear direction handled

- **WHEN** the agent finds major news about a stock but cannot judge direction
- **THEN** the guide directs it to emit a stock_news entry with call none and no calls-list entry

---

### Requirement: Endpoint configuration via environment

The guide SHALL direct the agent to read the site URL from BRIEFAST_URL and the API key from BRIEFAST_API_KEY. For each key, the agent SHALL first use the process environment variable of that name; when it is unset or blank, the agent SHALL use the same key from a .env file at the execution workspace root in KEY=VALUE format. The guide SHALL NOT contain a hardcoded URL or key. The README SHALL show a workspace .env template listing the two keys with placeholder values and no real secrets, and SHALL state that a cloud schedule only needs the two environment variables. The guide and the README task instruction SHALL tell the agent to stop and report which key is missing when neither source provides a non-blank value for it.

#### Scenario: Missing credentials

- **WHEN** BRIEFAST_API_KEY is unset or blank in the environment and the workspace root has no .env file or no non-blank BRIEFAST_API_KEY in it, when the workflow runs
- **THEN** the workflow stops before collecting and reports the missing configuration

#### Scenario: Template present

- **WHEN** a user prepares a new execution workspace
- **THEN** the README shows the two required keys with placeholder values to copy into the workspace .env

#### Scenario: Cloud schedule with environment variables only

- **WHEN** a cloud schedule sets BRIEFAST_URL and BRIEFAST_API_KEY as environment variables and the workspace has no .env file
- **THEN** the workflow uses the environment values and proceeds without stopping

#### Scenario: Environment value takes precedence

- **WHEN** BRIEFAST_URL is set in both the environment and the workspace .env with different values
- **THEN** the agent uses the environment value

### Requirement: Failure reporting

The guide SHALL instruct the agent to treat a non-200 API response as a failure, include the response body in its report, and retry once on 5xx errors before reporting failure.

#### Scenario: Validation rejection surfaced

- **WHEN** the API responds 400 with an errors array
- **THEN** the agent fixes the payload per the errors when possible, otherwise reports the errors verbatim

---

### Requirement: Fixed industry taxonomy

The guide SHALL instruct the agent to emit the industries array using exactly four fixed section names — 科技, 金融, 傳產, 房地產 — defined as a closed taxonomy in which every Taiwan-market-relevant industry news item is assigned to exactly one section. Within each section, the guide SHALL require the day's content to be split into events, each carrying its own headline and body. The guide SHALL allow a section to be omitted only after the agent has actively checked that day's sources and found no news for it; omission MUST be a verified decision, not an oversight. The guide SHALL NOT allow section names outside the four fixed names, and SHALL NOT allow a retained section to carry an empty event list.

#### Scenario: News assigned to fixed sections

- **WHEN** the agent composes the industries array from the day's collected news
- **THEN** every industry entry uses one of the four fixed names and carries at least one event, each event having its own headline and body

##### Example: closed-taxonomy assignment

| News topic | Section |
| --- | --- |
| 記憶體價格續漲、封測追單 | 科技 |
| 金管會要求國銀內控清查 | 金融 |
| 貨櫃運價指數反彈 | 傳產 |
| 北台灣預售屋成交降溫 | 房地產 |
| 生技廠取得美國藥證 | 傳產 |

#### Scenario: Empty section omitted after verification

- **WHEN** the agent has checked all sources and found no 房地產 news in the collection window
- **THEN** the 房地產 entry is omitted from industries without placeholder content

---

### Requirement: Analyst perspective guidance

The guide SHALL instruct the agent to write industry sections from an industry analyst's perspective — explaining supply-demand shifts, pricing, and cross-company implications rather than restating headlines — and to write stock_news entries from an equity analyst's perspective — interpreting each news item against the company's situation, including fundamentals context when fresh data is available.

#### Scenario: Industry section interprets rather than restates

- **WHEN** the agent writes an industry section covering a memory price increase
- **THEN** the summary explains the supply-demand driver and which parts of the chain benefit or suffer, instead of only repeating the headline

---

### Requirement: Fundamentals freshness discipline

The guide SHALL require that every fundamentals figure (revenue, EPS, margins, or similar) cited in the report comes from data fetched during the current run from a public source, and that each figure is labeled with its data period. The guide SHALL forbid writing fundamentals figures from model memory. When fresh fundamentals data cannot be fetched, the guide SHALL direct the agent to omit fundamentals context rather than fabricate or approximate it.

#### Scenario: Unfetchable fundamentals omitted

- **WHEN** the agent wants to add revenue context for a stock but cannot fetch current-period data during the run
- **THEN** the stock entry is written from the news alone, with no fundamentals figures

#### Scenario: Cited figure carries its period

- **WHEN** the agent cites a monthly revenue figure fetched from TWSE OpenAPI
- **THEN** the figure appears with its data period, such as 7 月營收

---

### Requirement: Watch points in dedicated fields

The guide SHALL require every stock_news entry and every industries entry to carry a non-empty watch_md field listing one or two forward-looking points the reader can verify later. Each stock-level watch point MUST tie back to the news or fundamentals cited in that entry; each industry-level watch point MUST tie back to the developments reported in that section's events. The guide SHALL forbid duplicating watch points inside event or stock summary bodies and SHALL forbid templated filler watch points that name nothing verifiable.

#### Scenario: Stock watch points populated

- **WHEN** the agent writes a stock_news entry for a company announcing capacity expansion
- **THEN** the entry's watch_md names verifiable follow-ups, such as the timing of new capacity coming online, and summary_md contains no watch-point segment

#### Scenario: Industry watch points populated

- **WHEN** the agent writes the 科技 section covering a memory price increase
- **THEN** the section's watch_md names verifiable follow-ups, such as the next contract-price announcement to watch

---

### Requirement: Source collection completeness gate

The guide SHALL require the agent to record the success or failure of every configured news source during collection and to retry each failed source once. A source that remains unreachable after the retry SHALL NOT stop publication; the guide SHALL direct the agent to publish from what it did collect and to list every missing source in its run report, including the primary source when it is among the failures. Collection mechanics SHALL stay internal: the guide SHALL forbid naming the source roster, the batch structure, or any source outage inside report content such as overview_md or any summary field, so the published report never discloses coverage gaps or how collection works. A limit that changes a conclusion is not a collection detail and SHALL be stated to the reader as the "Reader-facing evidence limits" requirement describes. Per-article citations in the sources field are unaffected. The guide SHALL NOT treat a source that returned successfully with no articles in the window as a failure.

#### Scenario: Primary source failure stays internal

- **WHEN** cnyes remains unreachable after one retry
- **THEN** the agent composes the report from the remaining sources, names the outage only in its run report, and the published report contains no mention of the missing source or of thinner coverage

#### Scenario: Secondary source failure disclosed internally

- **WHEN** two secondary sources remain unreachable after one retry and cnyes succeeded
- **THEN** the agent publishes the report and lists both missing sources in its run report, with nothing about them in report content

### Requirement: Same-day overwrite guard

The guide SHALL require the agent, before POSTing a report for a date that already has a published report, to compare the new report's industries count, stock_news count and politics event count against the published version, counting an absent politics field as zero. When any count is lower, the guide SHALL direct the agent to stop, explain why the new report carries less content, and wait for instruction instead of overwriting.

#### Scenario: Shrinking rerun halted

- **WHEN** a rerun for a date produces three industries while the published report for that date has four
- **THEN** the agent stops before POSTing, explains the reduction, and waits for instruction

#### Scenario: Non-shrinking rerun proceeds

- **WHEN** a rerun produces counts equal to or greater than the published report for that date
- **THEN** the agent POSTs the report without an extra confirmation step

#### Scenario: Rerun that loses politics events halted

- **WHEN** a rerun carries no politics events while the published report for that date has two
- **THEN** the agent stops before POSTing, explains the reduction, and waits for instruction

---

### Requirement: Taiwan-market coverage boundary

The guide SHALL limit calls and stock_news entries to Taiwan-listed stocks. The guide SHALL direct international market developments and foreign-listed company news into overview_md, and actions or statements by foreign governments and politicians into politics, and SHALL NOT allow foreign-listed symbols in calls or stock_news.

#### Scenario: Foreign stock news routed to overview

- **WHEN** the day's news includes a major move in a US-listed company relevant to Taiwan supply chains
- **THEN** the development is summarized in overview_md, and no calls or stock_news entry is created for the foreign symbol

---

### Requirement: One-sentence headlines

The guide SHALL require every industries event and every stock_news entry to carry a non-empty one-sentence headline. Each headline MUST state what happened and why it matters, SHALL NOT be a bare topic label such as a two-word category name, and SHALL NOT restate the first sentence of the body it introduces. The guide SHALL require events within one industry section to be grouped by theme so that one event covers a related cluster of developments rather than one event per article.

#### Scenario: Industry event headline states the development

- **WHEN** the agent writes a 科技 event covering rising memory contract prices
- **THEN** the event headline names the price move and its consequence rather than a label such as 記憶體供需

#### Scenario: Stock headline distinct from body

- **WHEN** the agent writes a stock_news entry whose summary opens by describing a capacity expansion
- **THEN** the entry headline conveys the development and its significance in wording that is not a copy of that opening sentence

---

### Requirement: Pinned source endpoints

The guide SHALL pin every news source to a named list endpoint verified to be reachable and to yield full article text, and SHALL NOT direct the agent to discover sources from portal homepages. The pinned set SHALL be: cnyes category list API with the six categories tw_stock, headline, tech, tw_macro, cnyeshouse, and wd_stock, whose list response already carries full article content and stock tags so no detail-page fetch is made, with wd_stock feeding overview_md only; TWSE OpenAPI datasets t187ap04_L (material information) and t187ap05_L (monthly revenue) pulled whole and filtered by the collection window; CTEE rss_web livenews RSS for the six categories policy, stock, finance, industry, house, and tech, with article bodies fetched over plain HTTP and no headless browser; CNA finance RSS; CNA domestic politics RSS (feeds.feedburner.com/rsscna/politics) and CNA international RSS (feeds.feedburner.com/rsscna/intworld), feeding the politics pass; TechNews site feed; LTN business RSS; CNBC top stories RSS at www.cnbc.com/id/100003114/device/rss/rss.html, with CNBC article bodies fetched over plain HTTP; BBC world and business RSS and Al Jazeera RSS, with article bodies fetched over plain HTTP; and, as headline-only leads, NYT politics and world RSS and a Google News RSS search restricted to apnews.com. Every foreign source is free and needs no key, and all of them are subject to the foreign wire scope requirement. The guide SHALL NOT list WSJ Markets as a source, because its article pages sit behind a paywall and feed summaries alone cannot support judgement, and SHALL NOT list UDN as a source.

Because CNBC sits behind Akamai and rejects tool-style User-Agent values (curl, python-requests, Claude-User and similar) with 403 Access Denied on both the feed and article pages, the guide SHALL require every CNBC request — the RSS list fetch and each article-page fetch — to carry a desktop browser User-Agent header, SHALL print one working User-Agent string and a copyable curl invocation in the batch five instructions, and SHALL direct the agent, on any CNBC 403, to first confirm the header was sent and resend with it before treating the response as a source failure. Only a 403 or connection failure that persists with the browser User-Agent SHALL count as a CNBC failure under the source collection completeness gate. The CNBC feed description carries only a one-sentence summary, so the guide SHALL NOT offer feed summaries as a substitute for fetching the article page.

#### Scenario: Collection uses pinned endpoints

- **WHEN** the agent collects news for the day
- **THEN** every list fetch targets one of the pinned endpoints and cnyes article content is taken from the list response without a detail-page fetch

#### Scenario: No headless browser required

- **WHEN** the agent collects CTEE articles
- **THEN** list discovery uses the CTEE RSS endpoints and article bodies are fetched over plain HTTP

#### Scenario: CNBC requests carry a browser User-Agent

- **WHEN** the agent fetches the CNBC top stories RSS or any CNBC article page
- **THEN** the request carries the desktop browser User-Agent string given in the guide, the feed returns 200 with its items, and the article page returns 200 with parsable body text

##### Example: Same endpoint, different User-Agent

| User-Agent sent | RSS response | Article page response |
| --------------- | ------------ | --------------------- |
| curl default (curl/8.x) | 403 Access Denied, server AkamaiGHost | 403 |
| Claude-User/1.0 | 403 | 403 |
| Desktop Chrome string from the guide | 200, 30 items | 200, body text extractable |

#### Scenario: CNBC 403 is checked against the header before being recorded as failure

- **WHEN** a CNBC request returns 403
- **THEN** the agent verifies the browser User-Agent header was sent, resends with it if it was missing, and records CNBC as a failed source only when the browser-User-Agent request also fails after the one retry allowed by the completeness gate

### Requirement: TWSE request throttling

The guide SHALL require TWSE OpenAPI requests to run serially with an interval of at least five seconds between requests, and SHALL forbid parallel TWSE fetches. When TWSE responds 429 or refuses the connection, the guide SHALL direct the agent to wait sixty seconds and retry once; when the retry also fails, the agent SHALL treat TWSE as a failed secondary source under the source collection completeness gate.

#### Scenario: Rate limited then recovered

- **WHEN** a TWSE request returns 429 and the retry sixty seconds later succeeds
- **THEN** collection continues normally with no failure disclosure needed for TWSE

#### Scenario: Rate limited twice

- **WHEN** a TWSE request returns 429 and the retry sixty seconds later also fails
- **THEN** the agent proceeds without TWSE data and lists TWSE as a missing source in its run report

---

### Requirement: Two-pass ranked judgement

The guide SHALL split judgement into passes run in order: an industry pass using the industry analyst perspective, then a stock pass using the equity analyst perspective, then the politics and policy pass defined in its own requirement. Before writing in each pass, the guide SHALL require the agent to rank the window's news by importance using that pass's criteria, compared in listed order. Industry-pass criteria: (1) supply-demand or price shifts that already happened, (2) policy or regulatory measures about to take binding effect, (3) breadth of impact across the chain, (4) durability of the shift, (5) certainty of the information. Stock-pass criteria: (1) quantifiable earnings impact already visible, (2) factual tier — company disclosure above company outlook above analyst views above supply-chain chatter above rumor, (3) how soon the impact shows up in results, (4) irreversible change in competitive position, (5) fund-flow signals as corroboration only. The ranking SHALL govern only which events lead a section, how much depth each item receives, and ordering within summaries; the guide SHALL forbid using the ranking to cap or exclude items from the report, and the no-quota rule SHALL remain in force.

#### Scenario: Ranking shapes emphasis not inclusion

- **WHEN** the industry pass ranks a confirmed contract-price increase above an unconfirmed capacity rumor
- **THEN** the price increase leads its section with more depth while the rumor still appears with appropriate hedging, and neither is dropped because of rank

#### Scenario: Same news ranked differently per pass

- **WHEN** a policy announcement ranks high in the industry pass but has no quantifiable earnings impact for a specific stock
- **THEN** the industry section leads with it while the stock pass gives it lower emphasis in the affected entries

---

### Requirement: Analyst summary writing craft

The guide SHALL include writing-craft rules for both judgement passes, all bound by two guards: information may come only from the collected news or data fetched during the current run, and when the required material is absent the sentence is omitted entirely rather than replaced with a placeholder such as a cannot-estimate phrase. Industry-pass craft: figures SHALL carry direction, magnitude, period, and a comparison baseline only as stated in the news; price or supply-demand shifts SHALL be attributed to the supply side or the demand side together with the durability implication, and when the news does not state the driver the summary SHALL say the driver is unclear rather than invent one — this is the only rule where missing material is stated instead of omitted; summaries SHALL describe impact distribution as who benefits, who absorbs cost, and who can pass it through; events covered in depth SHALL state whether the shift is cyclical or structural, consistent with the durability ranking criterion. Stock-pass craft: each entry SHALL open with what the news changes about the judgement, one level deeper than the entry headline, and entries with call none SHALL open with why direction cannot be judged; magnitude conversion against company financials SHALL appear only when the base figures were fetched during the current run; expectation-gap statements SHALL rest only on expectations stated in the news or on events already registered in the dedup script; promotional wording SHALL be translated into facts, with unquantified deals downgraded to stated intent; attribution SHALL name sources only as the news names them, keeping vague subjects vague with the certainty tier lowered accordingly. The guide SHALL mark its example table as illustrative, not as sentence templates to copy.

#### Scenario: Unstated driver acknowledged not invented

- **WHEN** the news reports a price rise without stating whether supply cuts or demand pull drives it
- **THEN** the event summary marks the driver as unclear instead of asserting a cause

#### Scenario: Magnitude omitted without placeholder

- **WHEN** a stock entry cites a contract win but no base revenue figure was fetched this run
- **THEN** the entry carries no magnitude comparison and no cannot-estimate placeholder sentence

#### Scenario: None entry opens with the uncertainty

- **WHEN** a stock entry carries call none
- **THEN** its summary opens by stating why the direction cannot be judged from the day's news

---

### Requirement: Batched collection with per-batch counts

The guide SHALL split collection into five named batches, each naming the endpoints it covers and each reporting its own counts. Batch one SHALL cover the six cnyes category endpoints and report, per category, how many items were returned and how many of those were unread. Batch two SHALL cover the two TWSE datasets and report, per dataset, how many records fall inside the collection window. Batch three SHALL cover the six CTEE category feeds and report unread counts per category. Batch four SHALL cover the CNA finance, CNA domestic politics, CNA international, TechNews, and LTN feeds and report unread counts per source. Batch five SHALL cover the CNBC, BBC world, BBC business, Al Jazeera, NYT politics, NYT world and AP search feeds and report returned and unread counts per source.

The five batches MAY run in parallel with one another, since they target independent hosts. Within batch two the two TWSE requests SHALL remain serial under the existing interval rule, because that limit applies per host rather than per batch. After all batches return, the guide SHALL require a consolidated table covering every source, and SHALL forbid starting judgement until that table is complete — an absent entry SHALL be treated as an unattempted source, not as an absence of news. A batch whose sources remain unreachable after the retry SHALL be recorded as failed in the consolidated table and handled under the source collection completeness gate: publication proceeds from what was collected, including when the failed batch is the primary source batch or batch five, and every missing source is listed in the run report.

#### Scenario: Counts reported per batch

- **WHEN** the agent runs the five batches concurrently
- **THEN** each batch reports its own per-endpoint counts and judgement waits until all five have reported

#### Scenario: Missing batch blocks judgement

- **WHEN** the consolidated table lacks an entry for the CTEE batch
- **THEN** judgement does not begin and the agent resolves the gap by fetching that batch or recording it as a failed source

#### Scenario: Primary batch failure does not stop the run

- **WHEN** the cnyes batch fails after its retry while the other batches returned successfully
- **THEN** the agent composes and publishes the report from the remaining batches, lists cnyes in its run report, and the published report content discloses nothing about the outage

#### Scenario: Foreign wire batch failure does not stop the run

- **WHEN** the CNBC feed remains unreachable after one retry
- **THEN** the agent publishes from the remaining batches and lists CNBC as a missing source in its run report

---

### Requirement: Foreign wire scope and cross-language deduplication

The guide SHALL restrict foreign wire content (batch five) to overview_md, to background context inside industry event summaries, to politics events, and to evidence for the market outlook, and SHALL NOT allow foreign wire items to create or support calls or stock_news entries. Because POST /api/seen/similar compares article bodies within one language and cannot match a Chinese article against an English article covering the same event, the guide SHALL direct the agent to deduplicate foreign wire items by event against the Taiwanese sources collected in the same run: a foreign wire item whose event is already covered by a Taiwanese source SHALL be judged as not reported, recorded via POST /api/seen/record with decision skipped, and the Taiwanese version SHALL be the one used. Only foreign wire items covering events absent from the Taiwanese sources SHALL feed report content.

#### Scenario: Event already covered by Taiwanese media

- **WHEN** a CNBC item covers a Fed statement that a cnyes article in the same collection window already reports
- **THEN** the CNBC item is recorded as skipped and overview_md draws on the cnyes version

#### Scenario: Event only in foreign wires

- **WHEN** a CNBC item reports an export-control detail that no Taiwanese source in the window covers
- **THEN** the item informs overview_md, industry event background or a politics event, and no calls or stock_news entry cites it

### Requirement: Previous-close reference data

The guide SHALL direct the agent to fetch previous trading day closing prices during collection, using two plain-HTTP requests: the TWSE listed-stock daily trading dataset exchangeReport/STOCK_DAY_ALL on openapi.twse.com.tw, and the TPEx mainboard daily close quotes dataset openapi/v1/tpex_mainboard_daily_close_quotes on www.tpex.org.tw. The TWSE request SHALL follow the existing TWSE request throttling requirement; the TPEx host is outside that throttle. The agent SHALL validate the trading date embedded in each response (ROC calendar format) against the expected previous trading day in Taipei time, and SHALL treat a response carrying an older date as a failed fetch rather than silently using stale prices. The agent SHALL report, per source, how many records were returned and the embedded data date.

The guide SHALL require the agent to save each response to a file in the working directory and to read prices only by querying those files for the symbols named in the collected news, using file-query tools such as jq or grep. The agent SHALL NOT load a full-market response into the conversation context. Date validation and count reporting SHALL likewise be satisfied by querying the saved files for the embedded date field and the record count, not by reading the responses whole.

Closing prices SHALL serve as judgement context — for example whether news appears already priced in, or as a magnitude baseline — and MAY be quoted in report content only with the price date stated. The guide SHALL forbid creating calls or stock_news entries from price movement alone without supporting news from the collection window. When both price fetches fail after one retry each, the agent SHALL proceed to judge and publish from news alone, list the missing price data in its run report, and disclose nothing about the gap in report content, consistent with the source collection completeness gate's internal-disclosure rule.

#### Scenario: Prices fetched and dated

- **WHEN** the agent fetches both closing-price datasets before judgement on a normal trading morning
- **THEN** each response's embedded date matches the previous Taipei trading day, the agent reports record counts and the data date per source, and judgement proceeds with prices available as context

#### Scenario: Stale date treated as failure

- **WHEN** the TWSE response carries an embedded date older than the previous Taipei trading day after the retry
- **THEN** the agent treats the TWSE price fetch as failed, judges without listed-stock prices, and lists the gap in its run report with nothing disclosed in report content

#### Scenario: No call from price movement alone

- **WHEN** a stock shows a sharp previous-day price move but no news about it exists in the collection window
- **THEN** no calls or stock_news entry is created for that stock, and the price move at most informs context inside entries already backed by news

#### Scenario: Prices queried from saved files by symbol

- **WHEN** the agent needs previous-close prices for the stocks named in the collected news
- **THEN** the agent queries the saved response files for those symbols only, and the full-market payload is never read into the conversation context

##### Example: price quoting with date

| Situation | Allowed in report content | Not allowed |
|-----------|--------------------------|-------------|
| TSMC news entry, price date 2026-08-14 | 昨收（8/14）1,080 元，利多公布前已連漲 | 昨收 1,080 元（無日期標示） |

---

### Requirement: Trading-day gate before collection

The guide SHALL determine, after reading `.env` and before any news collection begins, whether the current date in the Asia/Taipei timezone is a Taiwan stock market trading day. On a non-trading day the run SHALL end immediately: no collection, no judgement, no report composition, and no POST. The operator-facing run report SHALL state the closure reason (weekend, or the matching calendar entry name).

The determination MUST be based on verifiable rules, never on model memory or general knowledge: Saturday and Sunday SHALL always be treated as non-trading days; any other date SHALL be checked against the TWSE holiday schedule for the calendar year of the report date, `https://www.twse.com.tw/rwd/zh/holidaySchedule/holidaySchedule?response=json&date={YYYY}0101`, whose entries carry dates as `YYYY-MM-DD`. The response SHALL be used only when it is JSON, `stat` is `ok`, and `queryYear` equals the year of the report date; otherwise it SHALL count as a failed fetch.

Calendar entries MUST be classified before use: an entry whose name or description states the market is closed (「市場無交易」, 「放假」, 「補假」) marks a non-trading day; informational entries that mark trading days (「開始交易日」, 「最後交易日」) MUST NOT be treated as closures. A date with no matching closure entry on a weekday SHALL be treated as a trading day.

If the holiday schedule fetch fails on a weekday, the guide SHALL retry once; if it still fails, the guide SHALL proceed with the full run as if the date were a trading day and SHALL list the endpoint failure in the operator-facing run report. The weekend rule requires no endpoint and SHALL apply regardless of endpoint availability. The closure decision and gate mechanics SHALL NOT appear in report content, consistent with the existing rule that collection mechanics stay internal.

#### Scenario: Weekend run ends without publishing

- **WHEN** the guide runs on a Saturday or Sunday in the Asia/Taipei timezone
- **THEN** the run ends before collection, nothing is POSTed, and the run report states the weekend closure — without calling the holiday schedule endpoint

#### Scenario: Holiday matched in calendar ends the run

- **WHEN** the current Taipei date matches a holiday schedule entry whose name or description states the market is closed
- **THEN** the run ends before collection, nothing is POSTed, and the run report cites the entry name as the closure reason

#### Scenario: Informational calendar entry does not close the market

- **WHEN** the current Taipei date matches only an informational entry such as a first-or-last-trading-day notice
- **THEN** the date is treated as a trading day and the run proceeds normally

##### Example: entry classification

| Entry name | Classification |
| --- | --- |
| 市場無交易，僅辦理結算交割作業 | non-trading day |
| 農曆除夕及春節 (description contains 放假) | non-trading day |
| 國曆新年開始交易日 | trading day |
| 農曆春節前最後交易日 | trading day |

#### Scenario: Calendar endpoint failure on a weekday

- **WHEN** the holiday schedule endpoint fails twice (initial attempt plus one retry) on a weekday
- **THEN** the run proceeds as a trading day and the endpoint failure is listed in the operator-facing run report, not in report content

#### Scenario: Schedule covers a different year

- **WHEN** the holiday schedule response covers a year other than the year of the report date
- **THEN** the response counts as a failed fetch and is retried once, and the operator-facing run report lists the failure if the retry also fails

---

### Requirement: Chip reference data

The guide SHALL direct the agent to fetch previous trading day chip data (institutional investors' net buy/sell and margin trading balances) during collection, using four plain-HTTP requests: the TWSE daily institutional trading dataset rwd/zh/fund/T86 and the TWSE margin trading dataset rwd/zh/marginTrading/MI_MARGN on www.twse.com.tw, both called with the target date as a YYYYMMDD parameter and the all-stocks select type; the TPEx institutional daily trading dataset openapi/v1/tpex_3insti_daily_trading and the TPEx mainboard margin balance dataset openapi/v1/tpex_mainboard_margin_balance on www.tpex.org.tw. Requests to www.twse.com.tw SHALL follow the existing TWSE request throttling requirement as part of the same serial sequence; the TPEx host is outside that throttle.

The agent SHALL validate the trading date embedded in each response (ROC calendar format) against the expected previous trading day in Taipei time, and SHALL treat a response carrying an older date as a failed fetch rather than silently using stale chip data. The agent SHALL report, per source, how many records were returned and the embedded data date.

The guide SHALL require the agent to save each response to a file in the working directory and to read chip values only by querying those files for the symbols named in the report's stock_news entries, using file-query tools such as jq or grep. The agent SHALL NOT load a full-market chip response into the conversation context. Date validation and count reporting SHALL likewise be satisfied by querying the saved files.

When a chip source fails after one retry (TWSE retries under the throttling requirement's sixty-second rule), the agent SHALL proceed to judge and publish without that source's chip data, list the gap in its run report, and disclose nothing about the gap in report content, consistent with the source collection completeness gate's internal-disclosure rule.

#### Scenario: Chip data fetched and dated

- **WHEN** the agent fetches the four chip datasets before judgement on a normal trading morning
- **THEN** each response's embedded date matches the previous Taipei trading day and the agent reports record counts and the data date per source

#### Scenario: Stale date treated as failure

- **WHEN** the TPEx institutional response carries an embedded date older than the previous Taipei trading day after the retry
- **THEN** the agent treats that fetch as failed, composes TPEx-listed entries without institutional chip values, and lists the gap in its run report with nothing disclosed in report content

#### Scenario: TWSE chip requests join the throttle sequence

- **WHEN** the agent fetches the two www.twse.com.tw chip datasets in the same run as other TWSE requests
- **THEN** all TWSE requests run serially with at least five seconds between them and no TWSE fetches run in parallel

#### Scenario: Chip values queried from saved files by symbol

- **WHEN** the agent needs chip values for the stocks in stock_news
- **THEN** the agent queries the saved response files for those symbols only, and no full-market chip payload is read into the conversation context

---

### Requirement: Chip block composition

For every stock_news entry whose market's chip fetches succeeded, the guide SHALL direct the agent to fill the entry's chips block from the saved files of that stock's market (TWSE files for listed stocks, TPEx files for OTC stocks) as follows: date is the validated chip data date in YYYY-MM-DD; foreign_net is the sum of the foreign-investors-excluding-foreign-dealers net column and the foreign-dealers net column, in shares; trust_net and dealer_net are the investment trust and dealer net columns, in shares; total_net is taken directly from the source's three-institutional total column, in shares, not recomputed; margin_change and short_change are the current-day balance minus the previous-day balance from the margin dataset, in trading units (lots).

When a symbol is absent from a chip file (such as a newly listed stock or an instrument without margin trading), the agent SHALL omit the chips block or the affected fields rather than filling zeros or estimates. When a market's chip fetches failed, the agent SHALL omit the chips block for that market's entries entirely.

#### Scenario: Listed stock composed from TWSE files

- **WHEN** a listed stock appears in stock_news and both TWSE chip fetches succeeded with validated dates
- **THEN** its chips block carries the validated date, the summed foreign net, trust net, dealer net, the source's institutional total, and the margin and short balance changes computed as today minus previous day

##### Example: foreign net summation

- **GIVEN** T86 columns for a symbol: foreign-excluding-foreign-dealers net = 54,758,664 shares, foreign-dealers net = 0 shares
- **WHEN** the agent composes the chips block
- **THEN** foreign_net is 54758664

#### Scenario: Symbol absent from a chip file

- **WHEN** a stock_news symbol does not appear in the margin dataset
- **THEN** the entry's chips block omits margin_change and short_change instead of carrying zeros

#### Scenario: Failed market omits chips and still publishes

- **WHEN** both TWSE chip fetches fail after retry while TPEx fetches succeed
- **THEN** listed-stock entries carry no chips block, OTC entries carry theirs, the report is published, and the run report lists the TWSE chip gap

---

### Requirement: Chip citation discipline in judgement

Chip data SHALL serve as corroboration for judgements already grounded in news from the collection window, consistent with the stock-pass ranking criterion that treats fund-flow signals as corroboration only. The guide SHALL forbid creating calls or stock_news entries from chip movement alone without supporting news. When report content cites a chip figure, the citation MUST state the chip data date. Entries whose chips block is omitted SHALL be judged from news and price context alone with no placeholder language about missing chip data.

#### Scenario: No call from chip movement alone

- **WHEN** a stock shows heavy institutional net buying but no news about it exists in the collection window
- **THEN** no calls or stock_news entry is created for that stock

#### Scenario: Chip citation carries its date

- **WHEN** a stock_news summary cites institutional net buying to corroborate a bullish call
- **THEN** the cited figure states the chip data date

---

### Requirement: Conference announcement detection

The guide SHALL direct the agent, after the five collection batches complete, to scan the TWSE material-information dataset opendata/t187ap04_L and the TPEx dataset openapi/v1/mopsfin_t187ap04_O already fetched in batch 2 for entries whose 符合條款 field is 第12款, and to parse from each entry's 說明 text the conference date (the value after 1.召開法人說明會之日期：, ROC calendar converted to YYYY-MM-DD), the time (after 2.召開法人說明會之時間：, normalised to HH:MM or empty), the venue (after 3.召開法人說明會之地點：), and the summary message (after 4.法人說明會擇要訊息：). The agent SHALL report how many 第12款 entries were found per market. Conference detection SHALL NOT be restricted to the news collection time window when an announced conference remains in the future.

The guide SHALL classify as invited an entry whose subject, summary, or official calendar other-notes explicitly states that the company was invited to a broker-hosted conference or explicitly states that a broker hosts that conference. The words 參加, 論壇, Summit, and Conference alone, or a broker name appearing only in the venue, SHALL NOT suffice to classify a conference as invited. When the evidence is ambiguous or contradictory, the agent SHALL inspect the original official announcement; if classification remains unresolved, it SHALL report the entry as unresolved and SHALL NOT register it. Date ranges SHALL NOT be registered as single-date conferences. Only confirmed company-held conferences whose date is on or after the current Taipei date SHALL be registered. The agent SHALL query GET /api/conferences first and SHALL NOT re-post a brief for a (symbol, held_on) pair already listed in upcoming unless the parsed date, time, or venue differs from the stored values.

#### Scenario: Company-held conference registered

- **WHEN** a 第12款 entry for 1314 reads 說明本公司2026年第二季財務暨營運概況 with date 115/09/16 and no invitation evidence
- **THEN** the agent classifies it as company-held and proceeds to compose and post a brief for (1314, 2026-09-16) if that date has not passed in Taipei

#### Scenario: Invited forum skipped

- **WHEN** a 第12款 entry reads 本公司受邀參加瑞銀證券舉辦之投資論壇
- **THEN** the agent classifies it as an invited appearance, registers nothing, and counts it in the run report

##### Example: classification table

| Subject or summary | Date field | Classification |
|--------------------|------------|----------------|
| 說明本公司2026年第二季財務暨營運概況 | 115/09/16 | company-held if not past, register |
| 本公司受邀參加群益證券舉辦之法人說明會 | 115/09/11 | invited, skip |
| 公告本公司將於115年09月11日舉行法人說明會 | 115/09/11 | company-held if not past, register |
| 本公司舉辦第三季線上法說會，參加方式見官網 | 115/10/12 | company-held, register |
| 德信綜合證券舉辦之法人說明會 | 115/09/29 | broker-hosted, skip |
| 2026/9/11受邀參加CLSA; 2026/9/16受邀參加KeyBanc | 115/09/11 ~ 115/10/13 | invited and range, skip |

#### Scenario: Already registered conference not re-posted

- **WHEN** GET /api/conferences lists (2330, 2026-10-16) in upcoming with the same date, time, and venue as the parsed entry
- **THEN** the agent posts nothing for that pair

#### Scenario: Ambiguous organizer reported

- **WHEN** a conference lists a broker only as venue and neither the subject, summary, nor other-notes names its organizer
- **THEN** the agent checks the original official announcement and, if organizer evidence is still absent, reports the entry as unresolved without registering it

---

### Requirement: Conference fundamentals reference data

For every conference to be registered, the guide SHALL direct the agent to fetch, during collection, the monthly revenue datasets (TWSE opendata/t187ap05_L, TPEx openapi/v1/mopsfin_t187ap05_O) and the latest quarterly income statement datasets (TWSE opendata/t187ap06_L_ci and its industry variants basi, fh, ins, bd, mim; TPEx openapi/v1/mopsfin_t187ap06_O_ci and the same variants), save each response to a file in the working directory, and read only the rows for the conference symbols with file-query tools, never loading a full-market response into the conversation context. TWSE requests SHALL join the existing TWSE throttling sequence. The agent SHALL read the revenue row's 資料年月, 當月營收, 上月營收, 去年當月營收, 當月累計營收, 去年累計營收 and the income statement row's 年度, 季別, 營業收入, 營業利益（損失）, 本期淨利（淨損）, 基本每股盈餘（元）, and fill the brief's fundamentals object from them, converting ROC year-month to YYYY-MM and labelling the quarter as cumulative (for example 2026Q2 累計) because the dataset reports year-to-date figures.

The guide SHALL state that the income statement dataset carries only the latest cumulative quarter, so a comparison against the prior quarter or the prior year's quarter SHALL be written only when a fetched news article or announcement in the run states those figures, cited in sources; otherwise the quarter comparison sentence SHALL be omitted. The monthly revenue comparisons (month-over-month, year-over-year, year-to-date) SHALL always be stated with direction (變好 or 變壞) in summary_md when the revenue row exists. A symbol absent from a dataset SHALL leave the corresponding fundamentals object omitted with no placeholder, and the omission SHALL be listed in the run report.

#### Scenario: Fundamentals filled from saved files

- **WHEN** the agent registers (1101, 2026-09-20) and the saved revenue file carries 資料年月 11507 with 當月營收 13744103, 去年當月營收 13535929
- **THEN** the brief's fundamentals.revenue has month 2026-07, current 13744103, last_year_month 13535929, and summary_md states the year-over-year direction as 變好

#### Scenario: Quarter comparison only from cited sources

- **WHEN** no fetched article states the prior-year quarter EPS for the conference company
- **THEN** summary_md carries the latest cumulative quarter figures with their label and no prior-year quarter comparison sentence

#### Scenario: Symbol missing from dataset

- **WHEN** the conference symbol has no row in the income statement files
- **THEN** fundamentals.quarter is omitted, the revenue object is still filled if present, and the gap is listed in the run report

---

### Requirement: Pre-conference brief composition

The guide SHALL embed the full conference brief JSON schema with a filled example and SHALL direct the agent to compose one brief per registered conference and POST it to /api/conference with the Bearer key. The brief's prediction SHALL be bull, bear, or none, judged from the fundamentals direction, the collected news window for that symbol, and chip data as corroboration only; when the agent cannot support a direction from fetched material, prediction SHALL be none and summary_md SHALL open with why no direction is given. summary_md SHALL open with the judgement, then state each revenue comparison with direction, the latest quarter figures with their label, and the news basis with the same citation discipline as stock_news entries (no memory-sourced numbers, every figure dated and sourced). watch_md SHALL list one to three concrete items the conference is expected to clarify. chips SHALL follow the chip block composition rules by market. The agent SHALL confirm a 200 response per posted brief and record every POST outcome in the run report.

The guide SHALL state that a conference brief is independent of the same-day report's calls: a symbol is permitted to carry a short-term call in the report and a different conference prediction, and the brief SHALL name the horizon difference when both exist.

#### Scenario: Brief posted with direction

- **WHEN** revenue comparisons are all positive and the news window carries a dated order announcement for the company
- **THEN** the agent posts a brief with prediction bull, summary_md opening with the judgement and citing the revenue month and the article, and receives 200

#### Scenario: No direction when material is thin

- **WHEN** the company has no news in the window and its revenue row is missing
- **THEN** the agent posts a brief with prediction none whose summary_md opens with the reason no direction is given

---

### Requirement: Conference settlement after the event

The guide SHALL direct the agent, on every run, to take the pending_settlement array from GET /api/conferences and, for each entry whose held_on is at least one trading day before the previous Taipei trading day, fetch that stock's daily trading history: for twse the endpoint rwd/zh/afterTrading/STOCK_DAY on www.twse.com.tw with date set to the first day of the month containing held_on and stockNo set to the symbol (joining the TWSE throttling sequence), and for tpex the endpoint www/zh-tw/afterTrading/tradingStock on www.tpex.org.tw with code set to the symbol and date set to the first day of that month; when the day after held_on falls in the next month the agent SHALL fetch that month too. The agent SHALL take pre_close as the closing price of the last trading day strictly before held_on and post_close as the closing price of the first trading day strictly after held_on, both with their dates, and POST them to /api/conference/settle. When the post-conference trading day is not yet present in the response, the entry SHALL be left pending and reported. The agent SHALL record each settlement response and outcome in the run report and SHALL NOT mention settlement mechanics in report content.

#### Scenario: Settlement posted two trading days after the conference

- **WHEN** a conference was held on 2026-10-16 (Friday), today is 2026-10-20 (Tuesday), and the history carries closes for 2026-10-15 and 2026-10-19
- **THEN** the agent posts pre_close from 2026-10-15 and post_close from 2026-10-19 and records the returned outcome

#### Scenario: Post-conference close not yet available

- **WHEN** a conference was held yesterday and the history ends on the conference date
- **THEN** the agent posts no settlement, leaves the entry pending, and lists it in the run report

##### Example: close selection across a month boundary

| held_on | Trading days around it | pre_close_date | post_close_date | Months fetched |
|---------|------------------------|----------------|-----------------|----------------|
| 2026-10-16 | 10-15, 10-16, 10-19 | 2026-10-15 | 2026-10-19 | 2026-10 |
| 2026-09-30 | 09-29, 09-30, 10-01 | 2026-09-29 | 2026-10-01 | 2026-09 and 2026-10 |

---

### Requirement: Official conference calendar reconciliation

On every trading-day run, the guide SHALL direct the agent to fetch the official MOPS 法人說明會一覽表 for listed and OTC companies for the current Taipei month and the next month. It SHALL submit the form fields step=1, firstin=1, off=1, TYPEK=sii or otc, ROC year, two-digit month, and empty co_id to the official ajax_t100sb02_1 endpoint. It SHALL parse the myTable rows and compare future single-date rows against GET /api/conferences by market, symbol, and date, deduplicating repeated official rows for the same key. Confirmed company-held rows missing from upcoming SHALL enter the existing brief composition and POST flow even when their announcements are older than the news window or absent from the fetched major-information datasets. The agent SHALL report row counts for each of the four requests, missing confirmed company-held entries, invited entries, unresolved entries, and each fetch or parse failure. A failed request or missing table SHALL NOT be interpreted as zero scheduled conferences.

#### Scenario: Older announcement recovered from calendar

- **WHEN** the OTC calendar contains 星亞 (7753) for 115/10/14 with summary 本公司舉辦財務業務概況座談會, the run's major-information data contains the same 第12款 announcement, and upcoming lacks (7753, 2026-10-14)
- **THEN** the agent treats the entry as company-held and composes a brief for the existing POST /api/conference flow regardless of the announcement's age

#### Scenario: Wording about attendance does not exclude self-held meeting

- **WHEN** the listed calendar contains 南亞科 (2408) for 115/10/12 with summary 2026年第3季營運狀況說明 and 參加方式：請參見官網
- **THEN** the agent does not classify the entry as invited merely because 參加方式 appears

#### Scenario: Broker invitation stays excluded

- **WHEN** a calendar row's other-notes state 本公司受邀參加永豐證券法人說明會
- **THEN** the agent excludes that row from the brief flow even if its summary only says 本公司營運及財務業務狀況說明

#### Scenario: Calendar request fails

- **WHEN** one of the four calendar responses fails or lacks myTable while the other three can be parsed
- **THEN** the agent processes the three valid responses, reports the failed market and month, and does not report reconciliation as complete

---

### Requirement: Evidence-based daily market outlook

The daily workflow SHALL include a `market_outlook` object with `direction` and nonblank `summary_md` in every new report. It SHALL omit `trajectory_md` and `trajectory_chart` from new reports and SHALL NOT forecast intraday continuation, reversals, three-phase paths, or turn times. It SHALL assess the opening tendency and closing direction independently from verified pre-report evidence. It SHALL express a supported opening tendency in `summary_md` relative to the preceding TAIEX close, without treating night futures as the opening price. When opening evidence is insufficient, it SHALL briefly state that the opening tendency is uncertain without discarding a supported closing judgment. The `direction` field SHALL describe the report-date TAIEX close relative to the preceding trading-day close: `up` or `down`. Every report SHALL give one of the two, and weak closing evidence SHALL be expressed as lower confidence in the 收盤： item. The summary SHALL explain the basis, material countervailing signals, and decisive observable conditions without repetitive statements that the intraday path cannot be judged.

Before composing the outlook, the workflow SHALL check the latest completed U.S. trading session available before generation, including dated Nasdaq Composite and SOX performance, and record sources and session dates. It SHALL obtain the completed TAIFEX TX night session attributed to the report trading date and compare its close with the preceding trading date's regular-session settlement price for the same contract, stating the change in the report against that settlement price and never against the regular close. It SHALL use valid TX data as opening evidence and explain material agreement or divergence with U.S. markets and Taiwan-specific news, prior-trading-day chip data, index-significant stocks, and relevant conference information when available. It SHALL derive the closing direction as stated in the daily closing direction requirement. It SHALL NOT fabricate point targets, probabilities, live observations, or evidence. Missing or unusable TX data SHALL be retried once; the workflow SHALL continue with other verified inputs and record the failure only in the operator report. Existing stored reports and API support for legacy trajectory fields SHALL remain unchanged.

#### Scenario: Opening and closing supported

- **WHEN** verified evidence supports a higher opening and a bullish close
- **THEN** the workflow emits `direction: "up"`, explains both independent judgments in `summary_md`, and omits both trajectory fields

#### Scenario: Opening supported without closing support

- **WHEN** TX supports a lower opening and the closing evidence is weak
- **THEN** the workflow emits `direction: "down"`, states lower confidence in the close and what could reverse it in `summary_md`, and omits both trajectory fields

#### Scenario: Closing supported without opening support

- **WHEN** evidence supports a bearish close but cannot support an opening tendency
- **THEN** the workflow emits `direction: "down"`, explains the closing basis and opening uncertainty in `summary_md`, and omits both trajectory fields

#### Scenario: Conflicting signals

- **WHEN** opposing signals leave both the opening tendency and the close in doubt
- **THEN** the workflow emits the direction given by the daily closing direction requirement, explains the conflict, the lower confidence and the decisive observation in `summary_md`, and omits both trajectory fields without an intraday-path disclaimer

#### Scenario: U.S. semiconductor signal diverges

- **WHEN** the latest completed U.S. session shows SOX and Nasdaq moving in opposite directions, or SOX conflicts with verified Taiwan-specific signals
- **THEN** the workflow checks the session dates, explains the conflicting evidence and its weighting in `summary_md`, and does not infer intraday turns from the U.S. indices

#### Scenario: U.S. market data are missing or stale

- **WHEN** a U.S. index has no verifiable close and date for the latest completed session
- **THEN** the workflow treats that index as unavailable, does not describe an older close as last night's performance, and bases the outlook on the remaining verified evidence

#### Scenario: TX night evidence is weak for the close

- **WHEN** a verified TX night result has a nonzero change but its night strength is below 0.5
- **THEN** the workflow uses it for the opening tendency, gives the same closing direction, and states lower confidence in the close

#### Scenario: TX night evidence conflicts with other evidence

- **WHEN** the verified TX night direction conflicts materially with SOX, Nasdaq, or Taiwan-specific evidence
- **THEN** the workflow explains the divergence and its weighting in `summary_md`, uses conditional opening language in `summary_md`, and omits both trajectory fields

#### Scenario: TX night source is missing or stale

- **WHEN** TAIFEX data for the report-attributed night session are absent, unavailable before composition, or fail date and contract validation after one retry
- **THEN** the workflow omits TX as evidence, completes the report using other verified inputs, and records the TX failure only in the operator report

---

### Requirement: Closing direction given every trading day

`direction` SHALL be `up` or `down` in every new report and SHALL follow the TX night session. When the night session is flat or unavailable after one retry, it SHALL follow the TSMC ADR's latest completed session, then the SOX, and otherwise be `up`. Other evidence SHALL explain risks and confidence and SHALL NOT reverse the direction.

#### Scenario: Weak night signal

- **WHEN** the night session falls 0.95% and the 20-day volatility is 2.52%
- **THEN** `direction` is `down` and the 收盤： item states lower confidence and what could make the close reverse

#### Scenario: Night session unavailable

- **WHEN** the night session cannot be verified and the TSMC ADR rose in its latest completed session
- **THEN** `direction` is `up` with lower confidence

### Requirement: Night strength sets the stated confidence

The guide SHALL define night strength as the absolute TX night change in percent divided by the population standard deviation of the last 20 daily TAIEX close-to-close changes before the report date. At 0.5 or more the closing view SHALL be stated with higher confidence; below 0.5, or when it cannot be computed, with lower confidence. Material news after the night close SHALL lower the confidence. The ratio and historical frequencies SHALL NOT appear in the report.

#### Scenario: Strong night signal

- **WHEN** the night session falls 1.84% and the 20-day volatility is 2.52%
- **THEN** night strength is 0.73, `direction` is `down`, and the closing view is stated with higher confidence

#### Scenario: Material news after a strong night session

- **WHEN** night strength is 0.8 upward and a material negative event is reported after the night close
- **THEN** `direction` stays `up`, the confidence is lowered, and the event appears in 要小心：

### Requirement: Overnight evidence counted once

U.S. indices, the TSMC ADR and the TX night session SHALL count as one reason. Profit-taking after a large gain SHALL NOT be used as a reason for a lower close.

#### Scenario: Same overnight news in three markets

- **WHEN** the SOX, the TSMC ADR and the night session all fell overnight
- **THEN** the report presents them as one reason

### Requirement: Closing view refreshed before the cash open

The guide SHALL define a separate run after the TX day session opens at 08:45 Taipei time that compares the opening price with the preceding regular-session settlement and sets `direction` to `up` when it is higher and `down` when it is lower. The run SHALL NOT collect news and SHALL NOT publish after 08:58.

#### Scenario: Futures open against the morning view

- **WHEN** the morning report says `down` and the TX day session opens above the settlement price
- **THEN** the run sets `direction` to `up`, says the view differs from the morning, and aligns the headline, overview and watch list

#### Scenario: Quote unavailable

- **WHEN** the day-session quote cannot be verified after one retry, or the morning report does not exist by 08:54
- **THEN** the run publishes nothing and records the reason in the run report

### Requirement: Refresh leaves other content unchanged

The refresh SHALL change only `market_outlook` and `generated_at`, plus `headline`, `overview_md` and `watch_md` when the direction changes, and SHALL verify this before publishing. A morning run SHALL NOT overwrite a refreshed report, and the next news window SHALL start no later than 07:30 on the previous report's date.

#### Scenario: Same direction as the morning

- **WHEN** the refresh keeps the direction
- **THEN** only `market_outlook` and `generated_at` differ from the morning report

#### Scenario: Next day's news window

- **WHEN** the previous report's `generated_at` is 08:50
- **THEN** the next morning collects news from 07:30 of that date

### Requirement: Previous market view checked against the outcome

While reading past reports, the guide SHALL direct the workflow to compare the previous trading day's opening view and `direction` with the actual TAIEX open and close. On a mismatch it SHALL record in the run report whether the opening was wrong or the session reversed, which stated reason failed, and whether the actual cause had been mentioned. The check SHALL NOT appear in the published report, and one miss SHALL NOT change the rules or reverse today's direction.

#### Scenario: Close went the other way

- **WHEN** the previous report said lower open and lower close, and the index opened lower and closed higher
- **THEN** the run report records an intraday reversal and the reason that failed, and the published report does not mention the review

---

### Requirement: Politics and policy pass

The guide SHALL add a third judgement pass, after the industry and stock passes, that fills the report's politics array. It SHALL cover actions and statements by governments, politicians, legislatures and regulators that may move Taiwan stocks, and SHALL route central-bank decisions and economic data to overview_md. It SHALL rank events by enacted action over scheduled decision over statement over rumor, then by Taiwan exposure, timing and factual tier, using rank only for order and depth.

#### Scenario: Hearing becomes a politics event

- **WHEN** the window contains reports that a chipmaker's chief executive told a U.S. Senate hearing that its chips may have been smuggled
- **THEN** the report carries a politics event for the hearing, ranked below any enacted control in the same window

---

### Requirement: Politics event content

The guide SHALL require each politics event to state in summary_md whether it is an action taken or only a statement and its next decision point, to list possibly affected Taiwan industries or stocks with names and Taiwan symbols in impact_md in conditional language, and to cite at least one source fetched in the run. It SHALL require politics in every new report, as an empty list when no event qualifies.

#### Scenario: Statement without new controls

- **WHEN** a politics event covers a hearing statement with no new rule
- **THEN** summary_md marks it as a statement and impact_md names possibly affected Taiwan suppliers in conditional language

#### Scenario: Quiet day

- **WHEN** no political or policy event in the window could affect Taiwan stocks
- **THEN** the report carries politics as an empty list

---

### Requirement: Politics evidence boundary

The guide SHALL NOT let a stock named in impact_md enter calls or stock_news without the stock pass's own Taiwan-source evidence. It SHALL register multi-day political events through the seen-events endpoint with a key 政治|事件簡稱|起始日 and SHALL direct later reports to describe only new developments of a registered event.

#### Scenario: Named stock without Taiwan-source news

- **WHEN** impact_md names a Taiwan stock that has no Taiwan-source news in the window
- **THEN** no calls or stock_news entry is created for that stock

#### Scenario: Hearing continues the next day

- **WHEN** a hearing registered yesterday continues today
- **THEN** the politics event describes today's new testimony without announcing the hearing as new

---

### Requirement: Political events weighed in the market outlook

When politics is not empty, the guide SHALL require market_outlook.summary_md to state whether the political events support, offset, or do not affect the opening and closing judgements, and why. When a major event points against the U.S. or TX night session, the summary SHALL explain why the judgement holds or changes. It SHALL cite only politics and verified news and SHALL NOT predict unannounced policy outcomes.

#### Scenario: Policy risk against a strong U.S. session

- **WHEN** SOX rose sharply overnight while politics carries a hearing that raises export-control risk for Taiwan suppliers
- **THEN** summary_md weighs the hearing against the U.S. session and explains the resulting opening and closing judgements

#### Scenario: Event judged not to affect today

- **WHEN** politics carries a draft rule whose comment period has not begun
- **THEN** summary_md states that the draft does not change today's judgement and gives the reason

---

### Requirement: Headline-only foreign leads

The guide SHALL treat the NYT RSS feeds and the AP Google News search feed as leads only, because their article pages refuse automated fetches. A lead SHALL NOT by itself support a politics event, overview_md, or the market outlook, and SHALL NOT appear in sources. The guide SHALL direct the agent to find a full-text report of the same event among the run's other sources and cite that report, and otherwise to leave the event out and note the unmatched lead in the run report.

#### Scenario: Lead matched by a full-text source

- **WHEN** an AP headline reports a Senate hearing and a BBC article in the same run covers it in full
- **THEN** the politics event is written from and cites the BBC article, and the AP headline is not cited

#### Scenario: Lead without a full-text source

- **WHEN** a NYT headline reports a policy move that no fetched full-text source covers
- **THEN** the report does not mention the move and the run report lists the unmatched lead

### Requirement: No private information in published reports

The guide SHALL state that every field of the daily report and of each pre-conference brief is published on the public site, and SHALL forbid writing any person's private information into them, such as holdings, inventory, cost basis, trades, accounts, brokers, capital or investment plans. Such information SHALL NOT influence stock selection, calls or the market outlook, and the report SHALL NOT be written to the positions of "I", "we" or "you". The pre-POST checklist SHALL include this check.

#### Scenario: Private holdings visible in the run environment

- **WHEN** the agent producing the report can read a file listing someone's holdings
- **THEN** the published report mentions none of them as holdings, and the calls rest only on the public news and market data the guide names

#### Scenario: Checklist covers private information

- **WHEN** the agent runs the pre-POST checklist
- **THEN** one item confirms the report and briefs contain no private information and no first- or second-person position wording

### Requirement: Plain-language reader text

The guide SHALL require every reader-facing text field to lead with the conclusion, keep one point per sentence, break three or more points into a list, explain unavoidable jargon in plain words on first use, and keep figures with a comparison only when the comparison comes from data fetched this run. Shortening SHALL remove filler, repetition and promotional wording only; events, figures, dates, conditions, countervailing signals and sources SHALL NOT be dropped. The guide SHALL show an illustrative before-and-after rewrite.

#### Scenario: Dense paragraph rewritten

- **WHEN** a draft summary strings an opening view, a closing view and a risk into one long sentence with unexplained jargon
- **THEN** the published text splits them into separate short points, explains the jargon in brackets, and keeps every figure and condition of the draft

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

### Requirement: Market figures name their market and trading date

The guide SHALL require every reader-facing field to name the market and the actual trading date the first time it states a market figure, covering index and stock closes, turnover, institutional net buying, margin balances, U.S. indices and ADRs, and SHALL require it again in each `market_outlook.summary_md` item. The words 昨天 and 昨晚 SHALL be allowed only when the data date is the calendar day before the report date. Normal previous-trading-day data SHALL NOT be described as old, stale or missing.

#### Scenario: Ordinary trading day

- **WHEN** the 2026-12-24 report states the 2026-12-23 turnover
- **THEN** the text names 台股 and 12/23 beside the figure

#### Scenario: First report after a holiday

- **WHEN** the 2026-12-28 report states figures from 2026-12-24 because the market was closed on 2026-12-25
- **THEN** the text gives 12/24 as the last trading day before the closure, does not call it 昨天, and does not call the figures old

#### Scenario: Night session that ended before the closure

- **WHEN** the night session attributed to 2026-12-28 closed on the morning of 2026-12-25
- **THEN** the text states that closing date and that news during the closure is not reflected in it

### Requirement: Reader-facing evidence limits

The guide SHALL separate collection status, which stays in the run report, from limits that change a conclusion, which readers must see. When missing evidence would change a direction or its confidence, the report SHALL state in one short sentence beside that judgement what cannot be judged and what to watch, without saying why the data is missing, and SHALL use `none` for a stock or conference direction it cannot support. The closing direction of the index SHALL always be given, with lower confidence stated. When missing data would not change the judgement, the report SHALL omit it with no placeholder, zero or explanation and SHALL keep the direction.

#### Scenario: Non-critical data missing

- **WHEN** one stock's chip data is unavailable and its news still supports the call
- **THEN** the entry keeps its call, omits the chip figures, and says nothing about the gap

#### Scenario: Closing evidence insufficient

- **WHEN** the evidence for the index close is weak
- **THEN** `direction` is still `up` or `down`, and the 收盤： item states lower confidence and names the condition to watch, with no mention of a source failure
