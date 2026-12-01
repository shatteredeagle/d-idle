---
id: TASK-1455
title: 'paladinhammer3b: row loadout.paladin-hammerdin-fresh'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T11:20:00Z'
updated_date: '2026-12-01T14:30:00Z'
labels:
  - bot
  - feature
milestone: m-26
dependencies: []
priority: medium
ordinal: 680000
card: "paladinhammer3b"
branch: agent/paladinhammer3
lane: next
result: "Rows loadout.paladin-hammerdin-fresh and loadout.paladin-hammerdin-late-cheated added with tiers and goldens; the cheated row is BLOCKED at setup (runner passes no quest_skill_pts, Holy Bolt prerequisite unbought), not run."
evidence: "bot log lines in docs/probes/paladin-hammer-rerun3-2026-12-01.md; go test -p 1 ./internal/scenario ./cmd/d2scenario ok"
owns:
  - "tools/provingground/scenarios/loadout.json"
  - "tools/provingground/golden/"
  - "tools/provingground/scenarios/tiers.json"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Row validates and golden regenerated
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
