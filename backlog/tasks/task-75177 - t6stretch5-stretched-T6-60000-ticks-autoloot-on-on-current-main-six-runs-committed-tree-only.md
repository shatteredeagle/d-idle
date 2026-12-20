---
id: TASK-75177
title: >-
  t6stretch5: stretched T6 (60000 ticks, autoloot on) on current main, six runs,
  committed tree only
status: Done
assignee:
  - credit-runner
created_date: '2026-12-20T16:28:00Z'
updated_date: '2026-12-20T23:28:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 69095000
card: "t6stretch5"
branch: agent/t6stretch5
lane: next
verified: U
result: "verified live (headless d2d, seed 23, commit cfa3fa89d, six runs): RED only at the run end. 243 equal checkpoints, 383,131 to 383,716 identical records in every pair; run end now at the same tick 7263 in all six; first diverging place is the shutdown poll count at frozen tick 7263 (cmd use 7 vs state, cause S: Hand.Wait on a frozen clock). E vs F identical to the end. See docs/probes/sr-p5-t6-stretch5.md"
evidence: "worker host lab dir det-st5: run.sh, pair.sh s5 d2bot.s5 23 60000 40m 6, d2ddet compare outputs in the doc; clean tree cfa3fa89d"
controls: "1 claim: stretched T6 green on a clean main commit, label V. 2 event: 60,000 ticks reached, run ends with quit. 3 hero: fresh Sorceress Dety, no setup writes. 4 free: no gear gate. 5 seed 23 only, fresh state per run, six runs. 6 bot cfa3fa89d (d2bot sha256 d469c248), d2d P5 build; equal across runs. 7 headless lockstep, nice 19, PAR=1, load 14 to 44 recorded. 8 d2ddet compare, no hand stop. 9 can fail: earlier stretches were red with the same compare. 10 rule: identical to the end is green; else first diverging tick and cause."
owns:
  - "docs/probes/sr-p5-t6-stretch5.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review F5: the stretched T6 is green on no commit; stretch 3 ran a throwaway merge plus an uncommitted diff, one seed. Run on a clean checkout of origin/main (all six fixes merged: yieldclock, featsread, runendfreeze, waitpoll, keytick, journalfix), headless on the worker host, six runs, report equal checkpoints and the first diverging tick if any. The worker host is the owner's full-use grant; one run per core pair, nice 19.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Six stretched runs on a clean main commit named in the doc, compare output pasted
- [x] #2 Result states green or the first diverging tick and its cause (V or U)
<!-- AC:END -->
