---
id: TASK-36
title: 't0fight: engineered drill for a fight-time question and a learned answer'
status: Done
assignee:
  - live-agent
created_date: '2026-11-06T16:02:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - bot
  - drill
  - ladder
  - T0
  - parked
  - lane-lab
milestone: m-14
dependencies: []
priority: low
ordinal: 36000
card: "t0fight"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/t0fight.md"
  - "internal/drill/t0fight.go"
  - "internal/drill/t0fight_test.go"
  - "cmd/d2drill/t0fight_lab.go"
exclusive: []
contracts: []
result: "obsolete: a fight-time question drill with a learned answer belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 (docs/automation-unlocks.md). No work was done. Closed by backlog cleanup 2026-12-20 (bclean-deferred-dark)."
evidence: "docs/adr/0034-no-live-questions.md; docs/adr/0036-idle-vs-play-balance.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Closes TASK-21 AC 2 and 3 for the fight points: docs/probes/t0drill.md says live acceptance is met for the town points only. A fresh clvl 1 hero cannot reach an elite or low life by itself, so the setup writes before runstart.

Done when: Drill sets up low life or an elite pack by SETUP writes before d2cheat runstart; no gameplay write after...; A fight-time question opens mid-fight and is answered in the field; the hero keeps fighting while it is...; A second run after a learned answer behaves differently (rulesLearned > 0 and the action changes) on two... (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Drill sets up low life or an elite pack by SETUP writes before d2cheat runstart; no gameplay write after the start; record says 'writes after start: 0' (obsolete: a fight-time question drill with a learned answer belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 ...)
- [x] #2 A fight-time question opens mid-fight and is answered in the field; the hero keeps fighting while it is open (no pause); log lines show thought and answer (obsolete: a fight-time question drill with a learned answer belongs to the decision-point model that ADR 0034 withdrew (no live questions, learned-from-answers dropped, ladder.cards 0); automation is earned per ADR 0036 ...)
- [ ] #3 A second run after a learned answer behaves differently (rulesLearned > 0 and the action changes) on two builds; result says verified live or not
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Parked in the 2026-11-10 true-up: ladder mechanism waits for the re-scope of TASK-19.
<!-- SECTION:NOTES:END -->
