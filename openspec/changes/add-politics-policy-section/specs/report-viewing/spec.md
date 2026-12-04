## MODIFIED Requirements

### Requirement: Fixed report layout

The report page SHALL render exactly five fixed content sections in this order: pre-market overview, today's watch, stock calls, industry news summary, stock news detail. When the report carries a politics field, a politics-and-policy section SHALL be inserted between today's watch and the stock calls section; when the field is absent the section SHALL be omitted entirely. On the homepage only, an upcoming-conferences section SHALL be inserted between the stock calls section and the advertising slot whenever at least one stored conference has held_on on or after the current Asia/Taipei date; when none exists the section SHALL be omitted entirely. Historical report views SHALL NOT render the conferences section. Section headers, ordering, and styling SHALL be defined in application code and SHALL NOT be alterable by report payload or conference payload content.

#### Scenario: Section order independent of payload

- **WHEN** a report is rendered
- **THEN** the five fixed sections appear in the fixed order regardless of field order in the stored JSON

#### Scenario: Conferences section placement on the homepage

- **WHEN** the homepage renders and an upcoming conference exists
- **THEN** the conferences section appears after the stock calls section and before the advertising slot, and the five fixed sections keep their order

#### Scenario: Homepage without upcoming conferences

- **WHEN** the homepage renders and no conference has held_on on or after today
- **THEN** no conferences section and no placeholder text is rendered

#### Scenario: Historical view carries no conferences section

- **WHEN** a dated report view renders while upcoming conferences exist
- **THEN** the page contains no conferences section

#### Scenario: Politics section placement

- **WHEN** a report carrying a politics field is rendered on the homepage or a dated view
- **THEN** the politics section appears after today's watch and before the stock calls section, and the five fixed sections keep their order

## ADDED Requirements

### Requirement: Politics and policy section display

The report page SHALL render the politics field as a section titled 政治與政策. Each event SHALL show its headline as a heading, its summary_md body, its impact_md under a label 可能影響, and its sources as links that open safely. When the field is an empty list the section SHALL show one line 今日無重大政治與政策事件。 When the field is absent, as in reports stored before it existed, the section SHALL NOT be rendered and no placeholder SHALL appear. Styling SHALL be defined in application code.

#### Scenario: Event rendered with impact and sources

- **WHEN** a report carries one politics event with a headline, summary, impact list and one source
- **THEN** the 政治與政策 section shows the headline, the summary, a 可能影響 block with the impact list, and the source link

#### Scenario: No material event

- **WHEN** a report carries an empty politics list
- **THEN** the section renders with the line 今日無重大政治與政策事件。 and no event entries

#### Scenario: Legacy report without the field

- **WHEN** a report stored without a politics field is rendered
- **THEN** no 政治與政策 section and no placeholder text appear
