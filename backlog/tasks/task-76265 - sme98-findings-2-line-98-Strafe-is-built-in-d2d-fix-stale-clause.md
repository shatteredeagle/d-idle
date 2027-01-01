---
id: TASK-76265
title: 'sme98: findings-2 line 98, Strafe is built in d2d (fix stale clause)'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T01:52:00Z'
labels:
  - docs
  - chore
  - lane-decomp
dependencies: []
priority: low
ordinal: 69554000
card: "sme98"
serves: "upstream"
no_milestone: "decomp lane docs, no milestone"
branch: agent/sme98
lane: next
verified: U
result: "findings-2 line 98 corrected: Strafe is built in d2d (V read upstream main missiles.cpp: kStrafe do and start functions, strafe_reach); it spends no ammo and does not refuse at 0 ammo (ammomulti trace). Guided Arrow wording untouched. Not verified live."
evidence: "gh api raw components/game/fight/missiles.cpp on upstream main 2026-12-31: grep strafe lines 393-417, 663; docs/research/ammo-multishot-strafe-trace.md on agent/ammomulti"
owns:
  - "docs/sme/d2decomped-findings-2.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 02:11'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator request: doc conflict between findings-2 line 98 and the ammomulti trace (agent/ammomulti dc8d05f286). V read of upstream main components/game/fight/missiles.cpp: kStrafe do/start functions, strafe_reach.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Line 98 no longer says Strafe is not built; it says Strafe is built (do 12 / start kStrafe, tag V read upstream main) and cites docs/research/ammo-multishot-strafe-trace.md
- [x] #2 Only that clause changes; Guided Arrow wording left as it was
- [x] #3 preflight clean
<!-- AC:END -->
