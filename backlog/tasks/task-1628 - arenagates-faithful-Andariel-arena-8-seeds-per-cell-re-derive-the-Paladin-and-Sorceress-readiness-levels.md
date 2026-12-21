---
id: TASK-1628
title: 'arenagates: faithful Andariel arena, 8 seeds per cell, re-derive the Paladin and Sorceress readiness levels'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-04T18:01:00Z'
labels:
  - bot
  - probe
  - lane-lab
  - parked
dependencies: []
priority: low
ordinal: 735000
card: "arenagates"
no_milestone: "follow-up of testreview and arenarun, same milestone family"
branch: agent/arenagates
lane: parked
evidence: docs/probes/arena-gates-2026-12-04.md
verified: U
result: "PARTIAL. Arena made faithful (tier kit by level, Sorceress T10 rev 2 with Greyform and the Energy to Strength move, potions after the pack clear via pre.kit_extra, purse 3000, full life after the points, per-seed runs, runner verdict, VOID rules, Clopper-Pearson gate); two defects of the 2026-12-03 arena found and fixed (consumables wiped by the tier clearinv, hero started at 30 percent life). Seeds 501-508 pre-registered. Sweeps (336 runs) started on the lab and were still running at hand-over; no gate derived yet. Not verified in the live game; CHEATED setup, direction plus readiness only under the owner rule in docs/process/boss-arena.md."
owns:
  - "cmd/d2scenario/bossarena.go"
  - "cmd/d2scenario/bossarena_test.go"
  - "cmd/d2scenario/arenastats.go"
  - "cmd/d2scenario/arenastats_test.go"
  - "tools/provingground/bossarena.sh"
  - "data/gearTiers/sorceress.json"
  - "data/gearTiers/paladin.json"
  - "data/seeds/heldout.json"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/scenario/geartier_test.go"
  - "internal/scenario/setup_test.go"
  - "docs/probes/arena-gates-2026-12-04.md"
  - "docs/process/boss-arena.md"
  - "tools/provingground/golden/setup-played.tsv"
  - "cmd/d2scenario/seed_test.go"
  - "cmd/d2scenario/run.go"
  - "tools/provingground/scenarios/loadout-atk.json"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. The cheated-arena re-derivation of the Andariel readiness levels (owner 2026-12-04) is overtaken by the owner order of 2026-12-17 (align to SoloLeveling, earned runs decide: docs/decisions.md 2026-12-17 line; Paladin earned kills docs/probes/earned-andariel-f6140-2026-12-18.md). The 336-run sweep was never written up (docs/probes/arena-gates-2026-12-04.md section 5 empty). Unpark when an earned recert shows an SL gate level wrong for a class and an arena read is wanted as direction."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-04: re-derive the Andariel readiness numbers from a faithful boss arena with at least 8 independent seeds per cell. Controls checklist (testreview section C): see the probe doc, section Controls. Done when the probe doc carries the recommended rows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fidelity audit of the arena setup per class (V, code and one logged setup) written in the probe doc; rows fixed by data
- [x] #2 Seeds 501-508 and the pass rule pre-registered in data/seeds/heldout.json before any sweep run
- [ ] #3 Paladin and Sorceress sweeps run, runner-judged, 8 seeds per cell, VOID reruns unchanged
- [ ] #4 Report per cell with Clopper-Pearson intervals, derived gates, comparison with the current rows
- [x] #5 docs/process/boss-arena.md states the owner rule for arena readiness evidence
- [x] #6 checks clean: preflight-local, ownscheck, backlog, contracts, seeds check, leakcheck, go tests
<!-- AC:END -->

remaining: Paladin and Sorceress sweeps run, runner-judged, 8 seeds per cell, VOID reruns unchanged; Report per cell with Clopper-Pearson intervals, derived gates, comparison with the current rows. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 3 days (limit 3), not in the merge queue; set In Progress when work restarts.)
