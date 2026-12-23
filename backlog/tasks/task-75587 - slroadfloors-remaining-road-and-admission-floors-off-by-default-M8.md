---
id: TASK-75587
title: 'slroadfloors: remaining road and admission floors off by default (M8)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T16:23:00Z'
updated_date: '2026-12-23T20:37:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: high
ordinal: 69308000
card: "slroadfloors"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-23)"
branch: agent/slroadfloors
lane: next
result: "merged, not verified live: route.roadFloorsOff now defaults to 1 (knob default and struct default in internal/env/tuning_route.go), so the level and max life floors of every admission road (Underground Passage, Act 2 dungeons, Catacombs) are off unless a run sets 0; kit rows still apply; effcfg config hash 91c76e41246d -> 28c698253c69 (release/gates.json config_hash needs the bump by the coordinator). admission.json and admit.go unchanged: the floors stay as the 0 arm. Unit-tested on Paladin and Sorceress."
evidence: "go test -short -p 1 ./internal/bot ./internal/env ./internal/admit ./internal/plandata ./internal/combat ./internal/reach; go run ./cmd/effcfg --app --check (28c698253c69); go test ./tools/knobdump"
verified: U
owns:
  - "internal/plandata/admission.json"
  - "internal/admit/admit.go"
  - "internal/env/tuning_route.go"
  - "internal/bot/admission_test.go"
  - "internal/bot/earlyroute_test.go"
  - "internal/bot/kitplan_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Tier 1. Audit docs/research/sololeveling-alignment-audit-2026-12-23.md, section 2.4 S10, M8.
Owner decision 2026-12-23 item 1: remaining admission and road floors OFF by default (`route.roadFloorsOff` 1, or the life floors dropped from admission.json). The Sorceress lost 48 percent of 4000 game minutes to a road floor (sorcdoor1). Related open card act2slfloors covers the Act 2 rows; finished upfloor is cited in text only. Config card: goes alone.
Done when: default off, two-class test (Sorceress and a melee class).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Floors off by default, test on two classes
- [x] #2 docs/knobs.md source row reflects the new default
<!-- AC:END -->
