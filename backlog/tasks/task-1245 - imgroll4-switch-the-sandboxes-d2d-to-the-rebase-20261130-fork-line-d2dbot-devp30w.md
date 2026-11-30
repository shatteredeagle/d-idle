---
id: TASK-1245
title: 'imgroll4: switch the sandboxes'' d2d to the rebase-20261130 fork line (d2dbot:devp30w)'
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T16:16:00Z'
labels:
  - container
  - chore
dependencies: []
priority: high
ordinal: 588000
card: "imgroll4"
branch: agent/imgroll4d
lane: now
ship: on
evidence: "docs/probes/image-rollout4-2026-11-29.md: step 0 on the binary and in the image, per-sandbox 30-minute watch on devp30w, caps lists cube.make, save backups keep updating"
owns:
  - "docs/probes/image-rollout4-2026-11-29.md"
exclusive: []
contracts: []
result: "DONE, verified live on the six sandboxes: all six (sorc, necro, pal2, pal19, canary d2play-20261108, Questy last) run d2dbot:devp30w (d2d 6a0e3d85, fork line didle/rebase-20261130 tip d7e6d7769), each clean after a 30-minute watch (healthy, 0 restarts, boot.pid on the boot process, release unchanged or an autodeploy deploy that passed its watch, xp rising, 0 ERROR, 0 SAVE FAILED, save check valid, backups updating), no rollback; vault tabs on in pal19, necro, pal2 (/api/vault 401, ops vault check 0 findings) after each recreate. Step 0: vendor row GREEN, image checks PASS; the fight row combat.point-spell-hits stays RED and was WAIVED by the coordinator as a fragile one-cast gate (criterion 1 therefore not ticked); the alternate fight row was skipped (no slot within 15 minutes). Ops branch agent/imgroll4 commit 6181bcc: new.sh devp30w, current-line and carried.txt (130 files, 12 topics) on didle/rebase-20261130, runbook rollback line. No build-specific part"
updated_date: '2026-11-30 00:22'
partial: true
partial_reason: "merged on origin/main (c036fd40d Merge agent/imgroll4d: Merge branch 'main' into im); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #1 Step 0: PG fight and vendor rows GREEN on d2d.rebase-20261130-d7e6d776"
merge_hash: "c036fd40d"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: rollout of the fork rebase round 2026-11-30 (docs/probes/fork-rebase-20261130.md) to the sandboxes, coordinator brief 2026-11-29. Done when: all six sandboxes run devp30w clean, or the first regression is rolled back to devp30v and reported.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Step 0: PG fight and vendor rows GREEN on d2d.rebase-20261130-d7e6d776-linuxbuild; image d2dbot:devp30w loads d2d, 60 s headless run clean, caps lists cube.make and the vault verbs
- [x] #2 All six sandboxes run devp30w clean after a 30-minute watch each, or the first regression is rolled back to devp30v and reported
- [x] #3 Vault tabs knob loot.vaultTabs still on and the vault API answering in pal19, necro and pal2 after the recreate
- [x] #4 Ops branch agent/imgroll4: new.sh default devp30w, tools/fork/current-line and carried.txt on didle/rebase-20261130
<!-- AC:END -->
