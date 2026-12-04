# report-ingest-api Specification

## Purpose

TBD - created by archiving change 'daily-report-site'. Update Purpose after archive.

## Requirements

### Requirement: Bearer key authentication

POST /api/report SHALL require an Authorization header of the form Bearer <key>. Requests whose key is missing, unknown, or revoked SHALL be rejected with HTTP 401 and SHALL NOT be persisted. Key validity SHALL be checked against the current key store on every request so that revocation takes effect immediately. Each rejected request SHALL be recorded in the update log with a rejected-auth action.

#### Scenario: Missing or unknown key

- **WHEN** a request arrives without a valid bearer key
- **THEN** the API responds 401, no report is persisted, and a rejected-auth entry is recorded in the update log

#### Scenario: Revoked key rejected

- **WHEN** a key is revoked in the admin panel and a request signed with it arrives afterwards
- **THEN** the API responds 401

---

### Requirement: Report schema validation

The API SHALL validate the request body against the report schema before persisting. On any violation the API SHALL respond 400 with a JSON body containing ok=false and an errors array describing every violation, and SHALL NOT persist any part of the report. The rejected attempt SHALL be recorded in the update log with a rejected-schema action. Validation SHALL enforce at minimum: date matches YYYY-MM-DD; generated_at is an RFC 3339 timestamp carrying a timezone offset in the colon form such as +08:00; headline, overview_md, and watch_md are non-empty; every call entry value is one of short_bull, short_bear, long_bull, long_bear, none; every source has a url; every industries entry and every stock_news entry carries a non-empty watch_md; every industries entry carries at least one event; every event carries a non-empty headline and a non-empty summary_md; every stock_news entry carries a non-empty headline. Each violation message SHALL identify the offending entry by index so an agent can locate it without guessing.

A stock_news entry SHALL accept an optional chips object carrying the previous trading day's chip data: date (chip data date), foreign_net, trust_net, dealer_net, and total_net (net buy/sell in shares, integers, negative for net sell), and optional margin_change and short_change (margin and short balance change in trading units, integers, negative for decrease). An absent or null chips object SHALL be accepted. When chips is present, validation SHALL enforce that its date matches YYYY-MM-DD, with the violation message identifying the stock_news index. Reports stored without chips SHALL remain readable and valid.

#### Scenario: Invalid payload rejected atomically

- **WHEN** a payload has an empty headline and a malformed date
- **THEN** the API responds 400 with both violations listed in errors and no report row is persisted

#### Scenario: Generated_at without colon offset rejected

- **WHEN** a payload carries generated_at 2026-09-14T07:50:27+0800
- **THEN** the API responds 400 with a violation naming generated_at and no report row is persisted

#### Scenario: Missing watch points rejected

- **WHEN** a payload has a stock_news entry without watch_md and an industries entry whose watch_md is only whitespace
- **THEN** the API responds 400 with both violations listed in errors and no report row is persisted

#### Scenario: Missing headlines rejected

- **WHEN** a payload has an industries entry whose second event has a blank headline and a stock_news entry with no headline
- **THEN** the API responds 400 with both violations listed in errors, each naming the offending index, and no report row is persisted

#### Scenario: Industry section without events rejected

- **WHEN** a payload has an industries entry whose events array is empty
- **THEN** the API responds 400 with that violation listed in errors and no report row is persisted

#### Scenario: Chips accepted and round-tripped

- **WHEN** a valid payload has a stock_news entry whose chips object carries a valid date and integer net values
- **THEN** the API responds 200 and a subsequent authenticated read of that date returns the entry with the identical chips object

#### Scenario: Entry without chips accepted

- **WHEN** a valid payload has stock_news entries with no chips object
- **THEN** the API responds 200 and the report is persisted

#### Scenario: Chips with malformed date rejected

- **WHEN** a payload's third stock_news entry carries a chips object whose date is not a valid YYYY-MM-DD value
- **THEN** the API responds 400 with a violation naming stock_news index 2 and no report row is persisted

---

### Requirement: Calls and stock news consistency

The API SHALL reject a report in which any symbol listed in the four calls lists has no matching stock_news entry. Stock_news entries with call none and no calls-list membership SHALL be accepted.

#### Scenario: Call without detail rejected

- **WHEN** calls.short_bull contains symbol 2330 but stock_news has no entry with symbol 2330
- **THEN** the API responds 400 naming the missing symbol

##### Example: consistency matrix

| calls lists | stock_news symbols | Result |
| ----------- | ------------------ | ------ |
| short_bull: 2330 | 2330 (call short_bull) | accepted |
| short_bull: 2330 | 2317 (call none) | 400, missing 2330 |
| (all empty) | 2317 (call none) | accepted |

---

### Requirement: Successful ingestion

On a valid authenticated request the API SHALL upsert the report into the SQLite database keyed by its date, insert one update-log row recording the time, the key name (snapshotted at write time), the report date, and the action, trigger a live update notification, and respond 200 with ok=true and the report date. A subsequent valid request for the same date SHALL overwrite the stored report (last write wins).

#### Scenario: Valid report persisted

- **WHEN** a valid report for 2026-08-07 is posted with an active key
- **THEN** the stored report for 2026-08-07 is retrievable from the database, one update-log row is inserted, and the response is 200 ok

#### Scenario: Same-date overwrite

