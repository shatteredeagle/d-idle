---
id: TASK-38
title: 'ladder-t2: Runner tier: urgency stage 2 and the unwired T2 points'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-06T16:02:00Z'
updated_date: '2026-11-07T21:56:00Z'
labels:
  - bot
  - feature
  - ladder
  - T2
  - parked
milestone: m-22
dependencies: []
priority: low
ordinal: 38000
card: "ladder-t2"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/ladder-t2.md"
exclusive: []
contracts: []
result: "obsolete: T2 Runner urgency stage 2 and the unwired T2 points belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 (docs/automation-unlocks.md). No work was done. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark). Earlier: paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
evidence: "docs/adr/0034-no-live-questions.md; docs/adr/0036-idle-vs-play-balance.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

ADR 0016 tier T2 Runner. Unwired per docs/t0-slice.md: t2.failstreak, t2.reset.game; urgency stage 2 (combat computes urgency instead of five fixed life bands, ADR 0016 staging note). The altar stays parked.

Done when: docs/ladder-t2.md: design of urgency stage 2 (inputs, bands, how it replaces the five life bands with...; t2.failstreak and t2.reset.game wired with the legacy default as untrained answer; parity tests on two builds; The altar is listed as parked with the reason; go vet and go test -p 1; leakcheck 0; says verified live or not (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ladder-t2.md: design of urgency stage 2 (inputs, bands, how it replaces the five life bands with equal default behaviour) with V or U tags (obsolete: T2 Runner urgency stage 2 and the unwired T2 points belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 ...)
- [x] #2 t2.failstreak and t2.reset.game wired with the legacy default as untrained answer; parity tests on two builds (obsolete: T2 Runner urgency stage 2 and the unwired T2 points belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 ...)
- [ ] #3 The altar is listed as parked with the reason; go vet and go test -p 1; leakcheck 0; says verified live or not
<!-- AC:END -->
