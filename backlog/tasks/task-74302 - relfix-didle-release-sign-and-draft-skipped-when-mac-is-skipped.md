---
id: TASK-74302
title: 'relfix: didle-release sign and draft skipped when mac is skipped'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T05:47:00Z'
labels:
  - ops
  - bug
  - lane-ship
milestone: m-10
dependencies: []
priority: medium
ordinal: 68718000
card: "relfix"
branch: agent/relfix
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
verified: offline
live_check: "dispatch didle-release with the Mac job skipped (dry run): success = the sign and draft jobs still run after build"
owns:
  - ".github/workflows/didle-release.yml"
  - "tools/didle-gate-check_test.sh"
exclusive: []
contracts: []
result: "sign and draft now run after build when mac is skipped (S: from run 48937721000 jobs vs dry-run 48473981981; not redispatched yet)"
evidence: "merged to main, merge commit 007566517 (board-close sweep 2026-12-17: status from the card and git, no new run)"
board_note: "agent/relfix card merged to origin/main (e4253bb830, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on a tag push mac and mac-sign are skipped, so sign and draft (no status function) were skipped too. Done when: their if carries !cancelled() and the build/sign results.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 sign and draft if: carry !cancelled() and needs result success
- [x] #2 gate-check test fails on the old file
<!-- AC:END -->
