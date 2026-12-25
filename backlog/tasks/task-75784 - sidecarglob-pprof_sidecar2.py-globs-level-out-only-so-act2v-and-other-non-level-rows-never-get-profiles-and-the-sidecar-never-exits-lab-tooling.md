---
id: TASK-75784
title: 'sidecarglob: pprof_sidecar2.py globs level*/out only, so act2v and other non-level rows never get profiles and the sidecar never exits (lab tooling)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T11:29:00Z'
labels:
  - ops
  - bug
  - lane-lab
dependencies: []
priority: high
ordinal: 69379000
card: "sidecarglob"
branch: agent/sidecarglob
no_milestone: "fabletrack review TASK-75278 box 1, found live 2026-12-25"
lane: next
result: "fixed offline: sidecar globs */out/ (any row dir, pprof* excluded); 2 new tests (10 pass); not verified live"
evidence: "python3 -I tools/provingground/sidecar/test_sidecar.py: 10 tests OK"
partial: true
partial_reason: "live box #2 (act2v arm profile at 60 vmin, sidecar exit) needs a live arm"
verified: U
owns:
  - "tools/provingground/sidecar"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found live on arm SXS26738 (act2v.sorceress.r1.fresh-6738, GREEN, results.json landed 06:09): the wired sidecar (TASK-75782) started and was registered, but its pprof dir stayed empty and it was still alive 20 min after results.json (until ttl). Cause: tools/provingground/sidecar/pprof_sidecar2.py lines 54 and 58 glob only base + '/level*/out/*.bot.log' and '/level*/out/results.json'; run dirs of the act2v rows (and any non-level scenario id) are named act2v.*-SEED, so the sidecar finds no bot.log (no answer address, no 60-vmin profile, no stall trigger) and never sees results.json. Fix: glob the one run dir under the arm dir for any scenario id (e.g. '/*/out/'), keep pprof and pprof-rN excluded, add a test with an act2v-named run dir. Level rows (level.fresh-andariel-sorc-b, the 6114 arms) are not affected. Until fixed, fabletrack #1 has no valid sidecar read on act2v arms.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pprof_sidecar2.py finds the bot.log and results.json of an act2v.* run dir (test_sidecar.py covers a non-level run dir) and exits when results.json lands
- [ ] #2 A live act2v arm shows profile files in pprof at about 60 virtual minutes and no sidecar process after results.json
<!-- AC:END -->
