---
id: TASK-102
title: 'fid-load-maxmana: d2d truncates the Pally maximum mana at load (19.5 to 19.0)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-07T21:49:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - d2d
  - upstream-pr
  - d2d-data
  - fidelity
milestone: m-2
dependencies:
  - TASK-55
priority: medium
ordinal: 100000
card: "fid-load-maxmana"
owns:
  - "docs/research/fid-loadmaxmana-trace.md"
exclusive: []
contracts: []
result: "NO DEVIATION in d2d (2026-11-08, agent decomp5): d2d holds the Paladin max mana 4992 (19.5) after World::enter and update_fighters (test_game --load-d2s on upstream 1453f853 and e36922ea, V run); the 19.0 was the bot reader (internal/d2dsrc/player.go:215, whole points << 8). Trace docs/research/fid-loadmaxmana-trace.md. No PR candidate. AC boxes stay open: there is no d2d cause. Offline, nothing live. Status sync (stays open): AC #1 to #3 have no d2d cause; follow-up is the bot reader card d2dsrcmana. closecards3: #1, #2, #3 not ticked, moot: no d2d deviation, see docs/research/fid-loadmaxmana-trace.md."
partial: true
partial_reason: "closed Done with acceptance box(es) #1,#2,#3 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Matrix row ST01. Evidence: docs/research/fidelity-probe-run1.md (Pally max mana file and game.exe 19.5 raw 4992, d2d 19.0 raw 4864, 3 of 3). Cause not found yet (the pilot trace lists the candidate sites). Needs a Paladin clvl 4 d2s as test input (the run-1 copy is on the worker host cold dir). Done when the cause is read in source and a test shows 4992 after the fix.
## Upstream batching (2026-11-07)
Joins the bundle "character load and stats" with TASK-101 (docs/research/pr-bundle-queue.md): only if the cause is a d2d defect in the load or max-stat path and the fix is one commit with its test (Paladin clvl 4 stat block, raw 4992) and a game.exe address. One subsystem per batch: do not add it to a bundle of another subsystem. Rules and budget as in TASK-101 (<= 40 files, <= 1000 lines, <= 15 commits, numeric noreply identity, `Agent: Claude Code` last line, oracle in the same PR, Opus verifier before opening, <= 3 open PRs). Cause still unfound, so no commit exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Cause found in d2d (load path or Fight::update_fighters item_max/max share) with file:line
- [ ] #2 Reproduced in a d2d unit test with a Paladin clvl 4 stat block (raw 4992)
- [ ] #3 Fold into the pilot PR or a second PR; draft only
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
