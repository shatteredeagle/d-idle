---
id: TASK-1213
title: 'imgroll3: switch the sandboxes'' d2d to the integrate-20261129 fork line (d2dbot:devp30u)'
status: In Progress
assignee:
  - live-agent
created_date: '2026-11-29T06:07:00Z'
labels:
  - container
  - chore
dependencies: []
priority: medium
ordinal: 571000
card: "imgroll3"
lane: now
ship: on
evidence: "docs/probes/image-rollout3-2026-11-29.md: per-sandbox 30-minute watch on devp30u, caps lists cube.make, save backups keep updating"
owns:
  - "docs/probes/image-rollout3-2026-11-29.md"
exclusive: []
contracts: []
result: "STOPPED at the first sandbox and rolled back (verified live on the worker host): step A showed all six upstream ctest failures (test_mpq, test_outdoor, paygold_d2d flaky, item_create_identified_d2d, coop_d2d, touch_controls_d2d) fail the same way on the pure base didle/rebase-20261128, so not regressions; sorc on d2dbot:devp30u could not start d2d (GLIBC_2.44 / GLIBCXX_3.4.36 not found: the integration d2d was built on the host, not in the linux build container) and was rolled back to devp30t in 30 s, healthy, save valid; the other five untouched; devp30u must be rebuilt with a -linuxbuild d2d under a new tag; no build-specific part"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the owner approved (2026-11-28) moving the sandboxes to the fork line didle/integrate-20261129 (rebase-20261128 + atomic save + itemgen fixes + cube make). Done when: the rebase round's open checks pass on the binary and all six sandboxes run devp30u clean, or the first regression is rolled back to devp30t and reported.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 step 0: upstream ctest, real-d2d bot suite, one PG fight row and one vendor row pass on the binary
- [ ] #2 image d2dbot:devp30u built from main with d2d.integrate-20261129-1475e4828
- [ ] #3 followers sorc, necro, pal2, pal19 recreated one at a time, each clean after 30 minutes
- [ ] #4 canary d2play-20261108 recreated, clean after 30 minutes
- [ ] #5 Questy d2play-20261125q recreated last, clean after 30 minutes
- [ ] #6 caps on a sandbox lists cube.make and save backups keep updating
<!-- AC:END -->
