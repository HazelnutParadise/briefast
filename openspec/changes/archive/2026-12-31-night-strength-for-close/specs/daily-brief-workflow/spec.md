## MODIFIED Requirements

### Requirement: Evidence-based daily market outlook

The daily workflow SHALL include a `market_outlook` object with `direction` and nonblank `summary_md` in every new report. It SHALL omit `trajectory_md` and `trajectory_chart` from new reports and SHALL NOT forecast intraday continuation, reversals, three-phase paths, or turn times. It SHALL assess the opening tendency and closing direction independently from verified pre-report evidence. It SHALL express a supported opening tendency in `summary_md` relative to the preceding TAIEX close, without treating night futures as the opening price. When opening evidence is insufficient, it SHALL briefly state that the opening tendency is uncertain without discarding a supported closing judgment. The `direction` field SHALL describe the report-date TAIEX close relative to the preceding trading-day close: `up`, `down`, `range` (a small close-to-close move expected for a stated reason), or `uncertain`. When closing evidence is insufficient it SHALL choose `uncertain`, while retaining any supported opening judgment. The summary SHALL explain the basis, material countervailing signals, and decisive observable conditions without repetitive statements that the intraday path cannot be judged.

Before composing the outlook, the workflow SHALL check the latest completed U.S. trading session available before generation, including dated Nasdaq Composite and SOX performance, and record sources and session dates. It SHALL obtain the completed TAIFEX TX night session attributed to the report trading date and compare its close with the preceding trading date's regular-session settlement price for the same contract, stating the change in the report against that settlement price and never against the regular close. It SHALL use valid TX data as opening evidence and explain material agreement or divergence with U.S. markets and Taiwan-specific news, prior-trading-day chip data, index-significant stocks, and relevant conference information when available. It SHALL derive the closing direction as stated in the night-strength requirement. It SHALL NOT fabricate point targets, probabilities, live observations, or evidence. Missing or unusable TX data SHALL be retried once; the workflow SHALL continue with other verified inputs and record the failure only in the operator report. Existing stored reports and API support for legacy trajectory fields SHALL remain unchanged.

#### Scenario: Opening and closing supported

- **WHEN** verified evidence supports a higher opening and a bullish close
- **THEN** the workflow emits `direction: "up"`, explains both independent judgments in `summary_md`, and omits both trajectory fields

#### Scenario: Opening supported without closing support

- **WHEN** TX supports a lower opening but other evidence cannot support a closing direction
- **THEN** the workflow emits `direction: "uncertain"`, retains the lower-opening judgment with its basis and closing uncertainty in `summary_md`, and omits both trajectory fields

#### Scenario: Closing supported without opening support

- **WHEN** evidence supports a bearish close but cannot support an opening tendency
- **THEN** the workflow emits `direction: "down"`, explains the closing basis and opening uncertainty in `summary_md`, and omits both trajectory fields

#### Scenario: Conflicting signals

- **WHEN** opposing signals support neither an opening tendency nor a closing direction
- **THEN** the workflow emits `direction: "uncertain"`, explains the conflict and decisive observation in `summary_md`, and omits both trajectory fields without an intraday-path disclaimer

#### Scenario: U.S. semiconductor signal diverges

- **WHEN** the latest completed U.S. session shows SOX and Nasdaq moving in opposite directions, or SOX conflicts with verified Taiwan-specific signals
- **THEN** the workflow checks the session dates, explains the conflicting evidence and its weighting in `summary_md`, and does not infer intraday turns from the U.S. indices

#### Scenario: U.S. market data are missing or stale

- **WHEN** a U.S. index has no verifiable close and date for the latest completed session
- **THEN** the workflow treats that index as unavailable, does not describe an older close as last night's performance, and bases the outlook on the remaining verified evidence

#### Scenario: TX night evidence supports the opening only

- **WHEN** a verified TX night result has a nonzero change but its night strength is below 0.5
- **THEN** the workflow uses it for the opening tendency and does not derive a closing direction from it

#### Scenario: TX night evidence conflicts with other evidence

- **WHEN** the verified TX night direction conflicts materially with SOX, Nasdaq, or Taiwan-specific evidence
- **THEN** the workflow explains the divergence and its weighting in `summary_md`, uses conditional opening language in `summary_md`, and omits both trajectory fields

#### Scenario: TX night source is missing or stale

- **WHEN** TAIFEX data for the report-attributed night session are absent, unavailable before composition, or fail date and contract validation after one retry
- **THEN** the workflow omits TX as evidence, completes the report using other verified inputs, and records the TX failure only in the operator report

## ADDED Requirements

### Requirement: Night strength decides whether a closing direction is given

The guide SHALL define night strength as the absolute TX night change in percent divided by the population standard deviation of the last 20 daily TAIEX close-to-close changes before the report date, computed from the TWSE index history. At 0.5 or more, `direction` SHALL follow the night session, and material news that appeared after the night close SHALL only be able to change it to `uncertain`. Below 0.5, `direction` SHALL be `uncertain`. Without a usable night strength, the workflow SHALL judge from its other verified evidence.

U.S. indices, the TSMC ADR and the TX night session SHALL count as one reason. Profit-taking after a large gain SHALL NOT be used as a reason for a lower close. `range` SHALL be used only with a stated reason to expect a move smaller than half the 20-day volatility. The ratio and the historical frequencies SHALL NOT appear in the report.

#### Scenario: Weak night signal

- **WHEN** the night session falls 0.95% and the 20-day volatility is 2.52%
- **THEN** night strength is 0.38, the opening item may say a lower open, and `direction` is `uncertain`

#### Scenario: Strong night signal

- **WHEN** the night session falls 1.84% and the 20-day volatility is 2.52%
- **THEN** night strength is 0.73 and `direction` is `down`

#### Scenario: Material news after a strong night session

- **WHEN** night strength is 0.8 upward and a material negative event is reported after the night close
- **THEN** the workflow may set `direction` to `uncertain` and does not set it to `down`

### Requirement: Previous market view checked against the outcome

While reading past reports, the guide SHALL direct the workflow to compare the previous trading day's opening view and `direction` with the actual TAIEX open and close. On a mismatch it SHALL record in the run report whether the opening was wrong or the session reversed, which stated reason failed, and whether the actual cause had been mentioned. The check SHALL NOT appear in the published report, and one miss SHALL NOT change the rules or reverse today's direction.

#### Scenario: Close went the other way

- **WHEN** the previous report said lower open and lower close, and the index opened lower and closed higher
- **THEN** the run report records an intraday reversal and the reason that failed, and the published report does not mention the review
