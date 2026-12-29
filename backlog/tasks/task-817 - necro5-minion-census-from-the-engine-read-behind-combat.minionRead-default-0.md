---
id: TASK-817
title: >-
  necro5: minion census from the engine read behind combat.minionRead (default
  0)
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-22T19:52:00Z'
updated_date: '2026-11-22T22:07:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-17
dependencies: []
priority: medium
ordinal: 373000
card: "necro5"
evidence: "merge 8541d9a997 on origin/main changed files under the card owns (git diff --name-only 8541d9a997^1 8541d9a997); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "Live drill with the fork flag --read-combat (lab night window)"
owns:
  - "internal/combat/minionread.go"
  - "internal/combat/necro.go"
  - "internal/combat/fighter.go"
  - "internal/combat/necro_data_test.go"
  - "internal/d2dcombat/rig.go"
  - "internal/env/tuning_combat.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (Live drill with the fork flag --read-combat (lab night window)); closed by board-drift-1229d after a git check of the merge. Earlier result: Fighter.MinionRead + census() behind combat.minionRead (default 0); offline tests only, not verified live; head box root disk hit 100% on 11-22 (go clean -cache freed 21G), builds run on the worker host. closecards3 Remaining (live): #3 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Live drill with the fork flag --read-combat (lab night window). Backlog cleanup 2026-12-20 (bclean-verify1): Deferred. Fighter.MinionRead and census() are merged offline, behind a default-0 knob."
lane: parked
lane_note: "minion census is a Necromancer feature (combat.minionRead default 0, fork --read-combat); the third class is frozen (AGENTS.md Freeze); unfreeze: the owner lifts the third-class freeze"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Knob combat.minionRead 0/1, default 0; rollback is the knob
- [x] #2 Necromancer census from debug minions maps kinds by profile data; failed read falls back; Paladin never consults it
- [ ] #3 Live drill with the fork flag --read-combat (lab night window)
<!-- AC:END -->
