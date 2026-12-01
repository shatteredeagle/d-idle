---
id: TASK-1477
title: 'skpassa: Assassin and Paladin CHEATED skill-proof rows (seed 11)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-01T17:14:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 689000
card: "skpassa"
no_milestone: "skill proof program m-26"
branch: agent/skpassa
lane: next
verify: live
owns:
  - "tools/provingground/scenarios/skpassa.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "docs/probes/skill-proof-assassin-paladin-2026-12-01.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user decision 2026-12-01, every skill proven in the Proving Ground with CHEATED heroes (mechanics only). Done when: both rows ran once and the doc lists per-skill casts, deaths, writes after start.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 rows for assassin_fireblast_normal30 and paladin_hammerdin_guide written, d2scenario validate and smoke pass
- [ ] #2 one seed 11 run per row, per-skill result in the doc, proven.json rows proposed not written
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
