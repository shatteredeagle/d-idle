---
id: TASK-1618
title: 'sorcfields: Sorceress leveler starts a fresh game instead of poor Act 1 fields'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-04T13:50:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 732000
card: "sorcfields"
no_milestone: "bot-fix follow-up of act1curve"
branch: agent/sorcfields
ship: on
evidence: "merge f7410f2444 on origin/main changed files under the card owns (git diff --name-only f7410f2444^1 f7410f2444); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/bot/plan.go"
  - "internal/bot/freshratio_test.go"
  - "internal/levelplan/levelplan.go"
  - "internal/plandata/levelplan-normal.json"
  - "docs/research/sorcfields-2026-12-04.md"
exclusive: []
result: "merged, not verified live: open box needs a live or lab run (lab before/after clvl 14 to 18 game minutes); closed by board-drift-1229d after a git check of the merge. Earlier result: Cause: no fresh game while a poorer field is open inside its window. Fix: fresh_xp_ratio 0.5 from clvl 15 on the Sorceress row (data), Pick refuses a fallback under that share of the best cleared in-window field. Offline replay of the clvl 15+ logged picks: 29 percent of minutes redirected. Lab before/after minutes NOT run (slots), checklist in the doc. Verified offline only."
contracts: []
lane: parked
live_check: "lab: Sorceress fresh Andariel row (tools/provingground/run.sh -id level.fresh-andariel-sorc-b-recert) two arms (fresh_xp_ratio 0.5 vs old); success: game minutes for clvl 14 to 18 shorter with the ratio, fresh game started instead of poor Act 1 fields. See andyrecert night 2026-12-18-L row RN6180 run level.fresh-andariel-sorc-b-recert-6180 (Sorceress seed 6180, tip 169d67da8, engine e882f88b, run_label Earned, writes_after_start 0, GREEN)."
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Sorceress at clvl 15+ spends 29 percent of its minutes in fields paying 3 to 70 XP per minute because the XP fallback takes the best open field after the Catacombs are cleared, and the worthFloor rule never fires inside the windows. Done when: a per-class data row makes Pick refuse a poor fallback so a fresh game refills the Catacombs (docs/research/sorcfields-2026-12-04.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 failing test first: Sorceress picks a poor open field with the Catacombs cleared
- [x] #2 fresh_xp_ratio per class row (data), Pick refuses poor fallback so a fresh game starts
- [ ] #3 lab before/after clvl 14 to 18 game minutes
<!-- AC:END -->
