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
result: "STOPPED at step 0, not rolled out (verified on the worker host, no sandbox touched): real-d2d bot suite PASS, PG combat.point-spell-hits and town.resupply GREEN, upstream ctest 6 of 657 fail (test_mpq, test_outdoor, paygold_d2d, item_create_identified_d2d, coop_d2d, touch_controls_d2d; 3 of the 4 python ones fail on the sandbox d2d too); image d2dbot:devp30u built, unused; no build-specific part"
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
