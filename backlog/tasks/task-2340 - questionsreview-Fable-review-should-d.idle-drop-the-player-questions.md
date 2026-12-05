---
id: TASK-2340
title: 'questionsreview: Fable review, should d.idle drop the player questions'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-05T21:00:00Z'
labels:
  - docs
  - research
  - ladder
dependencies: []
priority: high
ordinal: 744340
card: "questionsreview"
no_milestone: "player questions review 2026-12-05, pending the owner's decision"
branch: agent/questionsreview
lane: now
verified: V
owns:
  - "docs/design/player-questions-review-2026-12-05.md"
  - "backlog/tasks/task-2341 - hcparity-softcore-and-hardcore-decide-the-same-in-the-decision-data.md"
  - "backlog/tasks/task-2342 - qevidence-answer-rates-from-the-session-records-at-hand.md"
  - "backlog/tasks/task-2343 - sheetisolation-policy-rows-share-no-knob-and-no-point-data-test.md"
  - "backlog/tasks/task-2344 - cardsoff-one-switch-no-question-card-opens-policy-then-default.md"
  - "backlog/tasks/task-2345 - returndecisions-return-screen-what-I-decided-in-place-of-missed-questions.md"
  - "backlog/tasks/task-2346 - rulesfreeze-learned-rules-frozen-mapped-to-policy-where-exact-told-once.md"
  - "backlog/tasks/task-2347 - sheettrim-visible-policy-sheet-cut-to-the-vetted-rows-proof-row-each.md"
  - "backlog/tasks/task-2348 - onedial-one-risk-dial-in-place-of-survival-dial-stance-and-retreat.md"
  - "backlog/tasks/task-2349 - setuppicks-plan-and-objective-picks-from-vetted-lists-imbue-as-an-order.md"
  - "backlog/tasks/task-2350 - qretire-retire-the-learning-code-and-archive-the-question-docs.md"
  - "backlog/tasks/task-2351 - noadvice-no-better-or-worse-line-and-no-Worth-making-advice.md"
evidence: "docs/design/player-questions-review-2026-12-05.md: catalogue v4 read (26 points, 9 with a bot call site), policy sheet counted (16 rows, 53 visible options), hardcore branches listed with file and line, t0drill and first-session numbers cited, six web pages opened and listed"
result: "Review written, read-only: no code, decision data or contract changed; nothing run against a game. Verdict: drop fight questions, finish and shrink the policy sheet for chores, the hero decides and reports run-level calls, real preferences stay as picks and orders. Softcore and hardcore differ in the decision data today (hc in every context key, four risk tables, one default). Eleven proposal cards TASK-2341 to 2351 (To Do, not pulled). Six questions for the owner at the end of the doc. Not verified: anything live; the number of saves with learned rules; row independence of the sheet."
controls: "read-only review: repository files at 09c1ff589, two JSON counts run locally, web pages listed in the doc; no run, no cheat, no game"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner proposes to drop the d.idle player-facing questions and asked for a review before deciding (2026-12-05). Done when: the review doc has the case for keeping, a verdict per bucket, the engineering verdict with the hardcore findings, proposal cards in order and the questions for the owner. Consumer: cardsoff (TASK-2344).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/design/player-questions-review-2026-12-05.md: ten-line summary, the case for keeping first, verdict per bucket, engineering verdict, risks, migration order
- [x] #2 Hardcore branching found and listed with files; softcore and hardcore parity proposed as TASK-2341
- [x] #3 Proposal cards TASK-2341 to 2351 written (To Do, not pulled); no code or decision data changed
- [x] #4 Questions for the owner listed at the end of the doc
<!-- AC:END -->
