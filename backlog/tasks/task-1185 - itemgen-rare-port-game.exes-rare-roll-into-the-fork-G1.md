---
id: TASK-1185
title: 'itemgen-rare: port game.exe''s rare roll into the fork (G1)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:18:00Z'
updated_date: '2026-11-29T16:51:00Z'
labels:
  - d2d
  - feature
  - d2d-items
  - fidelity
milestone: m-7
dependencies:
  - TASK-1182
priority: high
ordinal: 562000
card: "itemgen-rare"
lane: next
ship: on
evidence: "bit-exact: igo oracle and the fork's rare twin print equal lines on 10000 seeds per cell (ring, jewel, body armor, class item, staff at ilvl 30 and 85)"
owns:
  - "docs/research/itemgen-oracle.md"
exclusive:
  - "fork-branch:itemgen-rare"
contracts: []
result: "fork branch itemgen-rare 63f7e76a9 (pushed): game.exe rare roll ported; drop-dump igo twin (G0b) bit-exact vs the emulator oracle on 7 bases x ilvl 30/85 x 10000 seeds, plus magic, unique/set fallbacks; drops.py items 9994/9995. G5b on fork branch itemgen-upgrade 583ce9909. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M
Gap doc section 2.0: every rare (drops, cube, imbue, gambling) uses a roll that is not game.exe's.
Done when: the fork's rare roll matches the emulator oracle on the cells of gap doc 3.1.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 generate_item quality 6: count table, coin per pick, filtered rare names, class filter, inclusive weight draw, mods after all picks on the item, staff mods, finishing tail, rare to magic to superior to normal fallback (R1..R9)
- [x] #2 fork test mode prints the igo line format; bit-exact on 10000 seeds per cell for two item types per path, or chi-square/KS with Holm at 20000 items per cell
- [x] #3 committed and pushed on fork branch itemgen-rare the same day
<!-- AC:END -->
