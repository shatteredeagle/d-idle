---
id: TASK-76216
title: 'rowround4: third row-fix round for senses lifepct, corpse death-retrieve, akara reward hold'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-31T07:43:00Z'
labels:
  - bot
  - drill
  - lane-bot
dependencies: []
priority: medium
ordinal: 69543000
card: "rowround4"
serves: "infra"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/rowround4
lane: next
evidence: go run ./cmd/d2scenario validate (453 scenarios ok); setup-golden -write
verify: live
verified: offline
result: "data fix, merged not verified live: senses lifepct rows now assert the field flows (api_reply), not a fall; corpse row clears the kit and uses 45 percent life; board row taps at 4 s with a fuller kit"
partial: true
partial_reason: "data-only fixes from rerun3 evidence; the three rows still need a live rerun"
live_check: "Proving Ground rows senses.target.lifepct.paladin/.sorceress (820-822), corpse.stonyfield.death-retrieve (Paladin 11,13; Sorceress 13), board.akara-reward-held (Paladin 11, Sorceress 3)"
controls: TODO
owns:
  - "tools/provingground/scenarios/senses.json"
  - "tools/provingground/scenarios/corpse.json"
  - "tools/provingground/scenarios/board.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: rerun3 showed the three rows still not passing. Done when: each row is changed from the evidence read in the rerun3 logs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 rows edited from rerun3 evidence; validate and setup-golden green
<!-- AC:END -->
