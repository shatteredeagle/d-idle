---
id: TASK-76245
title: 'uimacgoldfix: regenerate the macOS playcap parked golden and add the missing unlock_tree macOS golden'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-31T19:38:00Z'
labels:
  - watch
  - chore
  - lane-ui
dependencies: []
priority: low
ordinal: 69550000
card: "uimacgoldfix"
serves: "player:readable-hero"
no_milestone: "found by uiwordsmac Mac gate run 2026-12-31 (Mac gates red on two goldens, unrelated to uiwordsshort)"
branch: agent/uiwordsmac
lane: next
verified: U
owns:
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
partial: true
partial_reason: "card only, not started"
result: 'not started: card only'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
uiwordsmac control run (hero_section reverted) failed the same two tests, so they are pre-existing red on the Mac gate. Own window only, mac.sh.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 macOS goldens playcap_parked_60 (0.24% diff, cause unchecked) and unlock_tree (file missing) fixed on the lab Mac; Mac gates PASS
<!-- AC:END -->
