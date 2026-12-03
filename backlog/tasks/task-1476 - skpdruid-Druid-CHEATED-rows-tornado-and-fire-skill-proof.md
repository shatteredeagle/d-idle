---
id: TASK-1476
title: 'skpdruid: Druid CHEATED rows (tornado and fire), skill proof'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T17:13:00Z'
updated_date: '2026-12-01T18:21:00Z'
labels:
  - bot
  - drill
dependencies: []
priority: medium
ordinal: 689000
card: "skpdruid"
no_milestone: "skill proof program m-26"
branch: agent/skpdruid
lane: next
verify: live
owns:
  - "tools/provingground/scenarios/skpdruid.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
  - "docs/probes/skill-proof-druid-2026-12-01.md"
  - "docs/probes/test-characters.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
result: "Fire row GREEN (Firestorm 1117, Eruption 502 kills); tornado row RED (Tornado 858, Arctic Blast 270, Cyclone Armor 45 ok; druid summons log combat pet with no_effect, minion census unobserved). Seed 11, writes after start 0, deaths 0, CHEATED, verified live. docs/probes/skill-proof-druid-2026-12-01.md"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rows written, d2scenario validate passes
- [x] #2 one run each, seed 11, writes after start 0, per-skill casts in doc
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
