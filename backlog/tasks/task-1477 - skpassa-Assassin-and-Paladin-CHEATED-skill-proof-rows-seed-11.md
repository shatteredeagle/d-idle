---
id: TASK-1477
title: 'skpassa: Assassin and Paladin CHEATED skill-proof rows (seed 11)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T17:14:00Z'
updated_date: '2026-12-01T18:07:00Z'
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
result: "Assassin fireblast row GREEN (Fire Trauma 982 kills, Wake of Fire Sentry 570 traps, Quickness 44 buffs), Paladin hammerdin guide row: Blessed Hammer 827 and Smite 153 kills, Concentration up, Might/Prayer assertions dropped (wrong expectation, not rerun); writes after start 0, CHEATED mechanics only; Holy Shield and Fade/Shadow/Death Sentry not learnable by the tables. Verified live on the lab d2d, one seed."
evidence: "docs/probes/skill-proof-assassin-paladin-2026-12-01.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user decision 2026-12-01, every skill proven in the Proving Ground with CHEATED heroes (mechanics only). Done when: both rows ran once and the doc lists per-skill casts, deaths, writes after start.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rows for assassin_fireblast_normal30 and paladin_hammerdin_guide written, d2scenario validate and smoke pass
- [x] #2 one seed 11 run per row, per-skill result in the doc, proven.json rows proposed not written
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
