---
id: TASK-76062
title: 'amasupply: why the Amazon plays with no arrows (empty quiver, not a missing bind)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T10:52:00Z'
labels:
  - bot
  - research
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69470000
card: "amasupply"
serves: "bot-pilot"
branch: agent/amasupply
lane: next
verified: U
result: "The 'no bound attack skill' line is the ammo gate (gear.SkillUsable: quiver empty), 99.8 percent at ammo 0 on arm 129381; the Amazon is broke and out of arrows, not unbound. Dark knob town.ammoFirst already exists; proposed one arm test town.ammoFirst=1 on level.fresh-andariel-amazon-b. Not verified live; no play code changed."
evidence: "zstdcat of arm 129381 bot log (counts in docs/research/amazon-ammo-gate-2026-12-28.md); source reads of fight.go, gearcheck.go, gear.go ammoProblem, supplypolicy.json; tools/preflight-local.sh"
owns:
  - "docs/research/amazon-ammo-gate-2026-12-28.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 10:55'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Investigation for the coordinator's competence-floor request (KEEP READY). Read-only; the lab runs the arm test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Research note names the code path behind 'no bound attack skill' on the Amazon arms and the resupply loop, with log evidence
- [x] #2 ONE proposed data change with an arm test for the lab, play code untouched
<!-- AC:END -->
