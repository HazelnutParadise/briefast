## MODIFIED Requirements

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

### Requirement: Two-pass ranked judgement

The guide SHALL split judgement into passes run in order: an industry pass using the industry analyst perspective, then a stock pass using the equity analyst perspective, then the politics and policy pass defined in its own requirement. Before writing in each pass, the guide SHALL require the agent to rank the window's news by importance using that pass's criteria, compared in listed order. Industry-pass criteria: (1) supply-demand or price shifts that already happened, (2) policy or regulatory measures about to take binding effect, (3) breadth of impact across the chain, (4) durability of the shift, (5) certainty of the information. Stock-pass criteria: (1) quantifiable earnings impact already visible, (2) factual tier — company disclosure above company outlook above analyst views above supply-chain chatter above rumor, (3) how soon the impact shows up in results, (4) irreversible change in competitive position, (5) fund-flow signals as corroboration only. The ranking SHALL govern only which events lead a section, how much depth each item receives, and ordering within summaries; the guide SHALL forbid using the ranking to cap or exclude items from the report, and the no-quota rule SHALL remain in force.

#### Scenario: Ranking shapes emphasis not inclusion

- **WHEN** the industry pass ranks a confirmed contract-price increase above an unconfirmed capacity rumor
- **THEN** the price increase leads its section with more depth while the rumor still appears with appropriate hedging, and neither is dropped because of rank

#### Scenario: Same news ranked differently per pass

- **WHEN** a policy announcement ranks high in the industry pass but has no quantifiable earnings impact for a specific stock
- **THEN** the industry section leads with it while the stock pass gives it lower emphasis in the affected entries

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

### Requirement: Foreign wire scope and cross-language deduplication

The guide SHALL restrict foreign wire content (batch five) to overview_md, to background context inside industry event summaries, to politics events, and to evidence for the market outlook, and SHALL NOT allow foreign wire items to create or support calls or stock_news entries. Because POST /api/seen/similar compares article bodies within one language and cannot match a Chinese article against an English article covering the same event, the guide SHALL direct the agent to deduplicate foreign wire items by event against the Taiwanese sources collected in the same run: a foreign wire item whose event is already covered by a Taiwanese source SHALL be judged as not reported, recorded via POST /api/seen/record with decision skipped, and the Taiwanese version SHALL be the one used. Only foreign wire items covering events absent from the Taiwanese sources SHALL feed report content.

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

---

### Requirement: Headline-only foreign leads

The guide SHALL treat the NYT RSS feeds and the AP Google News search feed as leads only, because their article pages refuse automated fetches. A lead SHALL NOT by itself support a politics event, overview_md, or the market outlook, and SHALL NOT appear in sources. The guide SHALL direct the agent to find a full-text report of the same event among the run's other sources and cite that report, and otherwise to leave the event out and note the unmatched lead in the run report.

#### Scenario: Lead matched by a full-text source

- **WHEN** an AP headline reports a Senate hearing and a BBC article in the same run covers it in full
- **THEN** the politics event is written from and cites the BBC article, and the AP headline is not cited

#### Scenario: Lead without a full-text source

- **WHEN** a NYT headline reports a policy move that no fetched full-text source covers
- **THEN** the report does not mention the move and the run report lists the unmatched lead
