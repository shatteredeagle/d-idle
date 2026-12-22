---
id: TASK-75128
title: 'fkline: one fork line with upstream main, the runner and its two fixes'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-19T18:09:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies: []
priority: medium
ordinal: 69055000
card: "fkline"
branch: agent/fkline
lane: next
verified: U
controls: TODO
partial: true
partial_reason: "box 3: test_mpq fails on the read-only lab data dir (not this merge); box 5: dxwirelive has 17 differing blocks (golden or binary, the wirelive card decides)"
result: "Line didle/line-20261219 (tip d743b4336) on the private fork remote: sr-r3-levels (holds the runner line and scenario-runner) + sr-sessiontick + upstream 564b44792, merged, builds, 1037 of 1052 ctest pass, 14 skipped as before, 1 fails (test_mpq: read-only lab data, not this merge). scenario-run: events identical to sr-p5-proof; H lines moved by upstream 91cda415e (Foe::id in Monster::chase), proven by a control. dxwirelive NOT green: 17 blocks differ (18 on the default build). Not verified live: the Tyrael-door drill. See docs/probes/dx-fkline.md."
evidence: "docs/probes/dx-fkline.md; git ls-remote of the private fork remote; ctest and scenario-run runs named there"
owns:
  - "docs/probes/dx-fkline.md"
exclusive:
  - "fork-branch:didle/line-20261219"
contracts: []
remaining: "AC 3 test_mpq fails on the read-only lab data dir and AC 5 dxwirelive (TASK-75127, now Done) shows 17 differing blocks on the fork line; fork work, exclusive fork-branch:didle/line-20261219. (hygsweep 2026-12-22: no unmerged agent branch and not in the merge queue (hygiene in_progress_idle); set In Progress when work restarts.)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 11, NOW, 8 to 12 h. FORK WORK: done in the private d2d fork checkout on the exclusive branch; every commit is pushed to the fork's private remote the same day; no fork code or patch text enters this repo (this card owns only the record doc, which cites a commit only after git ls-remote shows it). Nothing posted to GitHub. Sonnet; Opus singly if no green build after one worker day (build plan K3). Lane label lab is the card filer's choice; the coordinator may change it. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a new line branch (never rewritten) = current runner line merged with upstream main of the day plus scenario-runner, sr-sessiontick (63100bb9e) and sr-r3-levels (b7887427d); merge, not replay
- [x] #2 dropped at the merge and listed: the fork's own itemgen commits and save writer copy that main now has (forkmap B1, B2); the Tyrael door takes main's version; its lab drill is a live box
- [ ] #3 builds; the fork's ctest set passes with test_world_determinism, the sr_* tests and the verb tests named in the record with results
- [x] #4 scenario-run reproduces the recorded world-tier digests of sr-p5-proof for both proof scenarios, or the record says which upstream change moved them (bisected)
- [ ] #5 dxwirelive passes on the build
- [x] #6 the four trigger greps of the plan (scenario runner, devctl option, --mod or -direct, new Event kinds) are run on upstream main and their results are in the record
- [x] #7 same-day push to the fork's private remote; tip hash in the record after git ls-remote
<!-- AC:END -->
