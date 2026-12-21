---
id: TASK-1496
title: 'dark-merc.rehireRatio: dark-launch knob merc.rehireRatio (ledger mirror)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T06:11:13Z'
labels:
  - bot
  - feature
  - lane-ops
milestone: m-13
dependencies: []
priority: medium
card: "dark-merc.rehireRatio"
mirror: darklaunch
knob:
  - "merc.rehireRatio"
owns:
  - "data/darklaunch/merc.rehireRatio.json"
exclusive: []
contracts: []
result: "ledger row retired (data/darklaunch/merc.rehireRatio.json): retired 2026-12-05: no hire actor wired, so the rule cannot act; returns with a safe hire actor (cards mercwhen, mercplan). Status synced by tools/backlog/darkcards.py sync in backlog cleanup 2026-12-20 (bclean-deferred-dark)."
evidence: "commit 414eb535f8"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Mirror of data/darklaunch/merc.rehireRatio.json, kept by tools/backlog/darkcards.py sync: edit the ledger, not this card. Built by: rehire (card rehire). Why off: The rule is pure policy only: no hire-window reader is wired in production (mercwire hirer is nil) and town.Hire picks the dialog line by a fixed index, which with a dead merc can land on Resurrect. Needs a safe actor before it can act. Enable criteria: go test ./internal/merc ./internal/town green; a hire actor that waits for the hire line (not the Resurrect line) is wired and shown in a sandbox run; sandbox Sorceress run at clvl 14+: fewer merc revive lines, new merc: hired lines priced 285 to 442, no death-spiral, writes after start: 0 Review by: 2026-12-05.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the ledger row graduates (default-on, knob deleted) or retires
<!-- AC:END -->
