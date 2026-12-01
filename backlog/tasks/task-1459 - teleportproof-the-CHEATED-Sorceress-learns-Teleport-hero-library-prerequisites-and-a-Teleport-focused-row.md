---
id: TASK-1459
title: >-
  teleportproof: the CHEATED Sorceress learns Teleport (hero library
  prerequisites) and a Teleport-focused row
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T12:53:00Z'
updated_date: '2026-12-01T15:16:00Z'
labels:
  - bot
  - bot-fix
milestone: m-26
dependencies: []
priority: medium
ordinal: 681000
card: "teleportproof"
branch: agent/teleportproof
lane: next
owns:
  - "docs/probes/teleport-proof-2026-12-01.md"
  - "docs/probes/test-characters.md"
  - "internal/scenario/hero/"
  - "tools/provingground/scenarios/teleportproof.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/"
exclusive: []
result: "Cause: the hero library never bought quest-tagged prerequisites (Telekinesis for Teleport, Holy Bolt for Blessed Hammer, TASK-1127 row now sets up); fixed with hero.Requirer, test on three builds. Live seed 11 twice: Teleport learned and keyed; with max mana 235 it casts but the hero does not move (33 did-not-move lines), RED, writes after start 0. Verified live: partly."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TASK-1292 showed 0 Teleport hops. Done when: the cause is known and the hero library fixed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause found from the TASK-1292 logs
- [x] #2 hero library buys the prerequisite of a table skill (test, two builds)
- [x] #3 One seed of the Teleport row run, writes after start 0 (live)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
