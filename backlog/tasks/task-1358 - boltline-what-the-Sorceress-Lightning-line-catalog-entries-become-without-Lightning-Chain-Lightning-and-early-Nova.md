---
id: TASK-1358
title: >-
  boltline: what the Sorceress Lightning-line catalog entries become without
  Lightning, Chain Lightning and early Nova
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:36:00Z'
updated_date: '2026-11-30T14:49:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 642000
card: "boltline"
no_milestone: "follow-up research of TASK-1348, no new initiative"
branch: agent/boltline
lane: next
owns:
  - "docs/research/sorc-lightning-line-fate.md"
exclusive: []
contracts: []
result: "Recommends a Charged Bolt line (Charged Bolt 20 by clvl 25, Static Field at 12, Warmth, Lightning Mastery from 30, gated Nova late); unapplied table in docs/research/sorc-lightning-line-fate.md. Offline replay only, not verified live."
evidence: "docs/research/sorc-lightning-line-fate.md section 3 (replay of leveler.LoadBuild tables, temp test deleted)"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Research only. Consumer: skb-sorc-lightning-plans (TASK-1348). Done when the doc is committed and the coordinator can apply the table in a later card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/sorc-lightning-line-fate.md states the recommendation (a) Charged Bolt line with tagged facts and an unapplied plan-JSON table
- [x] #2 mana cost per cast vs pool computed with the repo replay tooling for the candidate, the swap branch and main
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
