---
id: TASK-75587
title: 'slroadfloors: remaining road and admission floors off by default (M8)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T16:23:00Z'
updated_date: '2026-12-25T21:40:00Z'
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
result: "verified live (Earned arms, stored logs read): route.roadFloorsOff default 1 reaches the arms and the level and life floor refusals are gone. Earlier: merged, not verified live: route.roadFloorsOff now defaults to 1 (knob default and struct default in internal/env/tuning_route.go), so the level and max life floors of every admission road (Underground Passage, Act 2 dungeons, Catacombs) are off unless a run sets 0; kit rows still apply; effcfg config hash 91c76e41246d -> 28c698253c69 (release/gates.json config_hash needs the bump by the coordinator). admission.json and admit.go unchanged: the floors stay as the 0 arm. Unit-tested on Paladin and Sorceress."
evidence: "logread of ~/.cache/andyrecert night-2026-12-24-AF (bot.log.zst, effcfg.json, ledger.jsonl run_label Earned, writes after start 0): SXBC6715 Barbarian pin 2483a2dbbf, SXS26739 Sorceress pin a41f6cb6fa, SXN26709 Necromancer pin cae250f5c8 (all contain merge 4181c88c9a); effcfg route.roadFloorsOff 1 source default; 'needed for the .* road (clvl|max life' lines 0 and 0, while the kit refusal 'healing potions < N for the .* road' fires 202/176/162 times (path reachable, kit rows still apply). Control, same default-0 knob before the merge: night-2026-12-23-R SXBA6270 7 level-floor lines, SXDR6280 27, night-2026-12-23-X SXS26705 13 level and 193 life lines. Earlier: go test -short -p 1 ./internal/bot ./internal/env ./internal/admit ./internal/plandata ./internal/combat ./internal/reach; go run ./cmd/effcfg --app --check (28c698253c69); go test ./tools/knobdump"
verified: live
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

## Log read note (logreadA, 2026-12-25)

Mechanism assert PASS on three Earned arms of three classes; pre-merge arms with the knob at 0 log the floor refusal, post-merge arms log none.
