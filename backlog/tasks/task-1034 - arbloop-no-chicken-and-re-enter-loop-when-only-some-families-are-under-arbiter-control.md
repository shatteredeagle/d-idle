---
id: TASK-1034
title: 'arbloop: no chicken and re-enter loop when only some families are under arbiter control'
status: Verify
assignee:
  - live-agent
created_date: '2026-11-27T06:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 500000
card: "arbloop"
lane: parked
evidence: "merge fce2a0b5dd on origin/main changed files under the card owns (git diff --name-only fce2a0b5dd^1 fce2a0b5dd); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "internal/bot/goal.go"
  - "internal/bot/arbloop_test.go"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (featuresoak arbiter3 necromancer seed 201 rerun shows Save and Exit near the base count and no mode-no-exit hi); closed by board-drift-1229d after a git check of the merge. Earlier result: Cause: a chicken outside the trip's own action (the survive hook fighting mid-leg under families 3) re-entered the game in town with the trip still on its leg back to the field, which walked out at 9 of 45 life and chickened again, 169 times. Fix: in town below the resume line that leg ends the trip and the low-life gate heals and holds; shared by the chain and the arbiter chores hook, no build data. Offline test on Necromancer and Paladin, arbiter off, families 3 and 255; not verified live (lab rerun box open). Remaining (lab): AC 2 featuresoak arbiter3 necromancer seed 201 rerun. Remaining (live): AC 2, featuresoak arbiter3 necromancer seed 201 rerun (Run 3 of the night plan plus one --classes necromancer line). Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: featuresoak arbiter3 necromancer seed 201 rerun shows Save and Exit near the base count and no mode-no-exit hi. Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check."
partial: true
partial_reason: "merged on origin/main (fce2a0b5d Merge agent/arbloop: Merge branch 'main' into arbl); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #2 featuresoak arbiter3 necromancer seed 201 rerun shows Save and Exit ne"
merge_hash: "fce2a0b5d"
live_check: "featuresoak with the arbiter on all families on a Paladin seed (the necromancer seed 201 of the card is frozen with the third class): success = Save and Exit near the base count and no mode-no-exit hit"
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): names a third-class seed (frozen scope, freeze 2026-12-14); reopen when the owner lifts the freeze"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Featuresoak pass 1 (2026-11-26): with bot.arbiterControl 1 and bot.arbiterFamilies 3 a poor necromancer looped chicken, Save and Exit, re-enter 172 times in one virtual hour. Done when the offline test passes and the loop is gone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The trip's leg back to the field never leaves town under the resume line; the hero heals first (offline test, Necromancer and Paladin, arbiter off, families 3 and 255)
- [ ] #2 featuresoak arbiter3 necromancer seed 201 rerun shows Save and Exit near the base count and no mode-no-exit hit (lab)
<!-- AC:END -->

remaining: featuresoak arbiter3 necromancer seed 201 rerun shows Save and Exit near the base count and no mode-. (To Do 2026-11-29 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 20786 days (limit 3), not in the merge queue; set In Progress when work restarts.)
