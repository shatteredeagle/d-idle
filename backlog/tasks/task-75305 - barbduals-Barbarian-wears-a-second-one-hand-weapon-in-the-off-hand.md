---
id: TASK-75305
title: 'barbduals: Barbarian wears a second one-hand weapon in the off-hand'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
updated_date: '2026-12-22T03:39:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: low
ordinal: 69177000
size: M
card: "barbduals"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/barbduals
lane: next
verified: U
evidence: "go test -count=1 -p 1 ./internal/gear -run DualWield; go vet ./internal/gear; GOOS=windows go vet ./internal/gear"
result: "merged, not verified live: gear.NeedsPair and gear.SecondWeapon (internal/gear/gear.go) pick a second one-hand weapon for the off-hand when the build main_attack skill has itypeb (data: plandata build main_attack + skills.txt gear.json, no class name in Go); G1 (does SoloLeveling dual wield) is U, equip map allows it; the leveler (internal/leveler/score.go ChooseGear, lane bot) is not wired yet, a follow-up bot card"
partial: true
partial_reason: 'policy function and tests done; leveler wiring and live check open'
live_check: "lane-lab: earned Barbarian run; share of ticks with Double Swing usable."
owns:
  - "internal/gear/gear.go"
  - "internal/gear/score.go"
  - "internal/gear/dualwield_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 12; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling's equip map allows a weapon in both hands (BARB 2, G1); ours wears a shield because no policy equips a second one-hand weapon (`internal/gear/`). First step: read what SoloLeveling actually wields (BARB G1) before any code. Without the second weapon Double Swing and Frenzy never fire (`docs/research/decomp80-barb-dual-wield-2026-12-10.md`, S).

Metric: share of Barbarian fight ticks where `gear.SkillUsable("Double Swing")` is true; Double Swing casts per 100 kills in an offline scenario.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Any leveler wiring (`internal/leveler/**`, lane bot) is a separate bot card after this one if needed.

Worker notes: First step before any code: read what the SoloLeveling Barbarian wields at clvl 12 (docs/probes/sololeveling-rowbyrow-barbarian-2026-12-21.md rows B7, G1; decomp80 note in the description). If SoloLeveling never holds two weapons, stop and say so in the card result instead of changing the policy. Files: `internal/gear/gear.go`, `internal/gear/score.go`.

Done when: the tests pass and `go vet ./internal/gear` is clean, or the result says G1 answered no and nothing was changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `go test -count=1 -p 1 ./internal/gear -run DualWield` passes (extend `internal/gear/dualwield_test.go`, it already exists with `fakeTables`): a Barbarian holding two one-hand melee weapons wears the second in the off-hand instead of a shield, `gear.SkillUsable("Double Swing", e)` (internal/gear/gear.go:222) returns true afterwards, and a shield is kept when no second weapon exists.
- [x] #2 The same test for a Paladin (shield class) shows the policy does nothing there; no class name in Go (the rule is read from the build's `main_attack` needing two weapons, `tables.go:584`).
- [ ] #3 Live check (lane-lab): earned Barbarian run; share of ticks with Double Swing usable.
<!-- AC:END -->
