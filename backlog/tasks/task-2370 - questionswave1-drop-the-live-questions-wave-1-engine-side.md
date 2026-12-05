---
id: TASK-2370
title: 'questionswave1: drop the live questions, wave 1 (engine side)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T22:00:00Z'
updated_date: '2026-12-05T22:00:00Z'
labels:
  - bot
  - feature
  - ladder
dependencies: []
priority: high
ordinal: 745370
card: "questionswave1"
branch: agent/questionswave1
no_milestone: "owner decision 2026-12-05 after the player questions review"
lane: next
verified: U
allow-adr: true
owns:
  - "backlog/tasks/task-2341*"
  - "backlog/tasks/task-2342*"
  - "backlog/tasks/task-2343*"
  - "backlog/tasks/task-2344*"
  - "internal/decide/"
  - "internal/ladder/"
  - "internal/env/tuning_ladder.go"
  - "internal/bot/death.go"
  - "internal/bot/goldsweep.go"
  - "internal/bot/thoughts.go"
  - "internal/bot/thoughts_test.go"
  - "internal/bot/askrepeat_test.go"
  - "internal/bot/funhooks_test.go"
  - "internal/watch/sim.go"
  - "internal/watch/bridge_test.go"
  - "internal/watch/golden_test.go"
  - "internal/watch/testdata/thoughts-confirm.json"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2drill/main.go"
  - "data/seeds/heldout.d/cardsoff.json"
  - "docs/probes/questions-evidence-2026-12-05.md"
  - "docs/probes/cardsoff-2026-12-05.md"
  - "docs/knobs.md"
  - "docs/t0-slice.md"
  - "docs/adr/0034-no-live-questions.md"
  - "docs/adr/README.md"
  - "docs/decisions.md"
evidence: "docs/design/player-questions-review-2026-12-05.md; docs/probes/questions-evidence-2026-12-05.md; docs/probes/cardsoff-2026-12-05.md"
result: "pending"
controls: "cardsoff arena arms: see docs/probes/cardsoff-2026-12-05.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decisions of 2026-12-05 (ADR 0034): drop the live questions. Wave 1 is the engine side: cards 2341 to 2344 and the decision record. The UI wave and cards 2345 to 2351 are not part of it (2345 returndecisions and 2346 rulesfreeze depend on the switch; 2350 qretire removes the code later). Done when: the four cards are ticked, ADR 0034 and the decisions index exist, and the arena smoke shows cards off does not drop kills of 8 beyond noise.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 hcparity (2341): softcore and hardcore decide the same in the decision data, data test over the rule-file universe
- [x] #2 qevidence (2342): docs/probes/questions-evidence-2026-12-05.md
- [x] #3 sheetisolation (2343): data test, no shared knob or point, counts printed
- [x] #4 cardsoff (2344): knob ladder.cards (0), two-class tests
- [ ] #5 arena smoke, 8 fresh seeds per arm per class registered before the run, kills of 8 cards off against cards on
- [x] #6 ADR 0034 and the decisions index
<!-- AC:END -->
