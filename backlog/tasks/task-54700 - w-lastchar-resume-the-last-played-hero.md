---
id: TASK-54700
title: 'w-lastchar: resume the last played hero on the packaged app'
status: Deferred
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
verified: U
evidence: "merged via queue #2897 (commit 94c33c0, 2026-12-11); not verified live"
live_check: "bundle on the lab Mac or Windows PC: switch hero, restart the app; success = it reopens on active-char, not the first hero (test TestRunResumesLastPlayedHero already green)"
owns:
  - "deploy/d2d-container/**"
  - "cmd/didlebundle/**"
exclusive: []
contracts: []
result: "entrypoint.sh now finds the active-char hero's save in D2D_USER_DIR/save and <data>/save (the packaged app layout), so a restart resumes the last switched hero instead of the env (first) hero. Mac app: the launcher (cmd/didlebundle ActiveHero) now reopens on active-char instead of didle.json name (the first hero). Tests TestEntrypointActiveCharUserDirSave, TestRunResumesLastPlayedHero. Not verified on a Mac."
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
