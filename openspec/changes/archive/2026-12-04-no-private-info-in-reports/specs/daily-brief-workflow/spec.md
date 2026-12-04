## ADDED Requirements

### Requirement: No private information in published reports

The guide SHALL state that every field of the daily report and of each pre-conference brief is published on the public site, and SHALL forbid writing any person's private information into them, such as holdings, inventory, cost basis, trades, accounts, brokers, capital or investment plans. Such information SHALL NOT influence stock selection, calls or the market outlook, and the report SHALL NOT be written to the positions of "I", "we" or "you". The pre-POST checklist SHALL include this check.

#### Scenario: Private holdings visible in the run environment

- **WHEN** the agent producing the report can read a file listing someone's holdings
- **THEN** the published report mentions none of them as holdings, and the calls rest only on the public news and market data the guide names

#### Scenario: Checklist covers private information

- **WHEN** the agent runs the pre-POST checklist
- **THEN** one item confirms the report and briefs contain no private information and no first- or second-person position wording
