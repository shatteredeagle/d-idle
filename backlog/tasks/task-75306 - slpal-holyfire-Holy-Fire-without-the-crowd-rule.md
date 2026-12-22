---
id: TASK-75306
title: 'slpal-holyfire: Holy Fire without the crowd rule'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75300
  - TASK-75307
priority: low
size: S
ordinal: 69178000
card: "slpal-holyfire"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221k
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: paired arm on the Paladin default; killtime and XP per minute."
owns:
  - "internal/combat/classdata/profiles.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 14; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling uses its aura attack as the main band; ours casts Holy Fire only against 3 or more hostiles (`needsCrowd` in the Zeal band, PAL 5, `profiles.json`) and the fresh default has no Holy Fire until clvl 10 (PAL A2). Drop `needsCrowd` or lower the minimum.

Metric: Andariel and Blood Raven `killtime` line; XP per minute clvl 8 to 17, same pin and seeds.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: File: `internal/combat/classdata/profiles.json` only. Alternative with the same effect and no new knob: lower the existing `combat.holyFireMinMonsters` for the arm (internal/env/tuning_combat.go:226); the card changes the profile row, the knob stays. Dependency: after TASK-75307 (same profiles.json); also depends on TASK-75300 (palsldefault, Verify, met).

Done when: tests above pass and `go vet ./internal/combat` is clean; the live paired arm (killtime, XP per minute) stays open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go test -count=1 -p 1 ./internal/combat` passes with the Paladin default profile's Holy Fire aura row without `needsCrowd` (internal/combat/classdata/profiles.json, `needsCrowd` is on three profiles: the default `paladin` (index 5, line 409), `paladin/palsac` and `paladin/zealer`; change only the default `paladin` profile); a new test asserts Holy Fire is chosen with ONE hostile in range for the Paladin and that `lifeprice_test.go` (needsCrowd only on paladin) still passes.
- [ ] #2 The same assertion for a second class shows no change: the Sorceress profile has no aura row and its attack list is unchanged (golden `go test ./internal/combat -run Rotation`).
- [ ] #3 Live check (lane-lab): paired arm on the Paladin default; killtime and XP per minute.
<!-- AC:END -->
