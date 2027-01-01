---
id: TASK-54700
title: 'w-lastchar: resume the last played hero on the packaged app'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T04:10:00Z'
updated_date: '2026-12-15T20:55:00Z'
labels:
  - container
  - bug
  - lane-ship
dependencies: []
priority: high
ordinal: 54700000
card: "w-lastchar"
no_milestone: "held branch, queue after 0.1.8 group 1"
branch: agent/w-lastchar
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; platform: reopen when the packaged-app and UI release checklist (docs/live-checks.md) schedules the live run on the lab Mac or Windows PC"
verified: offline
evidence: "merge 94c33c0c7b on origin/main changed files under the card owns (git diff --name-only 94c33c0c7b^1 94c33c0c7b); drift.py code D before; board-drift-1229d"
live_check: "bundle on the lab Mac or Windows PC: switch hero, restart the app; success = it reopens on active-char, not the first hero (test TestRunResumesLastPlayedHero already green)"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "deploy/d2d-container/**"
  - "cmd/didlebundle/**"
exclusive: []
contracts: []
result: "merged, offline deliverable on main, no open box; closed by board-drift-1229d after a git check of the merge. Earlier result: entrypoint.sh now finds the active-char hero's save in D2D_USER_DIR/save and <data>/save (the packaged app layout), so a restart resumes the last switched hero instead of the env (first) hero. Mac app: the launcher (cmd/didlebundle ActiveHero) now reopens on active-char instead of didle.json name (the first hero). Tests TestEntrypointActiveCharUserDirSave, TestRunResumesLastPlayedHero. Not verified on a Mac."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: active-char was ignored when the save is not under instances/*/d2d or XDG. Done when: restart plays the last hero.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 entrypoint checks D2D_USER_DIR/save and data/save, test red before and green after
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): stays Verify, lane later. Live check: bundle on the lab Mac or Windows PC: switch hero, restart the app; success = it reopens on active-char, not the first hero (test TestRunResumesLastPlayedHero already green)
