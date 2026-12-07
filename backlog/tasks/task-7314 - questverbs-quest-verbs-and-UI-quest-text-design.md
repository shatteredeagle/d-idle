---
id: TASK-7314
title: 'questverbs: quest talk verbs in the fork and quest text in the UI (design)'
status: In Progress
assignee:
  - pro-runner
created_date: '2026-12-07T14:40:00Z'
updated_date: '2026-12-07T14:40:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 734100
card: "questverbs"
no_milestone: "owner decisions 2026-12-07 (chat): NPC quest dialogue by a d2d verb, quest text in our UI"
branch: agent/questverbs
lane: next
verified: U
owns:
  - "docs/design/quest-verbs-and-ui-text-2026-12-07.md"
evidence: ""
result: ""
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decisions 2026-12-07: replace the click-based NPC quest dialogue (accept, hand-in, reward claim) with a d2d control verb, and move almost all quest text out of the game into our UI. Done when: the design doc names the verb surface with engine facts tagged, what the game window shows, the UI side and where its text comes from at run time, a migration plan with the click path as fallback, risks, and a card breakdown; and, if the engine side is small and safe, the verb exists on a private fork branch with a test.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 docs/design/quest-verbs-and-ui-text-2026-12-07.md: verb surface, game window, UI text source, migration, risks, card breakdown
- [ ] #2 Fork verb on a private branch with a test, pushed to the private remote the same day, or the blockers listed
<!-- AC:END -->
