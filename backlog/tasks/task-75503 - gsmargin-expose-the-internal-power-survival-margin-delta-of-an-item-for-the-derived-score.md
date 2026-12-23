---
id: TASK-75503
title: >-
  gsmargin: expose the internal/power survival-margin delta of an item for the
  derived score
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T05:50:00Z'
updated_date: '2026-12-23T12:02:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69280000
card: "gsmargin"
branch: agent/hygfix-1223
result: 'merged, not verified live; no consumer yet. power.Model.SwapMargin + GearDelta, gearscore.MarginProvider, leveler powerMargin adapter; knob leveler.gearScore untouched, effcfg hash f107771bd2a4 unchanged'
evidence: 'go vet and go test -p 1 ./internal/power ./internal/gearscore ./internal/leveler green; go run ./cmd/effcfg --app --check hash f107771bd2a4'
lane: next
verified: U
owns:
  - "internal/power/"
  - "internal/gearscore/margin.go"
  - "internal/leveler/gearmargin.go"
  - "internal/leveler/gearmargin_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER DECISION 2026-12-23 (popup): derived gear scores must MATCH SoloLeveling first (target ~90% agreement per shipped sololeveling_* build on a fixed item-pair corpus), and may diverge only where earned runs show ours does better. Why: the derived scorers (gsderivedef, gsmana) need U(hero with item) minus U(hero with the worn piece) from internal/power (margin.go, hero.go). DESIGN QUESTION FOR THE COORDINATOR (not decided here): internal/gearscore is lane hero and internal/power is lane bot (tools/lanes/check.py --lane-of); may hero import bot? Options: (a) gearscore defines a small interface (a margin provider taking hero state and an item) and internal/leveler, a bot-lane package that may import both, injects the power implementation, so hero never imports bot; (b) move the needed power pieces to a core-lane package, which needs a card owning core files; (c) allow the import and amend the lane rule. Option (a) looks smallest but is U. This card exposes an item-delta function in internal/power and states which option the coordinator picked; gsderivedef depends on this card. The old study card 7 (equip margin restated for the new score scale in internal/leveler/score.go) is not this card; file it separately if the derived scale needs it. Size S.

Coordinator decision 2026-12-23: option (a), interface in internal/gearscore injected by internal/leveler.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The coordinator's answer to the import question is written on the card before code starts
- [x] #2 internal/power exposes the margin change when one slot's piece is replaced, with a test on two builds of different classes
<!-- AC:END -->
