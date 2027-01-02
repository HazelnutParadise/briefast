## ADDED Requirements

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
