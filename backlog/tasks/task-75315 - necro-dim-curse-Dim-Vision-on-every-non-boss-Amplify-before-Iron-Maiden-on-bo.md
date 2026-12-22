---
id: TASK-75315
title: 'necro-dim-curse: Dim Vision on every non-boss, Amplify before Iron Maiden on bo'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:12:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75314
  - TASK-75313
priority: low
size: S
ordinal: 69187000
card: "necro-dim-curse"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221k
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: paired arm on the Necromancer row."
owns:
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 21; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling casts Dim Vision on every non-boss and orders boss curses (NEC 2, 8); ours casts Dim Vision never and has no boss curse order (`profiles.json` Dim Vision row has no `when: any`). Read `docs/process/necromancer-support.md` first.

Metric: deaths and potions per hour clvl 7 to 18; Andariel kill time.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: File: `internal/combat/classdata/profiles.json` (Necromancer rows only). Order: after TASK-75313 (profiles.json owners are chained 75307 -> 75306 -> 75313 -> 75315) and after the A/B card TASK-75314 reads.

Done when: tests pass and `go vet ./internal/combat` is clean; the paired arm on the Necromancer row stays open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go test -count=1 -p 1 ./internal/combat -run 'Curse|Necro'` passes: the Necromancer profile Dim Vision row has `when: any` on every non-boss (profiles.json `Dim Vision` rows at lines 822, 947, 1079 and 1674; change the profile `necromancer/summoner` (index 11) that `necromancer_summoner_normal30` plays, and the default `necromancer` profile if it is the one the table resolves to, no other) and a boss gets Amplify Damage before Iron Maiden; a test asserts the cast order for a boss and a non-boss.
- [ ] #2 Read `docs/process/necromancer-support.md` first; the Paladin and Sorceress profiles are unchanged (golden rotations test).
- [ ] #3 Live check (lane-lab): paired arm on the Necromancer row.
<!-- AC:END -->
