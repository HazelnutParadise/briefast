## MODIFIED Requirements

### Requirement: Fixed report layout

The report page SHALL render exactly five fixed content sections in this order: pre-market overview, today's watch, stock calls, industry news summary, stock news detail. When the report carries a trends field with at least one item, a recent-trends section SHALL be inserted after today's watch; when the report carries a politics field, a politics-and-policy section SHALL be inserted after today's watch and any recent-trends section, before the stock calls section; when the field is absent the section SHALL be omitted entirely. On the homepage only, a channel-video section SHALL be inserted after today's watch and any recent-trends section, before any politics section and the stock calls section. On the homepage only, an upcoming-conferences section SHALL be inserted between the stock calls section and the advertising slot whenever at least one stored conference has held_on on or after the current Asia/Taipei date; when none exists the section SHALL be omitted entirely. Historical report views SHALL NOT render the conferences section. Section headers, ordering, and styling SHALL be defined in application code and SHALL NOT be alterable by report payload or conference payload content.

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

#### Scenario: Trends section placement

- **WHEN** a report carrying trends and politics fields is rendered on the homepage or a dated view
- **THEN** the recent-trends section appears after today's watch and before the politics section, and the five fixed sections keep their order

#### Scenario: Channel video placement

- **WHEN** the homepage renders a report carrying trends and politics fields
- **THEN** the channel-video section appears after the recent-trends section and before the politics section, and the five fixed sections keep their order

## ADDED Requirements

### Requirement: Channel video section

The homepage SHALL embed the YouTube player for the Briefast channel's uploads playlist whenever it shows a report, so that the newest public video appears without a change to the application. The section SHALL link to the channel. The application server SHALL NOT request anything from YouTube, and no API key SHALL be required.

The player SHALL load lazily, SHALL NOT start by itself, and SHALL send the page origin as referrer, which YouTube requires before it plays. The player SHALL be its own node, separate from the report markup, so that a live report update or a reconnect does not reload a video being watched. When the player cannot load, the report and the channel link SHALL remain usable.

Pages without report content and pages under the history route SHALL NOT carry the section.

#### Scenario: New video appears by itself

- **WHEN** a new public video is uploaded to the channel and a visitor opens the homepage
- **THEN** the player offers that video first, with no deployment or configuration change

#### Scenario: Report update keeps the player

- **WHEN** a new report is published, or the live connection drops and reconnects, while a visitor watches the video
- **THEN** the report content is refreshed and the player element is neither rebuilt nor reloaded

#### Scenario: YouTube unavailable

- **WHEN** the browser cannot load the player
- **THEN** only the player area is affected; every report section and the channel link still render

#### Scenario: Other pages

- **WHEN** a visitor opens the homepage before any report exists, the history list, or a dated report view
- **THEN** the page contains no channel-video section
