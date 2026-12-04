## ADDED Requirements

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
