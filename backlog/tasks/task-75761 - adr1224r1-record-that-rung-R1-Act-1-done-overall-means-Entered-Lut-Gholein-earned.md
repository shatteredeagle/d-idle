---
id: TASK-75761
title: >-
  adr1224r1: record that rung R1 (Act 1 done overall) means Entered Lut Gholein,
  earned
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-24T21:01:00Z'
updated_date: '2026-12-24T21:33:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69369000
allow-adr: true
card: "adr1224r1"
no_milestone: "board work, backlog hygiene (owner 2026-12-24)"
branch: agent/adr1224r1
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; owner-read: reopen when the owner reads the doc or diff and gives a go"
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: owner reads the one-line diff); closed by board-drift-1229d after a git check of the merge. Earlier result: merged line in docs/decisions.md: act proven = next act entered, earned; R1 = Entered Lut Gholein. Not verified live (docs only); owner reads the diff."
evidence: "merge 5dde1ba80f on origin/main changed files under the card owns (git diff --name-only 5dde1ba80f^1 5dde1ba80f); drift.py code D before; board-drift-1229d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "owner reads the one-line diff"
started: 2026-12-24
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/decisions.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-24 (two messages): (1) An act is PROVEN, for a class, when the character ENTERS THE NEXT ACT (earned): Act 1 is proven when it enters Lut Gholein (rung R1 = Entered Lut Gholein), Act 2 when it enters Kurast Docks, Act 3 when it enters the Pandemonium Fortress, Act 4 when it enters Harrogath. Act 5 is earned when Baal is killed and the portal is entered (the end). A quest kill such as Radament is no longer the gate. Supersedes the 2026-12-23 reading (R1 = Act 2 entered + Radament done). The 2026-12-14 freeze (no Act 3-5 quest chains) is NOT lifted by this: it states the criterion only. (2) Act 1 is done overall when every class has been proven that way. One index line in docs/decisions.md in the existing format (one line, may be long); allow-adr is set on this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 decisions.md has one index line: 2026-12-24 owner: an act is proven when the class enters the next act, earned (Act 5: Baal killed and the portal entered); so R1 = Entered Lut Gholein (supersedes the 2026-12-23 11:09 reading 'Act 2 entered + Radament done'); docs/research/act2-verification-plan-2026-12-23.md rung R1 gets a status banner pointing at it only if the card also owns that file (it does not: say so)
- [ ] #2 Live check: owner reads the one-line diff (live check)
<!-- AC:END -->
