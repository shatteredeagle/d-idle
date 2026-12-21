---
id: TASK-75084
title: >-
  sleconrec: reconcile the SL economy epic: which of the 10 deviation rows are
  done
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T20:39:00Z'
updated_date: '2026-12-18T21:21:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-22
dependencies: []
priority: high
ordinal: 69028000
card: "sleconrec"
branch: agent/sleconrec
lane: now
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): reconciliation doc only; the open rows it lists live on their own cards. Original result: merged, not verified live; reconciliation: of the 10 rows 4 DONE (1 junk sale, 2 kit gates, 5 tome first, 8 merc revive), 1 PARTIAL (4 Sorceress build), 5 OPEN (3 Andariel gate 18, 6 levelling place, 7 Tools of the Trade, 9 retreat, 10 respec); docs/probes/slecon-reconcile-2026-12-18.md"
evidence: "read-only: card files, git log of origin/main, file:line reads listed in the doc; tools/preflight-local.sh; cleanup 2026-12-20: docs/probes/slecon-reconcile-2026-12-18.md present on origin/main (checked 2026-12-20); merge 7a52020db1 (agent/sleconrec)"
owns:
  - "docs/probes/slecon-reconcile-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner priority 1 of 2026-12-17: 'The SL economy and true up should be #1 priority' (epic-slecon, TASK-74881; Fable comparison of 10 deviation rows: junk-sale thresholds, kit gates, Andariel gate 18 vs none, Sorceress build table, tome vs potions, levelling place, Tools of the Trade, merc revive, stage retreat, Paladin respec; children sleconloot, sleconkit, sleconportal, sleconrevive, sleconclaims). The aligned pin 6c033f5d1 of 2026-12-17 flipped tomeFirst, kit gates, merc revive after kit, junk-sale economy, beltTrigger and more, and killed Andariel (Paladin 15 of 15 since). Reconcile: for each of the 10 rows say DONE (merged, with commit/card), PARTIAL, or OPEN, with file:line evidence from main; list the child cards' real status. Docs only; no run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 table of the 10 rows with status, evidence and the open ones named as card proposals
<!-- AC:END -->
