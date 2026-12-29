---
id: TASK-1135
title: 'zonek: the Sorceress margin arm earns 0.36 of the legacy XP with the supply cap on; the hero part of k sits at the 3.00 clamp'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T10:55:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 538000
card: "zonek"
evidence: "merge 6b1d500c38 on origin/main changed files under the card owns (git diff --name-only 6b1d500c38^1 6b1d500c38); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/survival/"
  - "docs/survival/zonemodel.md"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (Lab rerun of the zone5 checklist (docs/survival/zonemodel.md section 8) on the same eight seeds: abreport does); closed by board-drift-1229d after a git check of the merge. Earlier result: k_hero compared fight seconds (approach, targeting, mana waits) with the paper kill time alone: 6 to 14 times on all eight seeds (V ledgers). It now adds the existing moveSecondsPerKill per kill to the expectation; generic, no build data, no new parameter. Tests fail without it for Sorceress and Paladin. Not verified live: the 8-seed rerun (criterion 3) is open. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Lab rerun of the zone5 checklist (docs/survival/zonemodel.md section 8) on the same eight seeds abreport does ."
partial: true
partial_reason: "merged on origin/main (6b1d500c3 Merge agent/zonek: zonek: hero k counts move time ); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 Lab rerun of the zone5 checklist (docs/survival/zonemodel.md section 8"
merge_hash: "6b1d500c3"
lane: parked
live_check: "lab: rerun the zone5 checklist of docs/survival/zonemodel.md section 8 on the same eight seeds; success: abreport does not say FAIL on XP (k_hero no longer sits at the 3.00 clamp)."
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Lab A/B 2026-11-28 on main 88afb1633 (docs/probes/lab-night-results-2026-11-28c.md, work directory d2d-lab/labops3-zm on the worker host): Sorceress clvl 12, 1.5 virtual hours, seeds 331 to 347, bot.zoneModel 0 against 1. abreport over 8 pairs: FAIL, XP ratio 0.355, 95 percent interval of the difference wholly below zero; deaths 0 in both arms. The zone5 supply cap works as far as it goes (the first pick is Dark Wood on all eight seeds, never a graveyard), but from the second deciding line on k parts reads zone 1.00 hero 3.00 (145 of 153 lines), so every field past Cold Plains reads margin_low or too_poor and the margin arm spends 336 of its minutes in Cold Plains against 138 for legacy, which walks on to Stony Field, Dark Wood and the Underground Passage. The graveyards are still picked 27 times in 162 choices after the first. CHEATED setup, relative A/B only. Done when the three criteria hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The cause of the hero part of k reading 3.00 from the second zone choice on is named from a margin log of seeds 331 to 347 (which kill time feeds it, against which expectation), tagged V or U
- [x] #2 A test in internal/survival reproduces the Cold Plains camp (the pick stays there while Stony Field and Dark Wood read margin_low at k 3.00) and fails before the fix, for the Sorceress and one other build
- [ ] #3 Lab rerun of the zone5 checklist (docs/survival/zonemodel.md section 8) on the same eight seeds: abreport does not say FAIL on XP
<!-- AC:END -->
