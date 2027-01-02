## MODIFIED Requirements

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

### Requirement: Reader-facing evidence limits

The guide SHALL separate collection status, which stays in the run report, from limits that change a conclusion, which readers must see. When missing evidence would change a direction or its confidence, the report SHALL state in one short sentence beside that judgement what cannot be judged and what to watch, without saying why the data is missing, and SHALL use `none` for a stock or conference direction it cannot support. The closing direction of the index SHALL always be given, with lower confidence stated. When missing data would not change the judgement, the report SHALL omit it with no placeholder, zero or explanation and SHALL keep the direction.

#### Scenario: Non-critical data missing

- **WHEN** one stock's chip data is unavailable and its news still supports the call
- **THEN** the entry keeps its call, omits the chip figures, and says nothing about the gap

#### Scenario: Closing evidence insufficient

- **WHEN** the evidence for the index close is weak
- **THEN** `direction` is still `up` or `down`, and the 收盤： item states lower confidence and names the condition to watch, with no mention of a source failure

## ADDED Requirements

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
