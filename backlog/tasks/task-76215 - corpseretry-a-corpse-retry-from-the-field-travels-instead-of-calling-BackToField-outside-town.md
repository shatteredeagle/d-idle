---
id: TASK-76215
title: 'corpseretry: a corpse retry from the field travels instead of calling BackToField outside town'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T05:51:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-15
dependencies: []
priority: high
ordinal: 69542000
card: "corpseretry"
serves: "player:the hero fetches its body instead of failing a game restart"
branch: agent/corpseretry
lane: next
verified: U
result: "gotoDeathArea: a hero outside town travels (or is already there) instead of BackToField, so retries 2 and 3 no longer fail instantly. Merged, not verified live."
evidence: "go test -run corpse/recover/death ./internal/bot; TestRetrieveCorpseFromTheFieldSkipsBackToField"
owns:
  - "internal/bot/loop.go"
  - "internal/bot/corpsenav_test.go"
  - "internal/bot/corpsereset_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-31 06:08'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gotoDeathArea continues from the field when the hero is not in town
- [x] #2 offline test for two classes
<!-- AC:END -->
