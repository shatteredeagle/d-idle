---
id: TASK-688
title: 'k1layout: level layout read verb consumer (quests.layoutRead)'
status: Verify
assignee:
  - live-agent
created_date: '2026-11-20T14:49:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - d2d
  - feature
  - lane-bot
milestone: m-16
dependencies: []
priority: medium
ordinal: 335000
card: "k1layout"
evidence: "merge 38637cd33e on origin/main changed files under the card owns (git diff --name-only 38637cd33e^1 38637cd33e); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
owns:
  - "docs/process/layout-read.md"
  - "internal/d2dctl"
  - "internal/d2dworld"
  - "cmd/d2bot/objects.go"
  - "cmd/d2bot/objects_layout_test.go"
  - "internal/env/tuning_quests.go"
  - "internal/d2denv"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (fork verb built and differential 0 differences (live-check)); closed by board-drift-1229d after a git check of the merge. Earlier result: Public side done and tested offline (fake server, d2dworld, cmd/d2bot; not verified live): client + fake + d2dworld merge + knob quests.layoutRead (default 0). Fork verb `debug levelmap` is on the private remote, branch didle/level-layout-20261120; its build and tests/levelmap_d2d.py were queued on the builder long lane at merge time (result in docs/live-checks.md). Not built into an image, no cain.chain A/B run. closecards3 Remaining (live): #3 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: fork verb built and differential 0 differences (live-check). Backlog cleanup 2026-12-20 (bclean-verify1): stays Verify, the only open item is the live check named in live_check. Fork work stays on the private remote."
lane: parked
live_check: "build the fork verb debug levelmap (branch didle/level-layout-20261120) and run the differential: success = 0 differences against game.exe; then set quests.layoutRead 1 on a lab slot and read the layout; knob default 0"
lane_note: "deferred 2026-12-25 (owner approved test-scope plan section 7.4, coordinator relay): blocked on an engine pin with the k1layout capability; reopen when a pin carries it"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 debug levelmap client, fake, d2dworld merge, knob quests.layoutRead default 0
- [x] #2 must-fail tests with the fake: knob on, off, verb absent
- [ ] #3 fork verb built and differential 0 differences (live-check)
<!-- AC:END -->
