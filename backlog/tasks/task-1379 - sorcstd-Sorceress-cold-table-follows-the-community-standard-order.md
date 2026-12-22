---
id: TASK-1379
title: 'sorcstd: Sorceress cold table follows the community-standard order'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T17:31:00Z'
updated_date: '2026-11-30T19:39:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 651000
card: "sorcstd"
no_milestone: "follow-up of the sorcguides research card"
branch: agent/sorcstd
lane: next
owns:
  - "internal/plandata/build-sorceress_normal30.json"
  - "internal/plandata/sorcnormal30_test.go"
  - "internal/plandata/sorcfrost_test.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/sorcready_test.go"
  - "internal/leveler/buildv3_test.go"
  - "internal/leveler/early_test.go"
  - "internal/leveler/palzeal_test.go"
  - "docs/skill-proof-matrix.md"
  - "docs/sorceress-early.md"
  - "cmd/d2bot/class_test.go"
  - "internal/plandata/skillpoints_test.go"
  - "tools/provingground/golden/setup-played.tsv"
  - "internal/plandata/unlocks_class_test.go"
  - "tools/hero-kit/test_herokit.py"
  - "data/heroes/k2-act2-sorc.json"
  - "internal/agency/testdata/agreement.json"
result: "user decision Option A; sources Icy Veins/Maxroll (D2R tables, no classic-only table found: U for classic differences); not verified live; verify with the next Sorceress cold run: deaths per hour, clvl at 1800 virtual minutes, mana potions used. Nova not bought (not Playable on d2d: no profile names it), Charged Bolt instead; Static Field at clvl 7 (the clvl 5 point is spent on Charged Bolt: the export format has no quest-only row); second Frost Nova point of the 2026-11-30 SME experiment dropped"
evidence: "go test -p 1 ./internal/plandata ./internal/leveler ./internal/combat (TestSorcNormal30CommunityOrder, TestSorcNormal30RowsVsV3, TestPaladinV2TableUnchanged, TestColdProfileBands)"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-30 Option A.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Default Sorceress table follows the community order (Charged Bolt, Frost Nova, Static Field, Telekinesis, Teleport 18, Ice line 21-23, Blizzard from 24), no Warmth/Energy Shield/blocked skill
- [x] #2 Nova not bought (not Playable on d2d), fallback Charged Bolt; cold profile band follows the table
- [x] #3 Plan, leveler, combat tests updated; Paladin table unchanged
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
