---
id: TASK-1349
title: 'thornsrow: drop Thorns rows from the Paladin loadout scenario'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:08:00Z'
updated_date: '2026-11-30T13:24:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 639000
card: "thornsrow"
no_milestone: "follow-up to TASK-1293, no initiative"
branch: agent/thornsrow
lane: next
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "docs/probes/paladin-proof-2026-11-29.md"
  - "docs/probes/paladinproof/mkscen.py"
  - "docs/probes/paladinlate/mkscen.py"
exclusive: []
contracts: []
result: "Thorns assertion rows (2) and expected-RED notes dropped from loadout.json; dated status note in the paladin proof record. Not verified live; go test ./internal/bot -run Scenario ok, JSON parses. both mkscen.py generators fixed and regenerated rows equal the edited loadout.json."
evidence: "tools/provingground/scenarios/loadout.json"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

TASK-1293 removed Thorns from the Paladin ladders. Done when the scenario no longer asserts it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Thorns assertions and expected-RED notes removed from loadout.json
- [x] #2 dated status note under section 4 of the paladin proof record
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
