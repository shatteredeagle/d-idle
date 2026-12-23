---
id: TASK-75497
title: >-
  gssrcfix: correct the teleport note in internal/gearscore/SOURCES.md and list
  the departures from SoloLeveling
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T05:48:00Z'
updated_date: '2026-12-23T08:30:00Z'
labels:
  - bot
  - feature
  - lane-hero
milestone: m-14
dependencies: []
priority: medium
ordinal: 69274000
card: "gssrcfix"
branch: agent/gssrcfix
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'SOURCES.md corrected: SL counts FRW and cannot-be-frozen only for a hero who CAN teleport (DT:283-292, canTele = !canTeleport, literal); Departures section added with V/U tags. Docs only, code half is gssrcfixbot.'
evidence: 'read DynamicTiers.js 279-336 and GS/LV lines; tools/preflight-local.sh'
lane: next
verified: U
owns:
  - "internal/gearscore/SOURCES.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: study section 2 found SOURCES.md:10 has the SoloLeveling teleport condition inverted (DynamicTiers.js:283-292 counts cannot-be-frozen and run speed only for a hero who CAN teleport, literally), and does not list the departures: key skills derived from the build table not the two hand lists, unlisted table scores as class default, linear FCR. Hero half of the fix; the code half is card gssrcfixbot. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SOURCES.md states the teleport condition as read from the file and says which way our rule goes
- [x] #2 SOURCES.md lists the departures of study section 2, each tagged V or U
<!-- AC:END -->
