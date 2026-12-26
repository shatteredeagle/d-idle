---
id: TASK-75307
title: 'drustartband-hero: Druid SoloLeveling attack bands'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
updated_date: '2026-12-23T12:02:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75304
priority: low
ordinal: 69179000
size: S
card: "drustartband-hero"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/drustartband-hero
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verified: U
result: "merged, not verified live: own profile row druid/fire_sl (Molten Boulder first clvl 6 to 12, Eruption from 13) for sololeveling_druid_start; default fire row unchanged; ratchet gap line removed; offline tests only"
live_check: "lane-lab: one arm group, kill time per pack."
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/druidstartband_test.go"
  - "internal/combat/bandratchet_test.go"
  - "internal/combat/testdata/drinksource.golden.txt"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/plandata/build-sololeveling_druid_start.json"
  - "release/gates.json"
exclusive: []
evidence: "go test -count=1 -p 1 ./internal/combat ./internal/plandata; go vet ./internal/combat; GOOS=windows go vet ./cmd/didlebundle ./internal/didleupdate"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 15 (hero half); row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling Druid: Molten Boulder primary clvl 6 to 12, Eruption from 13 (DRU 8, `sololeveling_druid_start`); ours Firestorm first (`fire_sl` profile, `profiles.json`). Change the `fire_sl` bands only.

Metric: kill time per pack and mana per kill, offline two-build band test; Andariel arena attempts per kill (CHEATED, direction only).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Files: `internal/combat/classdata/profiles.json` (new Druid row) and a test file `internal/combat/druidstartband_test.go` (add it; owns lists only profiles.json, so the worker adds the test path to the card's owns in the same commit). Dependency TASK-75304 (ratchet test, to remove the Druid known gap).

Done when: tests pass, the ratchet test's Druid gap line is removed (coordinate with TASK-75304's merge), `go vet ./internal/combat` is clean; the live arm (kill time per pack) stays open.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `go test -count=1 -p 1 ./internal/combat -run 'BandRatchet|DruidStart'` passes: for the table `sololeveling_druid_start` the profile attack at clvl 6 to 12 is Molten Boulder first and from clvl 13 Eruption (SoloLeveling order, DRU 8), checked with `pr.AttackNames` like internal/combat/novaband_test.go; the Druid default (`druid_fire_normal30`) attack list is unchanged (golden).
- [x] #2 The profile used by `sololeveling_druid_start` is a separate row (`class druid`, a new `build` value of its own) so the default `druid/fire` row (profiles.json index 16) keeps its bands; there is NO profile id `fire_sl` today (V grep, profiles.json), create the row or pick the existing `build` the table's `combat` field names.
- [ ] #3 Live check (lane-lab): one arm group, kill time per pack.
<!-- AC:END -->
