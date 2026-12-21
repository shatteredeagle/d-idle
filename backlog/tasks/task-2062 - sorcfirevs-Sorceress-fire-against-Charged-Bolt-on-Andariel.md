---
id: TASK-2062
title: 'sorcfirevs: Sorceress fire against Charged Bolt on Andariel'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-05T18:00:00Z'
labels:
  - docs
  - research
  - lane-bot
  - parked
dependencies: []
priority: low
ordinal: 2062000
card: "sorcfirevs"
no_milestone: "proposed by priorartcommunity, coordinator picks the milestone"
lane: parked
verified: U
owns:
  - "docs/research/sorc-andariel-element-2026-12.md"
exclusive: []
contracts: []
lane_note: "bclean-todo1 2026-12-20: parked. Community-guide arena study (priorartcommunity, 2026-12-05) that predates the owner order of 2026-12-17: align to SoloLeveling unless OUR earned run proves it bad (docs/decisions.md 2026-12-17 line); the Paladin kills Andariel in earned runs on the SL-aligned setup (docs/probes/earned-andariel-f6140-2026-12-18.md), and arena cells are CHEATED direction only. SoloLeveling's Sorceress Start build plays Charged Bolt and Static Field to clvl 28 (docs/research/sololeveling-build-inventory-2026-12-06.md, Sorceress Start row), so a fire swap is a deviation. Unpark if earned Sorceress runs reach Andariel and fail on kill time (today they die on the road: docs/probes/sorceress-deaths-2026-12-18.md)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Andariel fire is -50 and lightning 50, so a fire spell does about three times the damage of a lightning one at equal base (community numbers plus docs/data.md). The default Sorceress uses Charged Bolt (about 20 dps, kill 50 s in the anatomy clips). Done when an arena comparison of a Charged Bolt table against a Fire Bolt table (skill 5 to 9) gives kill seconds, mana use and the level at which the swap pays, and the wrong 'lightning is her weakest resist' line in andariel-chain-needs is corrected by the owner of that file.

Source: docs/research/priorart/community-knowledge-2026-12-05.md section 7. Consumer: the actgates.json and plan data owner (coordinator picks the card when the measurement is done).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Arena comparison, same kit, 3 seeds each
- [ ] #2 Build-specific rule proposed as data in the plan table, not in Go
<!-- AC:END -->
