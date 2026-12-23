---
id: TASK-74987
title: 'pvpdeath: game.exe skips the death experience penalty when a player or player-owned monster kills; d2d still takes it (one claim, candidate pack)'
status: "Done"
assignee:
  - credit-runner
created_date: '2026-12-17T21:21:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68983000
card: "pvpdeath"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: "agent/board-1223c"
lane: later
verified: "offline"
result: "phase 1 to 6 done and merged upstream as psi29a/d2decomped#1228 (2026-12-22): PROOF complete, fid/pvp-death-exp-r4/r5 on the private fork, Opus r3 verifier GO WITH FIXES (7 fixes applied), 0 differ in 10 runs of 120,000 cases (parent 62,393 differ), 6 mutants killed, pr_guard 0/0, two CodeRabbit rounds fixed. Box 2 (pack-inventory row) superseded: inventory 2026-12-17 is stale, shared-file row not needed. Emulator proof, no live game."
evidence: "upstream PR psi29a/d2decomped#1228; death_penalty.py and test_death_penalty --death-penalty on 120,000 cases x 10 runs (fid/pvp-death-exp-r4, r5 on the private fork); Opus r3 verifier report; pr_guard 0/0; card branch agent/pvpdeath merged on main"
owns:
  - "docs/research/pr-pvp-death-penalty-evidence-pack.md"
exclusive: []
contracts: []
updated_date: '2026-12-18 01:06'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: found by the Opus verifier of death-corpse-exp-r2 (0 of 2,000 probe cases told the corpse anything when the killer was a player or a player-owned monster). Source: docs/research/pr-death-corpse-verifier-r2.md and pack section 10.1 (agent/dcfix). Done when: pack on branch; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pack states the claim (killer is a player or a player-owned monster: no experience penalty in game.exe FUN_00535ab0, d2d takes experience and sets exp_lost), the chain tagged V/S/U, the differential plan, and the next missing proof
- [x] #2 listed in docs/upstream/pack-inventory with its readiness; lab/emu card draft if a run is needed
<!-- AC:END -->
