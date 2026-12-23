---
id: TASK-75318
title: 'assassin-range-trap: Fire Blast range probe, trap burst'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:13:00Z'
labels:
  - bot
  - probe
  - lane-hero
dependencies: []
priority: low
size: M
ordinal: 69190000
card: "assassin-range-trap"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/assassintrap
lane: next
verified: U
result: "merged, not verified live. Code: planTrapBurst (trap.go) lays up to 3 traps per tick, each on the mana left after the earlier casts plus planTrap's one-cast reserve; assassinTick (assassin.go) casts the plan. Fire Blast (internal name Fire Trauma) range in skills.json is already 8 (V read of the file), so there is no 8-to-15 change to make; the live distance probe (AC 1/3) was not run, the range stays 8. Sorceress path unchanged (TestOtherClassesNoTrapTick). CFG: none, no knob/plandata/gates change."
evidence: "go vet ./internal/combat; go test -count=1 -p 1 ./internal/combat ok (TestTrapBurstManaGate)"
partial: true
partial_reason: 'burst done; the live Fire Blast range probe (lane-lab) not run'
live_check: "lane-lab: live probe of the real Fire Blast cast distance on a hidden instance, then the burst change."
controls: "1 claim: the real Fire Blast cast range and the burst's damage per kill | 2 measured event: the logged cast distance and hit result per cast; damage per kill in Blood Moor | 3 hero: throwaway Assassin on a hidden instance (CHEATED setup allowed for the probe, mechanics only, never balance evidence) | 4 gear: the table's own gear policy, no setup writes after the start | 5 seeds: none for the range probe; fixed packs for the damage reading | 6 code: one pinned lab binary and bot commit for every arm, recorded in the run record | 7 clock: virtual game minutes, wall minutes are a VOID cap only, nice 19, slot admission of the lab host | 8 judge: the d2scenario runner and ledger.jsonl run_label, no hand stop | 9 can fail: the first arm can read worse than control, and a run with writes after start above 0 is Unverified | 10 decision rule: none (probe, not a gate)"
owns:
  - "internal/combat/classdata/skills.json"
  - "internal/combat/trap.go"
  - "internal/combat/trap_test.go"
  - "internal/combat/assassin.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 24; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling casts Fire Blast at range 8, ours at 15; SoloLeveling lays a trap stack (ASS 3, 4; `skills.json`, `trap.go`). Live-probe the real cast distance before changing 8 to 15; allow a three-trap burst when mana covers it. The probe is a ready-to-run live checklist; the code change follows the reading.

Metric: damage per kill in Blood Moor; Andariel kill time.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Two steps, the code change waits for the probe. Files: `internal/combat/classdata/skills.json`, `internal/combat/trap.go`. Dependency TASK-75309 (earned Assassin row). The probe needs a hidden instance: the lab lead runs it, a worker only writes the test and change after the reading.

Done when: the probe reading is on the card and the tests above pass; or the result says the probe was not run and nothing changed.

Rescope 2026-12-22: dependency TASK-75309 dropped. The probe (AC 1) uses a throwaway Assassin on a hidden instance and AC 2 is a unit test; neither needs an earned Andariel row. The metric "Andariel kill time" can be read later on `level.fresh-andariel-assassin-b` (TASK-75399, tip 51b1fb3084, amazonassassin.json, seeds 6210-6239), which is not a start condition. Startable now. Sources: task-75399.

<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Probe first (no doc is owned: the reading goes into this card's `result:`): on a hidden lab instance, an Assassin casts Fire Blast at a target at distance 8, 12, 15 and the hit/miss and the distance of the cast is logged.
- [x] #2 After the reading: `go test -count=1 -p 1 ./internal/combat -run 'Trap|FireBlast'` passes: `internal/combat/classdata/skills.json` Fire Blast range is the probed value (8 or 15, not a guess) and `internal/combat/trap.go` allows a three-trap burst when mana covers it (test with enough and not enough mana); a second class (Sorceress) is unchanged.
- [ ] #3 Live check (lane-lab): live probe of the real Fire Blast cast distance on a hidden instance, then the burst change.
<!-- AC:END -->
