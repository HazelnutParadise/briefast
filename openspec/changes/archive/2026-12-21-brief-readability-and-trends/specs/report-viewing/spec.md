## MODIFIED Requirements

### Requirement: Fixed report layout

The report page SHALL render exactly five fixed content sections in this order: pre-market overview, today's watch, stock calls, industry news summary, stock news detail. When the report carries a trends field with at least one item, a recent-trends section SHALL be inserted after today's watch; when the report carries a politics field, a politics-and-policy section SHALL be inserted after today's watch and any recent-trends section, before the stock calls section; when the field is absent the section SHALL be omitted entirely. On the homepage only, an upcoming-conferences section SHALL be inserted between the stock calls section and the advertising slot whenever at least one stored conference has held_on on or after the current Asia/Taipei date; when none exists the section SHALL be omitted entirely. Historical report views SHALL NOT render the conferences section. Section headers, ordering, and styling SHALL be defined in application code and SHALL NOT be alterable by report payload or conference payload content.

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

### Requirement: Market outlook display

The homepage and dated report view SHALL display an available daily market outlook in the lead's side column, above today's watch, with a heading styled the same as the today's-watch heading, a fixed label, localized direction, and rendered explanatory text. When `trajectory_chart` exists, both views SHALL render a three-stage qualitative path diagram after the direction and before the `trajectory_md` text. The diagram SHALL directly label opening, intraday, and closing levels relative to the preceding close, visibly identify itself as a scenario rather than index points, and expose an equivalent text description without hover or interaction. When `trajectory_md` exists, both views SHALL label and render it before the explanation. Bullish direction SHALL use Taiwan-market red, bearish direction SHALL use green, and `range` and `uncertain` SHALL use neutral styling. When a stored report has no outlook, neither view SHALL show an empty outlook block; when it has no trajectory or chart, neither view SHALL show an empty label or placeholder. The five fixed sections SHALL keep their existing order.

When every line of the outlook summary opens with one of the fixed labels 開盤, 收盤, 要小心, 看法可能改變 or 政治面 followed by a full-width colon, both views SHALL show each label as its own heading line with its text beneath, in place of the explanation label; otherwise the summary SHALL render as one explanation block.

#### Scenario: Outlook chart and trajectory on both report views

- **WHEN** a report has an `up` outlook, `trajectory_chart` with `open: "above"`, `midday: "near"`, `close: "above"`, and a nonblank trajectory, and a visitor opens the homepage or dated history page
- **THEN** the overview's main column shows its headline and overview disclosure, and the side column shows `今日大盤走勢預測`, `偏多`, a three-point qualitative diagram with phase and level labels and a non-point caveat, `預期走法`, the trajectory, and the explanation in that order, all above today's watch

#### Scenario: Old outlook without chart

- **WHEN** a stored report has direction, summary, and trajectory text but no `trajectory_chart`
- **THEN** both views render the existing direction, trajectory text, and explanation without a chart label or placeholder

#### Scenario: Old outlook without trajectory

- **WHEN** a stored report has direction and summary but no `trajectory_md` or `trajectory_chart`
- **THEN** both views render the direction and explanation without a trajectory or chart placeholder

#### Scenario: Labelled outlook lines become headings

- **WHEN** the summary is three lines opening with 開盤：, 收盤： and 看法可能改變：
- **THEN** each label appears as a heading line and its text as a paragraph below it, with no inline colon label

#### Scenario: Old report without outlook

- **WHEN** a stored report has no `market_outlook`
- **THEN** the overview renders without an outlook block or placeholder

### Requirement: Stock news detail display

The stock news detail section SHALL render one entry per stock_news item: stock name and symbol, the entry headline, a call tag matching its call value, the summary markdown, and its news source links. The headline SHALL render in the entry's identification area rather than inside the body text: the stock name, symbol and call tag share the first row, the headline takes its own full-width row beneath them, and the body follows below rather than beside them. Entries with call value none SHALL show no tag.

#### Scenario: Tagged entry

- **WHEN** a stock_news item has call short_bull
- **THEN** its entry shows a short-term bullish tag

#### Scenario: Neutral entry without tag

- **WHEN** a stock_news item has call none
- **THEN** its entry shows the stock name and summary with no call tag

#### Scenario: Headline shown with the stock identity

- **WHEN** a stock_news item carries a headline
- **THEN** that headline appears in the entry's identification area on its own full-width row below the stock name, symbol and tag, above the body

### Requirement: Politics and policy section display

The report page SHALL render the politics field as a section titled 政治與政策. Each event SHALL show its headline as a full-width heading above its body, its summary_md body, its impact_md under a label 可能影響, and its sources as links that open safely. When the field is an empty list the section SHALL show one line 今日無重大政治與政策事件。 When the field is absent, as in reports stored before it existed, the section SHALL NOT be rendered and no placeholder SHALL appear. Styling SHALL be defined in application code.

#### Scenario: Event rendered with impact and sources

- **WHEN** a report carries one politics event with a headline, summary, impact list and one source
- **THEN** the 政治與政策 section shows the headline, the summary, a 可能影響 block with the impact list, and the source link

#### Scenario: No material event

- **WHEN** a report carries an empty politics list
- **THEN** the section renders with the line 今日無重大政治與政策事件。 and no event entries

#### Scenario: Legacy report without the field

- **WHEN** a report stored without a politics field is rendered
- **THEN** no 政治與政策 section and no placeholder text appear

## ADDED Requirements

### Requirement: Recent trends section display

When a report carries a trends field with at least one item, the report page SHALL render a section titled 近期趨勢洞察 whose note states, in trading days, how many days were looked back and their start and end dates. Items SHALL be grouped by kind in the fixed order 持續趨勢 (persistent), 隱含趨勢 (hidden), 延後發酵 (delayed), 延續或轉折預估 (outlook); each item SHALL show its title and its rendered detail_md. A kind without items SHALL render no heading. When the field is absent the section SHALL NOT be rendered and no placeholder SHALL appear. Styling SHALL be defined in application code.

#### Scenario: Trends grouped in fixed order

- **WHEN** a report carries outlook, persistent and delayed items in that payload order and no hidden item
- **THEN** the section shows 持續趨勢, 延後發酵 and 延續或轉折預估 in that order with each item's title and detail, and no 隱含趨勢 heading

#### Scenario: Report without trends

- **WHEN** a report stored without a trends field is rendered
- **THEN** no 近期趨勢洞察 section and no placeholder text appear
