## MODIFIED Requirements

### Requirement: Newspaper illustrations and progressive reading

Both homepage and dated report views SHALL provide an illustrated industry guide using only the current report's industry event counts. The guide SHALL link to matching industry sections, label counts as news coverage rather than market performance, omit empty sectors, and omit itself when no events exist. Four reusable illustrations SHALL depict technology, finance, traditional industry, and real estate using etched ink, halftone, and muted slate-blue, ochre, and gray-brown washes. Unknown industries SHALL retain their escaped names and counts without an unrelated illustration. The full overview and each industry event body SHALL remain in the page behind native keyboard-operable disclosures, with visible event headlines and unchanged watch items, sources, five-section order, outlook, and disclaimer. The illustration asset SHALL be embedded in the binary and served through a read-only cacheable URL with a valid image MIME type and conditional GET support. Desktop, mobile, dark mode, and print SHALL remain legible; print SHALL reveal disclosure content. Red and green SHALL retain bullish and bearish meaning, and illustrations SHALL NOT encode predictions, fabricated relationships, or fabricated values. No JSON or database change SHALL be required. The overview disclosure SHALL start expanded when the viewport is wider than tall and collapsed otherwise; industry event disclosures SHALL start collapsed in both.

#### Scenario: Coverage proportions and navigation

- **WHEN** industries contain 2 technology events, 1 finance event, 1 traditional-industry event, and 0 real-estate events
- **THEN** the guide shows three links with counts 2, 1, and 1 and shares 50%, 25%, and 25%, omits real estate, and links each count to its own industry section

#### Scenario: Empty and unfamiliar sectors

- **WHEN** no industry has events
- **THEN** the guide renders no empty chart or illustration
- **WHEN** an unfamiliar industry has events
- **THEN** its escaped label and real count remain readable without a mismatched illustration

#### Scenario: Expand the complete report

- **WHEN** a reader activates the overview or an event headline disclosure using pointer or keyboard
- **THEN** its full original Markdown body becomes visible without navigation, additional data requests, or loss of the market outlook

#### Scenario: Embedded illustration delivery

- **WHEN** a browser requests the embedded image, repeats the request with its ETag, or attempts a POST
- **THEN** GET returns a valid WebP with cache headers, matching conditional GET returns 304, and POST returns 405

#### Scenario: Overview default follows orientation

- **WHEN** a reader opens a report on a landscape screen
- **THEN** the full overview is visible at once and activating its summary collapses it
- **WHEN** a reader opens the same report on a portrait screen
- **THEN** the overview starts collapsed and activating its summary expands it

#### Scenario: Overview printed once

- **WHEN** a report is printed in either orientation
- **THEN** the full overview body appears exactly once

### Requirement: Market outlook display

The homepage and dated report view SHALL display an available daily market outlook in the lead's side column, above today's watch, with a heading styled the same as the today's-watch heading, a fixed label, localized direction, and rendered explanatory text. When `trajectory_chart` exists, both views SHALL render a three-stage qualitative path diagram after the direction and before the `trajectory_md` text. The diagram SHALL directly label opening, intraday, and closing levels relative to the preceding close, visibly identify itself as a scenario rather than index points, and expose an equivalent text description without hover or interaction. When `trajectory_md` exists, both views SHALL label and render it before the explanation. Bullish direction SHALL use Taiwan-market red, bearish direction SHALL use green, and `range` and `uncertain` SHALL use neutral styling. When a stored report has no outlook, neither view SHALL show an empty outlook block; when it has no trajectory or chart, neither view SHALL show an empty label or placeholder. The five fixed sections SHALL keep their existing order.

When every line of the outlook summary opens with one of the fixed labels 開盤, 收盤, 近期趨勢, 政治面, 要小心 or 看法可能改變 followed by a full-width colon, both views SHALL show each label as its own heading line with its text beneath, in place of the explanation label; otherwise the summary SHALL render as one explanation block.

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
