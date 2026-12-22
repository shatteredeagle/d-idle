---
id: TASK-75312
title: 'sloutofmana: swing the staff or bow when out of mana past clvl 12'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:12:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75310
priority: low
size: S
ordinal: 69184000
card: "sloutofmana"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/sloutofmana
lane: next
verified: U
result: "decided 2026-12-22 (read only, nothing implemented): NOT moot, still a gap; config-changing and hero-lane code, so stopped at the design note below; blocked on TASK-75310 reading"
partial: true
partial_reason: 'decision note written; implementation waits for the mana arm group (75310) and an owner go for the knob default move'
live_check: "lane-lab: paired arm after the mana arm group reads (one change per arm group)."
owns:
  - "internal/env/tuning_resource.go"
  - "internal/combat/classdata/earlyrules.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 18; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling attacks with the basic attack when mana is out (SORC and NEC `idleBasic` rule, `Attack.js`); ours backs off to idle after clvl 12 when no mana potion is in the belt (R1: 107 to 185 out-of-mana back-offs per game hour). Set `idleBasicClvl` 28 for caster class rows and drop the 'no mana potion in belt' condition. Existing knob, class row only (freeze rule 3).

Metric: out-of-mana back-offs per game hour, game minutes to clvl 16; same pin.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Files: `internal/env/tuning_resource.go` (knob default stays; do not add a knob), `internal/combat/classdata/earlyrules.json`. Dependency TASK-75310 (one change per arm group: merge after the mana arm group reads).

Done when: the tests above pass and `go vet` of the three packages is clean; the paired arm is the live box.
<!-- SECTION:DESCRIPTION:END -->

## Decision (2026-12-22, sloutofmana, read only on origin/main fde7917a86)

Verdict: NOT moot, the out-of-mana swing is still a gap. Tags: V = read in code, U = unverified.

- V: the swing rule is `internal/resource/attack.go:92`: `IdleBasicClvl > 0 && Level < IdleBasicClvl && Belt.MP == 0 && hasMelee() && life >= MeleeMinLifePct && PackDanger < 2`. Default `IdleBasicClvl` is 12 (`internal/env/tuning_resource.go:103`, `internal/resource/tuning.go:101`). Past clvl 12 a caster falls through to the back-off cap (`BackoffMaxSteps` 8, attack.go:100ish) then Wait or Retreat; the swing is not offered.
- V: the three cited cards act on SUPPLY, not on the decision at zero mana. beltmp (TASK-75337, merged) frees a belt column; manatripgate (TASK-75268, merged) moves the town trip rule to zero mana in belt and pack; kitcountmp (agent/kitcountmp, `internal/bot/kitgate.go`, +6 lines, not merged) makes the kit gate count pack mana. None touches attack.go, so with mana 0 at clvl 12+ the hero still waits or backs off. A bigger buffer lowers how often that happens (U: magnitude, needs the 75310 reading) but the empty-mana moment still has no swing.
- V: `internal/combat/classdata/earlyrules.json` is DATA ONLY, "no Go reads this file yet" (its own note). The card's "set the class row" cannot take effect as data; it needs new Go wiring (a per-class field read in resource) or a change of the global knob default.

Design if taken: in attack.go make the swing condition `Level < IdleBasicClvl` only, dropping `Belt.MP == 0`, so a hero with potions still swings when mana is out but a potion is not being drunk in that tick (check that potion drinking runs before AttackDecision, U); raise the default `IdleBasicClvl` to 28 in `tuning_resource.go` and `tuning.go`. Class rows are not needed: `hasMelee()` already limits it to heroes with a weapon skill, and melee classes return earlier (attack.go:76), so they do not change (AC 2 holds by construction; test it with Paladin). Test: Sorceress clvl 20, out of mana, mana potion in belt -> Melee; with mana -> Cast; plus Paladin unchanged (two classes).

Ownership: lane HERO (all three files resolve to hero in `tools/lanes/lanes.tsv`); the bot lane writes nothing here and goal.go is untouched. CONFIG-CHANGING: YES. A knob default moves (12 -> 28), which changes the effective config hash (`release/gates.json` `config_hash` must be bumped in the same commit, `go run ./cmd/effcfg --app`) and is a play behaviour change, so it needs the 75310 arm-group order (one change per arm group, lever freeze R3 5.5) and an owner go. Not implemented here for that reason.

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go test -count=1 -p 1 ./internal/env ./internal/resource ./internal/combat` passes with `idleBasicClvl` 28 (default 12, internal/resource/tuning.go:101, `d.IdleBasicClvl`; set in the caster class rows of `internal/combat/classdata/earlyrules.json`) and the 'no mana potion in belt' condition dropped for those rows: a test with an out-of-mana Sorceress at clvl 20 holding a mana potion chooses the basic attack, and with the potion AND mana it casts.
- [ ] #2 The same test for a melee class row shows no change (class row only, no new knob, freeze rule 3).
- [ ] #3 Live check (lane-lab): paired arm after the mana arm group reads (one change per arm group).
<!-- AC:END -->
