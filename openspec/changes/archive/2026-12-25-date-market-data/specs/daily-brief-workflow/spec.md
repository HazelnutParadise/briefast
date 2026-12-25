## MODIFIED Requirements

### Requirement: Source collection completeness gate

The guide SHALL require the agent to record the success or failure of every configured news source during collection and to retry each failed source once. A source that remains unreachable after the retry SHALL NOT stop publication; the guide SHALL direct the agent to publish from what it did collect and to list every missing source in its run report, including the primary source when it is among the failures. Collection mechanics SHALL stay internal: the guide SHALL forbid naming the source roster, the batch structure, or any source outage inside report content such as overview_md or any summary field, so the published report never discloses coverage gaps or how collection works. A limit that changes a conclusion is not a collection detail and SHALL be stated to the reader as the "Reader-facing evidence limits" requirement describes. Per-article citations in the sources field are unaffected. The guide SHALL NOT treat a source that returned successfully with no articles in the window as a failure.

#### Scenario: Primary source failure stays internal

- **WHEN** cnyes remains unreachable after one retry
- **THEN** the agent composes the report from the remaining sources, names the outage only in its run report, and the published report contains no mention of the missing source or of thinner coverage

#### Scenario: Secondary source failure disclosed internally

- **WHEN** two secondary sources remain unreachable after one retry and cnyes succeeded
- **THEN** the agent publishes the report and lists both missing sources in its run report, with nothing about them in report content

## ADDED Requirements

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

The guide SHALL separate collection status, which stays in the run report, from limits that change a conclusion, which readers must see. When missing evidence would change a direction or its confidence, the report SHALL state in one short sentence beside that judgement what cannot be judged and what to watch, without saying why the data is missing, and SHALL use `uncertain` or `none` for a direction it cannot support. When missing data would not change the judgement, the report SHALL omit it with no placeholder, zero or explanation and SHALL keep the direction.

#### Scenario: Non-critical data missing

- **WHEN** one stock's chip data is unavailable and its news still supports the call
- **THEN** the entry keeps its call, omits the chip figures, and says nothing about the gap

#### Scenario: Closing evidence insufficient

- **WHEN** the evidence cannot support a closing direction for the index
- **THEN** `direction` is `uncertain` and the 收盤： item says the closing direction is not judged for now and names the condition to watch, with no mention of a source failure
