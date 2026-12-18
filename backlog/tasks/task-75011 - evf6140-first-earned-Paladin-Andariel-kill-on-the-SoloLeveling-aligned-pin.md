---
id: TASK-75011
title: 'evf6140: first earned Paladin Andariel kill on the SoloLeveling-aligned pin'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T01:13:00Z'
updated_date: '2026-12-18T01:34:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 68991000
card: "evf6140"
no_milestone: "owner order SL alignment 2026-12-17"
branch: agent/evf6140
lane: now
verified: U
controls: "old-pin Paladins X 6123, X 6121, A 6122 (read-only run data)"
owns:
  - "docs/probes/earned-andariel-f6140-2026-12-18.md"
exclusive: []
contracts: []
result: "Record written from run data of F Paladin 6140: one earned Andariel kill (415.7 vmin, writes after start 0), one seed only; offline reading, not re-run live."
evidence: "runstats.py on six run dirs, results.json, ledger.jsonl, bot.log lines 166494 to 166583"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Result of ARM F seed 6140.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the record states label basis, setup, pin, the kill evidence lines, the old-pin comparison and what it does not prove
<!-- AC:END -->
