## ADDED Requirements

### Requirement: Fire the forecast routine after the first publication

When CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_URL and CLAUDE_INVESTMENT_RESEARCH_NEWS_ROUTINE_TOKEN are both set, the server SHALL fire that routine once in the background after a report is stored, but only when the report's date had no stored report before and equals today's date in Taipei. The ingest response SHALL NOT wait for or depend on the fire.

#### Scenario: First publication of today fires once

- **WHEN** a valid report for today's Taipei date is posted and no report for that date exists
- **THEN** the routine is fired once with the report text and the ingest returns 200 as usual

#### Scenario: Overwrite, backfill and rejection do not fire

- **WHEN** a report for a date that already has one is posted again, a report for a past date is posted, or a report fails validation
- **THEN** the routine is not fired

#### Scenario: Firing disabled without configuration

- **WHEN** either variable is empty or the URL is not https
- **THEN** no request is sent and ingestion behaves exactly as before

### Requirement: Fire request format

The fire SHALL be a POST carrying the token as a Bearer credential, an anthropic-version header, the anthropic-beta header experimental-cc-routine-2026-04-01, and a JSON body whose only field text holds the report as plain text. The text SHALL begin with a line of the date and headline and SHALL be cut to at most 65,536 characters counted in UTF-16 code units, ending with a note when cut.

#### Scenario: Long report is cut

- **WHEN** the plain text of a report exceeds 65,536 UTF-16 code units
- **THEN** the text sent keeps its first line, ends with the truncation note, and is at most 65,536 code units long

### Requirement: Fire retry and logging

A network error or a 5xx response SHALL be retried once after a short delay. A 429 response SHALL be retried once after its Retry-After interval, one minute when the header is absent, and SHALL be given up when the interval exceeds fifteen minutes. Logged details SHALL NOT contain the fire URL. Any other 4xx SHALL NOT be retried. Every outcome SHALL be written to update_log as routine_fire_ok or routine_fire_failed with the report date, and SHALL NOT contain the token.

#### Scenario: Server error retried once

- **WHEN** the first request returns 503 and the second 200
- **THEN** two requests were sent and update_log records routine_fire_ok

#### Scenario: Client error not retried

- **WHEN** the request returns 401
- **THEN** one request was sent and update_log records routine_fire_failed without the token
