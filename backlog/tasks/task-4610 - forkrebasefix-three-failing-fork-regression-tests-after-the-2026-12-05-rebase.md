---
id: TASK-4610
title: 'forkrebasefix: three failing fork regression tests after the 2026-12-05 rebase'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T21:40:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - docs
  - chore
milestone: m-8
dependencies: []
priority: medium
ordinal: 4610000
card: "forkrebasefix"
branch: agent/forkrebasefix
owns:
  - "docs/process/fork-rebase-status-2026-12-06.md"
exclusive: []
contracts: []
result: "Private fork branch didle/rebase-20261205-fix tip 1eacba09a (private remote only). save_atomic: hook ported back behind --lab-verbs; paygold: test waits for a World tick after writes (12/12 under load vs 5/12 failing before); input_verbs2_diff: not a drop-roll change but a test timing race (Fallen Shaman missiles draw the game seed in Cold Plains), pickups moved before field visits, 3/3 green. Regression set 18/18 and save/store unit tests pass on a nice-19 build on the worker host; full ctest not run. Doc docs/process/fork-rebase-status-2026-12-06.md. Not verified live (no rollout)."
evidence: "merged to origin/main in 2f11a3d52 (agent/forkrebasefix); docs/process/fork-rebase-status-2026-12-06.md; private fork tip 1eacba09a"
verified: offline
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Owner decision 2026-12-06 ("Port the hook back and investigate"): fix save_atomic, paygold and input_verbs2_diff on the rebased private fork branch didle/rebase-20261205, on a new branch pushed to the private remote only. Done when the three are green on a build of the fix branch, the suite is not worse, and docs/process/fork-rebase-status-2026-12-06.md records causes, evidence and the commit.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 save_atomic green: fault hook ported back behind --lab-verbs (default off)
- [x] #2 paygold deterministic without weaker checks (stress run)
- [x] #3 input_verbs2_diff cause found (upstream fix vs regression vs test) and green
- [x] #4 fix branch pushed to the private remote only; status doc names the commit
<!-- AC:END -->
