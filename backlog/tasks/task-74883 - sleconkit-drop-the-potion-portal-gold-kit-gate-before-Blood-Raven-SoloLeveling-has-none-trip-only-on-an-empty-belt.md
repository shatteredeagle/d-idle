---
id: TASK-74883
title: >-
  sleconkit: drop the potion/portal/gold kit gate before Blood Raven
  (SoloLeveling has none; trip only on an empty belt)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T15:38:00Z'
updated_date: '2026-12-18T01:31:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
dependencies: []
priority: high
ordinal: 68962000
card: "sleconkit"
no_milestone: "owner priority 1 SL economy"
branch: agent/sleckitcode
lane: now
epic: epic-slecon
verified: "live"
partial: true
partial_reason: "road kit counts (route.go routeHealing/Portals/Mana) not aligned: needs tuning_town.go town.beltTrigger default; earned run pending (wave 1/2 arms)"
owns:
  - "internal/task/gate.go"
  - "internal/task/route.go"
  - "internal/env/tuning_boss.go"
  - "internal/plandata/actgates.json"
  - "internal/bot/earlyroute.go"
  - "internal/task/sleconkit_test.go"
  - "internal/plandata/actgates_test.go"
  - "internal/task/gate_test.go"
  - "internal/bot/andplan_test.go"
  - "internal/bot/broke_test.go"
  - "internal/watch/herostrip_test.go"
  - "docs/knobs.md"
  - "internal/task/world.go"
  - "internal/bot/task.go"
  - "internal/bot/task_test.go"
exclusive: []
contracts: []
result: "merged, not verified live: Blood Raven gate defaults are the SL setup (level 6 = boss script floor, kit and gold 0; knobs boss.br* restore 11/8/4/4/2/250) and the Andariel Paladin/Sorceress rows ask 1 potion, no torso (internal/plandata/actgates.json; level untouched). Road kit counts NOT aligned: they ride with the town.beltTrigger default flip, a later card. Build-specific data: boss.br* knobs (BRHigh class set by the bot), actgates.json class rows. Sorceress safeguard (owner go 2026-12-17, docs/research/blood-raven-sorc-2026-12-17.md): Blood Raven floor 10 and 3 mana potions for the Sorceress only, as data in env.brClassFloors (internal/env/tuning_boss.go; World.BRClass set in internal/bot/task.go; max with the knobs; unknown class is an error naming it). | Closed Done 2026-12-20 (bclean-verify8): verified in an earned run, earned run F 6140: bot.log 'blood raven: gate clvl=6 kit=ok' then attempt 1/3 at level 6 with the SL gate defaults"
evidence: "go test -count=1 -p 1 ./internal/task ./internal/env ./internal/plandata ./tools/knobdump; sleconkit_test.go two builds | See docs/probes/earned-andariel-f6140-2026-12-18.md; run dir andyrecert night-2026-12-18/F/level.fresh-andariel-b-recert-6140 (bot.log read read-only). One run, mechanics exercised, not an A/B of this change alone."
---

## Description

owns widened, approved by the coordinator 2026-12-17 (test files that pin the old numbers). Cross-lane exception: internal/watch/herostrip_test.go is an api-lane test file, wording number only, coordinator approved 2026-12-17, lane-api informed; its string pins the actgates data, so both edits land in one commit.


<!-- SECTION:DESCRIPTION:BEGIN -->
Fable row 2: ours internal/task/gate.go:30,50-62 and route.go:286; SL MiscOverrides.js:307-355. Keep the fight-or-flee survival rules; only the pre-gate on kit goes.

owns widened, approved by the coordinator 2026-12-17.
Sorceress BR floor (caster 10, mana 3) as class data in internal/env/tuning_boss.go; World.BRClass set from p.Class (owns widened, approved by the coordinator 2026-12-17).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Blood Raven gate no longer needs 4 healing, 4 mana, 2 portal charges and 250 gold; Sorceress reaches Blood Raven in the arm run; two-build test
<!-- AC:END -->
