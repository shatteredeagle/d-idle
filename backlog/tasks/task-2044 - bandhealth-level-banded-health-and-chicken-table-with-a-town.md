---
id: TASK-2044
title: 'bandhealth: level banded health and chicken table with a town line separate from the quit line'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-17 04:21'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 802044
card: "bandhealth"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/bandhealth
lane: next
verified: U
owns:
  - "internal/combat/bandhealth.go"
  - "internal/combat/bandhealth.json"
  - "internal/combat/bandhealth_test.go"
  - "internal/combat/bandwire_test.go"
  - "internal/combat/fighter.go"
exclusive: []
contracts: []
partial: true
partial_reason: "AC2 is a lab arena A/B; table, lookup, tests and the fighter wiring are in; the lab run is open"
result: "merged, not verified live. Wired: Fighter.bandTune (fighter.go) applies the bandhealth row after the safetyRule line; an unknown clvl or difficulty keeps the knobs and logs the named error once. The default row is unchanged (bandhealth.json untouched); tests prove byte-identical tuning for every class profile (Sorceress and Paladin included) and a non-default band applying (bandwire_test.go). Level and difficulty only, so class-agnostic. No banded rows yet: they follow the arena A/B."
evidence: "go test -p 1 ./internal/combat; GOOS=windows go vet ./internal/combat"
remaining: "AC 2 arena A/B (lab run) and AC 3 live statement."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo keys heal, rejuvenation, chicken, a separate town line and merc lines by clvl and difficulty (heal 40 then 85 at clvl 4, chicken 7 then 30 at clvl 24; prior art doc 3.2). Ours is one drink line (55) and one chicken line (25). Done when: a data table keyed by clvl band and difficulty feeds the existing knobs, with today's values as the default row, and an arena A/B at clvl 8 and 16 reports deaths per 100 fights and potions used.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Table with default row equal to today's knobs; lookup test with unknown clvl or difficulty as an error
- [ ] #2 Arena A/B record, two builds (partial: true; partial_reason: lab run, not done offline. Scenario: arena fights at clvl 8 and 16, Sorceress and Paladin, default row vs a banded row; signals: deaths per 100 fights, potions used)
- [ ] #3 Result says what was verified live (nothing before the owner opens it)
<!-- AC:END -->
