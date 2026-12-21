## ADDED Requirements

### Requirement: Trend insights validation

A report SHALL accept an optional trends object with lookback_from, lookback_to, report_count and items. When present, validation SHALL enforce that both dates match YYYY-MM-DD, lookback_from is not after lookback_to, lookback_to is earlier than the report date, report_count is at least 1, items is non-empty, every item kind is one of persistent, hidden, delayed or outlook, and every item carries a non-blank title and detail_md, with each message naming the offending item index. Reports without trends SHALL remain valid.

#### Scenario: Valid trends accepted

- **WHEN** a payload carries trends covering 2026-07-24 to 2026-08-06 with report_count 10 and one hidden item with a title and detail
- **THEN** the API responds 200 and an authenticated read returns the identical trends object

#### Scenario: Invalid trends rejected

- **WHEN** a payload's trends has an item with kind rumor and a lookback_to equal to the report date
- **THEN** the API responds 400 listing both violations and no report row is persisted
