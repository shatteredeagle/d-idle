---
id: TASK-75582
title: 'act2rows1: Act 2 R1 rows (Paladin from earned act2 entry save, Sorceress fresh, Sorceress vitfirst control) and seeds 6700-6707'
status: Deferred
assignee:
  - live-agent
created_date: '2026-12-23T16:10:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 69307000
card: "act2rows1"
no_milestone: "board work, plan act2-verification-plan-2026-12-23"
branch: agent/act2rows1
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
verify: live
verified: offline
result: rows and seeds only; earned runs by lane-lab. Rows act2v.paladin.r1.from-earned-save (from_save pal-earned-act2-entry, 6700-6703), act2v.sorceress.r1.fresh (sololeveling_sorceress_start, 6704-6707), act2v.sorceress.r1.from-vitfirst-save (control, not R1 evidence). Not verified live; farm gate wording cleared:radament=done is U
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab earned runs of the R1 rows on seeds 6700-6707, writes after start 0"
started: 2026-12-23
controls: TODO
owns:
  - "tools/provingground/scenarios/act2verify.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "data/seeds/heldout.d/act2verify.json"
exclusive: []
contracts: []
evidence: "d2scenario validate ok 441; go test -p 1 ./internal/scenario ./cmd/d2scenario ok; setup-golden -write; effcfg --app --check 91c76e41246d; merge e2eec15b6d of agent/act2rows1 on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Night-1 package of docs/research/act2-verification-plan-2026-12-23.md section 6. Rows and seeds only; earned runs by lane-lab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows act2v.paladin.r1.from-earned-save (6700-6703), act2v.sorceress.r1.fresh (6704-6707), act2v.sorceress.r1.from-vitfirst-save (control) validate
- [x] #2 Seeds registered in data/seeds/heldout.d/act2verify.json before any run
- [x] #3 setup-banked.tsv regenerated, tiers.json rows, preflight clean
- [ ] #4 Live check: lane-lab earned runs of the R1 rows on seeds 6700-6707, writes after start 0 (live check)
<!-- AC:END -->
