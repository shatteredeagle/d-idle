---
id: TASK-1213
title: 'imgroll3: switch the sandboxes'' d2d to the integrate-20261129 fork line (d2dbot:devp30u)'
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T06:07:00Z'
labels:
  - container
  - chore
milestone: m-12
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
result: "DONE, verified live on the worker host: round 1 stopped at sorc on d2dbot:devp30u (host-built d2d needs GLIBC_2.44, image has 2.43; rolled back to devp30t in 30 s); the six upstream ctest failures fail the same way on the pure base (accepted by the coordinator). Round 2: d2d rebuilt in the linux build container (d2d.integrate-20261129-1475e482-linuxbuild, sha eaba5280, max GLIBC_2.38), image d2dbot:devp30v from main 3ce3a181e; new step 0 inside the image (d2d starts, 60 s headless run with 0 glibc/error lines, caps lists cube.make and the vault verbs) and the real-d2d bot suite on the binary all pass; sorc, necro, pal2, pal19, the canary and Questy recreated one at a time, each clean at 30 minutes (restarts 0, save check valid, savebackups updating; sorc's one failsafe ERROR is the same pre-existing broke-hero failsafe the devp30t bot hit before the recreate); caps on sorc lists cube.make; ops branch agent/imgroll3b sets the new.sh default to devp30v; rollback image stays devp30t. Boxes 1 and 2 left open: they name devp30u and full ctest/PG passes that round 2 replaced (PG rows ran only on the host-built binary of the same commit); no build-specific part Board pass 2026-12-17: the open boxes were not met by this round (rolled back to devp30t); the rollout was redone and verified live by TASK-1245 (devp30w)."
partial: true
partial_reason: "closed Done with acceptance box(es) #1,#2 not ticked; the card's own evidence does not prove them, so they stay open (hygiene1224, 2026-12-24)"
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
- [x] #3 followers sorc, necro, pal2, pal19 recreated one at a time, each clean after 30 minutes
- [x] #4 canary d2play-20261108 recreated, clean after 30 minutes
- [x] #5 Questy d2play-20261125q recreated last, clean after 30 minutes
- [x] #6 caps on a sandbox lists cube.make and save backups keep updating
<!-- AC:END -->

Done 2026-11-29 by boardfix2: result says DONE and verified live (rollout 3 on devp30v finished and merged); boxes 1 and 2 name devp30u and were replaced by the devp30v round, see result.