- **WHEN** a second valid report for 2026-08-07 is posted
- **THEN** the stored report contains the second payload and a second update-log row is inserted

---

### Requirement: Live update push

When a report is successfully ingested, all currently connected browser sessions SHALL be refreshed to show the new report without a manual reload.

#### Scenario: Connected viewer sees new report

- **WHEN** a visitor has the homepage open and a new report is ingested
- **THEN** the visitor's page updates to the new report without pressing reload

---

### Requirement: Authenticated report read endpoint

The API SHALL expose GET /api/report/{date} returning `{"ok":true,"guide":…,"report":…}` on success, where `report` is the stored report for that date in the same JSON structure that was ingested. The endpoint SHALL require the same Bearer key authentication as ingestion and SHALL re-check key status on every request so revocation takes effect immediately. Requests with a missing, invalid, or revoked key SHALL receive 401 and SHALL be recorded in the update log with a read-rejected-auth action. A date that is not a valid YYYY-MM-DD value SHALL receive 400. A valid date with no stored report SHALL receive 404. All non-200 responses SHALL carry ok=false and an errors array. Successful reads SHALL NOT be written to the update log.

#### Scenario: Authorized read returns the report

- **WHEN** a request with a valid Bearer key asks for a date that has a stored report
- **THEN** the API responds 200 with ok=true, the guide pointer, and that report's full JSON under `report` including every industries and stock_news entry

#### Scenario: Read report can be resubmitted

- **WHEN** an agent takes the `report` object from a read response and POSTs it unchanged to /api/report
- **THEN** the ingest accepts it without an unknown-field error

#### Scenario: Revoked key rejected and logged

- **WHEN** a request uses a key that was revoked after it was issued
- **THEN** the API responds 401 and records a read-rejected-auth entry in the update log

#### Scenario: Unknown date

- **WHEN** a request with a valid Bearer key asks for a well-formed date that has no stored report
- **THEN** the API responds 404 with ok=false and no update log entry

### Requirement: Daily market outlook payload

The report API SHALL accept an optional `market_outlook` object with `direction`, `summary_md`, optional `trajectory_md`, and optional `trajectory_chart`. When present, `direction` MUST be one of `up`, `down`, `range`, or `uncertain`, and `summary_md` MUST contain non-whitespace text. A non-null provided `trajectory_md` MUST contain non-whitespace text; null SHALL be treated as absent. A non-null `trajectory_chart` MUST have `open`, `midday`, and `close` values drawn only from `above`, `near`, and `below`, and MUST have a nonblank `trajectory_md`. Its `close` MUST be `above` for `up`, `below` for `down`, and `near` for `range`; `uncertain` MUST NOT carry a chart. Invalid outlooks SHALL produce HTTP 400 with an error naming the offending `market_outlook` field and SHALL NOT persist the report. Successful reads SHALL return the same outlook, including its trajectory and chart when present. Reports without the object or without either optional trajectory field SHALL remain valid and readable.

#### Scenario: Valid outlook round trip

- **WHEN** a valid report contains `market_outlook` with `direction: "up"`, nonblank `summary_md`, nonblank `trajectory_md`, and `trajectory_chart` with `open: "above"`, `midday: "near"`, and `close: "above"`
- **THEN** POST returns 200 and a dated GET returns the same outlook including the trajectory and chart

#### Scenario: Invalid outlook rejected

- **WHEN** a report contains an unsupported direction, a blank summary, and a whitespace-only trajectory
- **THEN** POST returns 400 with errors naming all three offending `market_outlook` fields and no report is stored

#### Scenario: Invalid chart rejected

- **WHEN** a report contains a chart with a missing phase, an unsupported phase value, a close level contrary to the direction, or no nonblank `trajectory_md`
- **THEN** POST returns 400 naming `market_outlook.trajectory_chart` and no report is stored

#### Scenario: Uncertain outlook has no chart

- **WHEN** a report with `direction: "uncertain"` contains `trajectory_chart`
- **THEN** POST returns 400 naming `market_outlook.trajectory_chart` and no report is stored

#### Scenario: Legacy outlook accepted

- **WHEN** a valid report contains an outlook with direction and summary but omits `trajectory_md` and `trajectory_chart`
- **THEN** POST returns 200 and the report remains readable

#### Scenario: Legacy report accepted

- **WHEN** a valid report omits `market_outlook`
- **THEN** POST returns 200 and the report remains readable

### Requirement: Politics section validation

The report schema SHALL accept an optional politics array. Each element SHALL carry headline, summary_md, impact_md and sources. When politics is present, validation SHALL reject an element whose headline, summary_md or impact_md is blank, whose sources array is empty, or whose source has a blank url, naming the element by index as politics[i]. A payload without politics SHALL remain valid, and an empty politics array SHALL be accepted and round-tripped.

#### Scenario: Politics accepted and round-tripped

- **WHEN** a valid payload carries a politics event with nonblank fields and one source with a url
- **THEN** the API responds 200 and an authenticated read of that date returns the identical politics array

#### Scenario: Incomplete politics event rejected

- **WHEN** a payload carries a politics event whose impact_md is blank and whose sources array is empty
- **THEN** the API responds 400 listing violations that name politics[0].impact_md and politics[0].sources, and no report row is persisted

#### Scenario: Legacy payload without politics

- **WHEN** a payload omits politics entirely
- **THEN** validation does not report any politics violation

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
