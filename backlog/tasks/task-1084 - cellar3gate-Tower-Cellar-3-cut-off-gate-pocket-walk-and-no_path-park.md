---
id: TASK-1084
title: 'cellar3gate: Tower Cellar 3 cut-off gate, pocket walk and no_path park'
status: Verify
assignee:
  - live-agent
created_date: '2026-11-28T00:25:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 519000
card: "cellar3gate"
lane: later
owns:
  - "internal/nav/exit.go"
  - "internal/nav/cellar3gate_test.go"
  - "internal/questboard/"
  - "docs/probes/cellar3-gate-capture.md"
exclusive: []
contracts: []
result: "Synthetic Tower Cellar 3 fixture (two maps) reproduces the logged cut-off: the pocket click was refused by the mouth gate and dropped; pocketTarget now prefers a clickable cell, errors carry cause=cut_off|exit_trigger, the board parks no_path. Offline only; real grid capture is an open live checklist (U). Remaining (live): AC 3 capture the real Tower Cellar 3 grid (checklist in docs/probes/cellar3-gate-capture.md). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Real Tower Cellar 3 grid captured live (checklist in docs/probes/cellar3-gate-capture.md). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
partial: true
partial_reason: "merged on origin/main (1542a59b7 Merge agent/cellar3gate: cellar3gate: leave the po); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 Real Tower Cellar 3 grid captured live (checklist in docs/probes/cella"
merge_hash: "1542a59b7"
live_check: "capture the real Tower Cellar 3 grid on a lab hero by the checklist in docs/probes/cellar3-gate-capture.md and replay it through the nav test; success = no cut-off park and the pocket click is accepted"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: Doofer parked the Countess chunk twice on a cut-off gate in Tower Cellar 3. Done when: the fixture passes and the park says no_path with the exit and cause.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The pocket walk avoids clicks the mouth gate refuses (two synthetic maps, must-fail pair)
- [x] #2 A chunk that fails on a no-path with a cause parks as no_path with the exit and cause
- [ ] #3 Real Tower Cellar 3 grid captured live (checklist in docs/probes/cellar3-gate-capture.md)
<!-- AC:END -->

remaining: Real Tower Cellar 3 grid captured live (checklist in docs/probes/cellar3-gate-capture.md). (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 20786 days (limit 3), not in the merge queue; set In Progress when work restarts.)
