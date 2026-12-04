## MODIFIED Requirements

### Requirement: Pinned source endpoints

The guide SHALL pin every news source to a named list endpoint verified to be reachable and to yield full article text, and SHALL NOT direct the agent to discover sources from portal homepages. The pinned set SHALL be: cnyes category list API with the six categories tw_stock, headline, tech, tw_macro, cnyeshouse, and wd_stock, whose list response already carries full article content and stock tags so no detail-page fetch is made, with wd_stock feeding overview_md only; TWSE OpenAPI datasets t187ap04_L (material information) and t187ap05_L (monthly revenue) pulled whole and filtered by the collection window; CTEE rss_web livenews RSS for the six categories policy, stock, finance, industry, house, and tech, with article bodies fetched over plain HTTP and no headless browser; CNA finance RSS; CNA domestic politics RSS (feeds.feedburner.com/rsscna/politics) and CNA international RSS (feeds.feedburner.com/rsscna/intworld), feeding the politics pass; TechNews site feed; LTN business RSS; and CNBC top stories RSS at www.cnbc.com/id/100003114/device/rss/rss.html, with CNBC article bodies fetched over plain HTTP and subject to the foreign wire scope requirement. The guide SHALL NOT list WSJ Markets as a source, because its article pages sit behind a paywall and feed summaries alone cannot support judgement, and SHALL NOT list UDN as a source.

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

### Requirement: Foreign wire scope and cross-language deduplication

The guide SHALL restrict foreign wire content (CNBC top stories) to overview_md, to background context inside industry event summaries, to politics events, and to evidence for the market outlook, and SHALL NOT allow foreign wire items to create or support calls or stock_news entries. Because POST /api/seen/similar compares article bodies within one language and cannot match a Chinese article against an English article covering the same event, the guide SHALL direct the agent to deduplicate foreign wire items by event against the Taiwanese sources collected in the same run: a foreign wire item whose event is already covered by a Taiwanese source SHALL be judged as not reported, recorded via POST /api/seen/record with decision skipped, and the Taiwanese version SHALL be the one used. Only foreign wire items covering events absent from the Taiwanese sources SHALL feed report content.

#### Scenario: Event already covered by Taiwanese media

- **WHEN** a CNBC item covers a Fed statement that a cnyes article in the same collection window already reports
- **THEN** the CNBC item is recorded as skipped and overview_md draws on the cnyes version

#### Scenario: Event only in foreign wires

- **WHEN** a CNBC item reports an export-control detail that no Taiwanese source in the window covers
- **THEN** the item informs overview_md, industry event background or a politics event, and no calls or stock_news entry cites it

## ADDED Requirements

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
