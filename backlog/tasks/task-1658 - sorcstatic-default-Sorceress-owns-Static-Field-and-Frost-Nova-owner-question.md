---
id: TASK-1658
title: 'sorcstatic: default Sorceress owns Static Field and Frost Nova? (owner question)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T19:56:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: low
ordinal: 743000
card: "sorcstatic"
branch: agent/sorcstatic
evidence: "merge 679b727441 on origin/main changed files under the card owns (git diff --name-only 679b727441^1 679b727441); drift.py code D before; board-drift-1229d"
verified: offline
partial: true
partial_reason: "criterion 2: the table row is done and tested offline; the Duriel and Mephisto arena cells with and without combat.staticCasts (n >= 8 per cell) were not run, so any benefit of Static Field is unmeasured (U)"
result: "merged, not verified live: open box needs a live or lab run (If yes: table row plus Duriel and Mephisto arena cells with and without combat.staticCasts, n >= 8 per cell (v); closed by board-drift-1229d after a git check of the merge. Earlier result: Owner decision 2026-12-04: default Sorceress (sorceress_normal30_atk) buys one Static Field point at clvl 6 (replaces the clvl 6 Fire Bolt point; Warmth at clvl 26 becomes Fire Bolt, so Fire Bolt is 10 from clvl 11 to 25, 11 from 26). Static opener and immune fallback are now live for her; the crowd cast and Frost Nova stay dead (Frost Nova not bought). Offline only (not verified live); Duriel/Mephisto arena cells with and without combat.staticCasts not run. Build-specific data: internal/plandata/build-sorceress_normal30_atk.json."
controls: "table rows only; stats, gear tiers and knobs unchanged; the cold table sorceress_normal30 untouched (docs/process/variable-control.md)"
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "If yes: table row plus Duriel and Mephisto arena cells with and without combat.staticCasts, n >= 8 per cell (variable-control rules)"
owns:
  - "internal/plandata/build-sorceress_normal30_atk.json"
  - "internal/leveler/build.go"
  - "internal/leveler/early_test.go"
  - "internal/leveler/palzeal_test.go"
  - "cmd/d2bot/class_test.go"
  - "internal/buildfile/sorcatk_test.go"
  - "internal/combat/sim_test.go"
exclusive: []
contracts: []
updated_date: '2026-12-20 23:50'
lane: parked
lane_note: "AC2 needs Duriel (Act 2) and Mephisto (Act 3) arena cells for the Sorceress: Act 2 opens for the Sorceress only once the Paladin is green in Act 2, and Act 3 is frozen (owner 2026-12-14). AC1 decided and merged offline. Unpark when the Sorceress plays Act 2."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
OWNER QUESTION, not decided here. Review section 7 point 2 and gap 3 in docs/research/skill-usage-review-2026-12-04.md. Today the Static opener, fallback and Frost Nova crowd cast are dead for the default Sorceress because the table buys neither skill. Depends on card slotwhen for the row form. Stat and skill plans are not changed by any other card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Owner decision recorded: one Static Field point after Andariel (reviewer recommendation) or stay two-button until a measured boss needs it
- [ ] #2 If yes: table row plus Duriel and Mephisto arena cells with and without combat.staticCasts, n >= 8 per cell (variable-control rules)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
bclean-proposed1 2026-12-20: parked: AC2 needs Duriel (Act 2) and Mephisto (Act 3) arena cells for the Sorceress: Act 2 opens for the Sorceress only once the Paladin is green in Act 2, and Act 3 is frozen (owner 2026-12-14). AC1 decided and merged offline. Unpark when the Sorceress plays Act 2.
<!-- SECTION:NOTES:END -->
