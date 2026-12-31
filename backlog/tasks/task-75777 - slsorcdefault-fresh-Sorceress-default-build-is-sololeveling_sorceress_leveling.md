---
id: TASK-75777
title: >-
  slsorcdefault: fresh Sorceress default build is
  sololeveling_sorceress_leveling
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T01:07:00Z'
updated_date: '2026-12-25T21:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69375000
card: "slsorcdefault"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-24)"
branch: agent/slsorcdefault
lane: next
verified: live
result: "verified live (Earned arms, stored logs read): a fresh Sorceress starts on levelerBuild sololeveling_sorceress_leveling. Earlier: Default changed (leveler.SorceressSoloLeveling in freshBuild); NOT verified live (merged, not verified live). Lab proof line from the owner (fabletrack #13): earned seeds 6113 RED on one early invariant but killed, 6114 GREEN 2919 vmin, 6116 cap with no kill, on this build. Existing-hero rule: the SoloLeveling table buys every skill the atk table buys, so the skill-drop rule alone would move an atk hero; added prevFresh/onPrevious in SelectBuild (hero owns only atk-table skills while the new table has bought a non-atk skill such as Warmth by the previous level keeps sorceress_normal30_atk); a Charged Bolt hero still keeps fallback. Build-specific data: freshBuild map and prevFresh in internal/leveler/build.go; Paladin selection unchanged (tested). Owns widened to the tests that asserted the old default, the catalog defaultVariant of the SoloLeveling entry (Nova start -> leveling; this and the atk note change the embedded plandata, so the config_hash pin in release/gates.json is bumped to 9fe50bf025e0), the atk table note and catalog reason, and the setup golden tools/provingground/golden/setup-played.tsv (Sorceress rows: fresh hero attack skill and hash moved; at clvl 30 the new table buys Blizzard so the setup shows Blizzard)."
evidence: "logread of ~/.cache/andyrecert night-2026-12-24-AF: SXA6113 (level.fresh-andariel-sorc-b seed 6113) and SXS26739 (act2v.sorceress.r1.fresh seed 6739), both pin a41f6cb6fa (contains merge ab25265c72), ledger setup EARNED run_label Earned writes after start 0, verdict GREEN; each log has 1 'class-aware start' line with levelerBuild sololeveling_sorceress_leveling, 0 lines naming sorceress_normal30_atk, 0 naming sololeveling_sorceress_start. Control: night-2026-12-24-AD SXB6113/6114/6116 (pin f72e6fe6d2, pre-merge) start on sololeveling_sorceress_start. Earlier: effcfg --app hash before e1ed46562f83, after 9fe50bf025e0 (embedded plandata text edits only; the code change alone left it e1ed46562f83); go test -p 1 internal/leveler plandata buildfile gearscore charsel combat reach levelplan bot api scenario effcfg cmd/d2bot cmd/d2scenario; d2scenario setup-golden -write regenerated."
owns:
  - "internal/leveler/build.go"
  - "internal/leveler/build_test.go"
  - "internal/leveler/buildv3_test.go"
  - "internal/leveler/early_test.go"
  - "internal/leveler/palzeal_test.go"
  - "internal/leveler/sorcfire_test.go"
  - "internal/plandata/defaulttables_test.go"
  - "internal/plandata/sorcnormal30_test.go"
  - "internal/plandata/build-catalog.json"
  - "internal/plandata/build-sorceress_normal30_atk.json"
  - "internal/buildfile/sorcatk_test.go"
  - "cmd/d2bot/class_test.go"
  - "cmd/d2bot/sorcready_test.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER decision A6 (fabletrack #13, relayed by the coordinator 2026-12-24): the Fire Ball line of SoloLeveling wins; Nova (sololeveling_sorceress_start) loses. CFG card, goes ALONE through the queue: the default fresh Sorceress table becomes sololeveling_sorceress_leveling instead of sorceress_normal30_atk (leveler.freshBuild/SorceressFireBall in internal/leveler/build.go; the owns list is widened by the worker to the tests and plan data the change needs). Report tip and config hash first. Lab proof line: earned seeds 6113 (RED on one early invariant, killed), 6114 (GREEN, 2919 vmin), 6116 (cap, no kill) on this build. The scenario rows (recert, slstat, act2v.sorceress.r1.fresh) are lane-lab's card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SelectBuild(sorceress, 1, nil) returns sololeveling_sorceress_leveling; a hero that already owns a skill the new table never buys keeps its old table (existing rule); tests updated for two classes
- [x] #2 config_hash / effcfg --app reported before and after; the lab proof line (seeds 6113, 6114, 6116) is in the result
- [x] #3 The card result says what is verified live and what is not
<!-- AC:END -->

## Log read note (logreadA, 2026-12-25)

Mechanism assert PASS on two Earned Sorceress arms (S3). Config hash before and after is in the earlier result.
