---
id: TASK-75303
title: 'amaquiver: restock arrows at 40 percent and skip the trip budget for ammo'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-21T18:10:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75268
priority: medium
size: S
ordinal: 69175000
card: "amaquiver"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/amaquiver
lane: next
verified: U
result: "merged offline, not verified live: LowAmmo for a launcher is 40 percent of a full stack (data: gear.AmmoFor stack size), the ammo trip reason is no longer gold-gated (chores.go); thrown stacks keep a third; tests: gear TestAmmo/TestRestock (bow and crossbow), town TestAmmoTripAtFortyPercentWithoutGold (Amazon plus Sorceress)"
evidence: "go test -count=1 -p 1 ./internal/gear ./internal/town"
live_check: "lane-lab: earned Amazon run (card slclassrecert-data) with the ammo reason in the journal; quiver-empty events 0."
owns:
  - "internal/gear/ammo.go"
  - "internal/gear/gear_test.go"
  - "internal/town/chores.go"
  - "internal/town/ammo_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 9; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling restocks when no quiver is equipped or the quiver holds at most 40 percent (`TownOverrides.js:1299-1351`, 40 is `RepairPercent`, `Config.js:328`), checked before every attack call, not gold-gated (AMA C13, D2). Ours: reason `ammo` at 20 percent of a full stack and gold-gated (`internal/gear/ammo.go:Restock`, `internal/town/chores.go:129-131`); 6 of 24 CHEATED arena Amazon runs ended without a quiver (S, `docs/probes/amazon-andariel-2026-12-06.md`; direction only).

Metric: runs ending without a quiver (6 of 24 CHEATED arena to 0, direction only); an offline two-launcher test (bow Amazon plus one other launcher class).

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Files: `internal/gear/ammo.go` (`LowAmmo`, `Restock`), `internal/town/chores.go` (`add(true, "ammo", ...)` and `ammoPlan`). `internal/town/chores.go` is also owned by card manatripgate (TASK-75268): this card depends on it, start after it merges so the two never conflict. Do not add a knob: change the constant.

Done when: both tests above pass, `gofmt -l` is empty and `go vet ./internal/gear ./internal/town` is clean; the live box (quiver-empty events 0 on an earned Amazon run) stays open for the lab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 `go test -count=1 -p 1 ./internal/gear -run 'Ammo|Restock'` passes: `LowAmmo` (internal/gear/ammo.go:50, 20 percent today) is 40 percent of a full stack, and an Amazon with no quiver equipped gets a Restock purchase; tested for a bow row and one other launcher row (javelin or crossbow).
- [x] #2 `go test -count=1 -p 1 ./internal/town -run 'Ammo|Chores'` passes: the `ammo` chore reason (internal/town/chores.go:125-127, `ammoPlan` at :129-131) is raised at or below 40 percent without the trip-budget or gold gate; a class without a launcher (Sorceress) raises none.
- [ ] #3 Live check (lane-lab): earned Amazon run (card slclassrecert-data) with the ammo reason in the journal; quiver-empty events 0.
<!-- AC:END -->
