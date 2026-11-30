---
id: TASK-1140
title: 'fix15: review 15 H1-H3 and review 14 M4 (repair never under a live d2d, bounded hole hold, objective kit trip home, parked boss dungeon)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-28T11:47:00Z'
labels:
  - bot
  - bot-fix
milestone: m-21
dependencies: []
priority: medium
ordinal: 539000
card: "fix15"
lane: next
owns:
  - "cmd/d2bot"
  - "internal/bot"
exclusive: []
contracts: []
result: "H1, H2, H3, M4 fixed with must-fail tests on fakes (two classes each), not verified live. M2 and M3 (vaultkeep) NOT done: both change when a held record is released or a copy is filed and need a dupe/loss analysis this card had no time for. H3 walk home from a deep dungeon level is U live. Nothing build-specific: no skill, class or level literal; holeHoldMax (10 min) is a constant, no new knob."
partial: true
partial_reason: "merged on origin/main (e38c47593 Merge agent/fix15: fix15: save repair not under a ); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #5 M2 and M3 (vaultkeep) fixed; #6 H3 shown live: hero walks out of a dungeon approach level without a po"
merge_hash: "e38c47593"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: reviews 14 (M2-M4) and 15 (H1-H3) of 2026-11-28 found a save repair that could run under a live d2d, a silent unbounded hole hold, an objective-level kit hold with no way out, and a parked boss exclusion that covered one level. Done when: each has a must-fail test and the fix.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 H1: save repair is skipped while a d2d listens on the control socket (test, two classes)
- [x] #2 H2: hole hold is bounded and shows in status and ops status --why (test, two classes)
- [x] #3 H3: objective-level kit refusal without a portal makes a trip home due (fake test, two classes)
- [x] #4 M4: parked boss excludes its whole dungeon and survives an empty assessment (test, two classes)
- [ ] #5 M2 and M3 (vaultkeep) fixed
- [ ] #6 H3 shown live: hero walks out of a dungeon approach level without a portal
<!-- AC:END -->
