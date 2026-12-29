---
id: TASK-37
title: 'ladder-t1: Tidy tier: cards and wiring for what T1 still lacks'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-06T16:02:00Z'
updated_date: '2026-11-07T21:56:00Z'
labels:
  - bot
  - feature
  - ladder
  - T1
  - parked
milestone: m-22
dependencies: []
priority: low
ordinal: 37000
card: "ladder-t1"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/ladder-t1.md"
exclusive: []
contracts: []
result: "obsolete: T1 Tidy decision-point wiring belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 (docs/automation-unlocks.md). No work was done. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/adr/0034-no-live-questions.md; docs/adr/0036-idle-vs-play-balance.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

ADR 0016 tier T1 Tidy. docs/t0-slice.md: not wired and no witness test: t1.identify, t1.keep.kind. Wired: t1.repair, t1.tp.lost.

Done when: docs/ladder-t1.md: every T1 point with default, card text (what happened, what each answer does, the...; t1.identify and t1.keep.kind wired behind ladder.Active with the untrained default equal to today's...; go vet and go test -p 1 of changed packages; leakcheck 0; says verified live or not (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ladder-t1.md: every T1 point with default, card text (what happened, what each answer does, the default), call site and parity witness; tags V or U (obsolete: T1 Tidy decision-point wiring belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 (docs/automation-unlocks.md))
- [x] #2 t1.identify and t1.keep.kind wired behind ladder.Active with the untrained default equal to today's behaviour, tests on two builds (obsolete: T1 Tidy decision-point wiring belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 (docs/automation-unlocks.md))
- [ ] #3 go vet and go test -p 1 of changed packages; leakcheck 0; says verified live or not
<!-- AC:END -->
