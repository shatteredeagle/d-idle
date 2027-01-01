---
id: TASK-76329
title: 'spendcap6: quests.spendCapFails default 12 to 6 (owner popup 2026-12-10), value only'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T20:21:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 69565000
card: "spendcap6"
serves: "player:quest-spend-cap"
no_milestone: "audit Q5, owner accepted 2027-01-02"
branch: agent/spendcap6
lane: next
verified: U
result: "quests.spendCapFails default 6 (was 12), value only; knobs 1 before / 1 after, paths unchanged. Proof: TestSpendCapFailsDefaultIsSix FAILS on main, passes here (go test -p 1 -run SpendCapFails ./internal/env). Merged, not verified live."
evidence: "go test -p 1 ./internal/env ./tools/knobdump ./internal/questboard; tools/preflight-local.sh"
owns:
  - "internal/env/tuning_quests.go"
  - "internal/env/spendcap_test.go"
  - "docs/knobs.md"
  - "release/gates.json"
exclusive: []
contracts: []
updated_date: '2027-01-01 21:45'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-10 23:12 popup: the optional-quest spend cap gives up after 6 failed attempts; code had 12 (bosscap TASK-50901). Value only, knob freeze respected: knobs before 1, after 1; paths before/after unchanged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 default is 6 in code and docs/knobs.md, no new knob, unit test fails before and passes after
<!-- AC:END -->
