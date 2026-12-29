---
id: TASK-655
title: 'survhold3: starved caster yield, risk route closed at the k limit, holdout 3'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-18T22:46:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 325000
card: "survhold3"
evidence: "merge ee4e898500 on origin/main changed files under the card owns (git diff --name-only ee4e898500^1 ee4e898500); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "Sorceress 3-seed screen and 2 more Paladin seeds on the builder long lane, writes after start 0"
owns:
  - "internal/survival"
  - "docs/probes/survival-holdout3-2026-11-18.md"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (Sorceress 3-seed screen and 2 more Paladin seeds on the builder long lane, writes after start 0); closed by board-drift-1229d after a git check of the merge. Earlier result: Risk route closed at the k limit (riskMaxK) and caster yieldMinMinutes/starveValueMul as data, must-fail tests on two builds; Sorceress seeds 101/103 re-run on the builder (103 recovered: margin 22.9k against legacy 16.9k; 101 12.0k against 16.1k; writes after start 0): INCONCLUSIVE with 2 pairs; seed 107 and the Paladin waves not run (builder yielded to merge gates); no default changed closecards3 Remaining (live): #2 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Sorceress 3-seed screen and 2 more Paladin seeds on the builder long lane, writes after start 0. Backlog cleanup 2026-12-20 (bclean-verify1): Deferred. Risk route closed at the k limit and caster yield data are merged with must-fail tests on two builds."
lane: "parked"
lane_note: "survival holdout 3 (Sorceress 3-seed screen, 2 more Paladin seeds on CHEATED heroes) is parked with the zone model (bot.zoneModel 0); unfreeze: the SL-aligned arm is measured worse on deaths or the owner asks for it"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Risk route closed at k limit and caster yield/starve data fields, must-fail tests on two builds
- [ ] #2 Sorceress 3-seed screen and 2 more Paladin seeds on the builder long lane, writes after start 0
- [x] #3 docs/probes/survival-holdout3-2026-11-18.md with per-class verdict
<!-- AC:END -->
