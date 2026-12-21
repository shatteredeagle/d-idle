---
id: TASK-2350
title: 'qretire: retire the learning code and archive the question docs'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - bot
  - chore
  - ladder
  - lane-bot
dependencies:
  - TASK-2345
  - TASK-2346
  - TASK-2347
priority: low
ordinal: 744350
card: "qretire"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
lane: later
lane_note: "bclean-todo1 2026-12-20: kept To Do, lane next -> later. Owner-decided follow-up of ADR 0034 (no live questions, 2026-12-05), still unbuilt on main (V: files named in owns absent or unchanged); the owner's order of work (docs/decisions.md Current truth, 2026-12-14) puts the away digest and return-screen work after earned Act 1 and Act 2. Waits for returndecisions, rulesfreeze and sheettrim (all To Do)."
verified: U
owns:
  - "internal/decide/store.go"
  - "internal/decide/store_test.go"
  - "internal/decide/behaviour_test.go"
  - "internal/decide/repeat_test.go"
  - "internal/decide/catalogue.json"
  - "internal/watch/http_answer.go"
  - "internal/watch/glance_questions.go"
  - "internal/watch/glance_questions_test.go"
  - "internal/watch/cardtext.go"
  - "docs/t0-slice.md"
  - "docs/first-session.md"
  - "docs/research/decision-point-store-spec.md"
  - "docs/archive/t0-slice.md"
evidence: "docs/design/player-questions-review-2026-12-05.md (review, read-only; sections named in the description)"
result: "PROPOSAL from the player questions review of 2026-12-05, not started. Nothing is built or verified."
controls: "not a measurement yet: proposal card; the variable-control lines are filled when the card is pulled"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: After the switch, the return screen and the rule freeze have run on the canary, the thought, fade, streak and confirm code has no caller (review section 4.4). Proposal pending the owner's decision. Done when: the learning code is gone, the store still serves policies, defaults and the decision dataset, and the question docs are archived with stubs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Thoughts, fade, streaks, confirm and the answer endpoint removed; policy, default, Ask observer, Replay of old logs and the parity tests stay
- [ ] #2 Catalogue: points with no call site and no policy rule removed with a migration; point ids that old logs name still resolve to a text
- [ ] #3 Docs archived with git mv and one-line stubs, never deleted; proposed ADR 0016 amendment text handed to the coordinator (not written by the agent)
<!-- AC:END -->
