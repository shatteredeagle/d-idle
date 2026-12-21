---
id: TASK-75270
title: 'census1-hero: census pass P1 (hero): delete knobs that have no reader'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T07:56:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-75251
priority: medium
ordinal: 69155000
card: "census1-hero"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/census1
lane: next
ship: on
evidence: "python3 field-reader census over internal/env/tuning_{combat,town,resource}.go (no code change); knobdump reader=0 list verified by grep: all 15 live"
verified: U
live_check: "commands-only determinism pair (tools/d2ddet/pair.sh --compare) on two recorded journals identical before/after: n/a while no code changes; lane-lab runs it if a later P1 pass deletes a knob"
result: "merged, not verified live. Census P1 of the three hero knob files (combat, town, resource): 0 knobs without a reader found, 0 deleted. Counting basis: struct fields of CombatTuning, TownTuning, ResourceTuning (combat 84 + town 71 registered in env.Knobs(); resource 82 registered in internal/resource/tuning.go); docs/knobs.md has 564 knob rows over all groups (U: the E11 {Key:} literal count undercounts because most knobs are declared through k() helper calls). Before 237 fields (84+71+82), after 237. Readers searched in non-test Go (fields, env accessors, resource.GearTune mirror); every field has one, including the 15 that tools/knobdump counts as 0 readers (it misses accessors, mirrors and local copies)."
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_town.go"
  - "internal/env/tuning_resource.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 15 and 4.1 item 8, hero half (Sonnet, M). Owner decision A1 (R3 section 8): dead levers only. Why: 575 knobs (docs/knobs.md) and E11 shows the growth; P1 deletes only knobs with no reader (evidence E11-knob-growth-d2d-sample.md, E3-levers.md). Metric: knob count in the hero knob files, printed before and after on the card (the 575 total may not rise). Nothing is deleted because it is unused in Act 1, nothing cold is deleted. Proof needs detpair (TASK-75251): compile, tests, commands-only pair identical. The bot half is a separate card in the bot lane. docs/knobs.md is generated and lives outside the hero lane: regenerate it per tools in the commons card or report the line (see owns note). Freeze text: removal only, no new knob; removal line: n/a, this card is the removal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knobs in the hero tuning files with no reader are deleted; the before and after count is printed on the card
- [x] #2 Compile and go test -p 1 of the touched packages (nothing touched)
- [ ] #3 LIVE: the commands-only determinism pair (tools/d2ddet/pair.sh --compare) on two recorded journals is identical before/after (lane-lab; trivial while no code changes)
<!-- AC:END -->
