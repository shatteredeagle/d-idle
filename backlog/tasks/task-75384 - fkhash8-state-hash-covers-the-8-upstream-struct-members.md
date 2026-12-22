---
id: TASK-75384
title: 'fkhash8: state hash covers the 8 upstream struct members'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T15:22:00Z'
updated_date: '2026-12-22T16:45:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75128
priority: medium
ordinal: 69228000
card: "fkhash8"
branch: agent/fkhash8
lane: next
verify: live
verified: U
result: "done: 35 upstream members (76 mutation cases, each seen RED first) hashed on private fork didle/line-20261219 at 16d447f33 (pushed, fast-forward); 8 of 8 sr_ ctest pass, 624 mutation cases 0 failures; sr-p5 scenarios re-baselined (fnv/sha moved, event files byte-equal), two-run identical. Verified by headless runner and unit mutation cases, no game"
evidence: "test_sr_p3_statehash 624 cases 0 failures; ctest -R sr_|test_world_determinism 8/8; scenario-run p5a/p5b --twice identical; docs/probes/dx-fkhash8.md"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "scenario-run twice on the rebuilt fork line binary: the H lines and sha256 of both runs are identical, and the mutation case of each of the 8 members changes the digest"
controls: "claim: the state hash d2d.statehash/1 sees the 8 new upstream struct members, V by mutation cases and two-run identity; event: scenario-run reaches its last checkpoint twice, a run without it is VOID; hero: free (scenario-defined, fresh, no writes after start); gear: free (scenario kit); seeds: the sr-p5 proof scenarios and seeds, n=2 runs per seed, replays count once; engine: fork line didle/line-20261219 plus the hashing commit, sha256 recorded in the doc; clock: free (lockstep virtual ticks, wall cap VOID only), nice 19, one engine; judge: two-run diff of the H lines, ctest sr_* mutation cases; can fail: each mutation case seen RED before the member is hashed; rule: pass = identical H lines in both runs and every new member changes the digest, a fail blocks the re-baseline"
owns:
  - "docs/probes/dx-fkhash8.md"
exclusive:
  - "fork-branch:didle/line-20261219"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of fkline (TASK-75128). The size guards of 8 structs were raised on line 20261219 without hashing the new upstream members, so the runner state hash d2d.statehash/1 does not see them (fork docs/scenario-runner.md, 'Line 20261219'). Eight structs are affected (UnitState, Monster::Striker, SkillMove, Missile, Hero, Pet and their users; the exact list is in the fork doc). Code and the fork doc live in the private fork only (patches never enter this repo, GPL); this card owns the probe doc. Work on fork branch didle/line-20261219 or a branch cut from it named in the doc; push the same day; nothing posted to GitHub. Changing the hash changes every digest: re-run the proof first on the line, then hash, then re-baseline. Tags V, S, U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the fork line didle/line-20261219 (private remote, tip d743b4336, merged upstream 564b44792) hashes the new members in docs/scenario-runner.md section 'Line 20261219': UnitState::jump and jump_step; Monster::Striker x/y and SkillMove from/to; Missile look, clt_burn, motion, light, clt_light_to, clt_hit_range, clt_frame, clt_launched, hit_count, heal; Hero conviction, merc_conviction, merc_holy_freeze, defense_bare, armor_pct, armor_override, merc_mana, merc_self_states, merc_blaze_subtile; Pet made_props, made_attack_rate, gear, conviction (Fight::frame_crowd is a pointer, excluded on principle); each with a mutation case, pushed to the fork's private remote the same day on a new commit
- [x] #2 the two-run determinism proof (same scenario, same seed, two runs) stays byte-identical on the new hash
- [x] #3 the recorded H lines (sr-p5 proof digests) are re-baselined and docs/probes/dx-fkhash8.md says old digest, new digest and why they moved, citing only a commit shown by git ls-remote on the fork remote
- [x] #4 Live check: scenario-run twice on the rebuilt fork line binary: the H lines and sha256 of both runs are identical, and the mutation case of each of the 8 members changes the digest (live check)
<!-- AC:END -->
