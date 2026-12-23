---
id: TASK-75557
title: 'r4taunt: live drill R4, does anything else end Taunt (state 27) in stock game.exe 1.14d within 60 s (claim for the upstream timed-state PR)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-23T15:09:00Z'
labels:
  - d2d
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 69305000
card: "r4taunt"
no_milestone: "unblocks the upstream PR candidate of the lane-decomp D4 pack (agent/tsd4pack)"
branch: agent/r4taunt
lane: next
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (drill not run)"
result: "not started: card only"
owns:
  - "docs/probes/timedstate-r4-live-2026-12-23.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: lane-decomp D4 pack docs/research/pr-timedstate-d4-evidence-pack.md section 7 (branch agent/tsd4pack 15ad8ffbca; text copied, not run). Claim under test (section 1): game.exe timed-state put FUN_0056e970 stores an end only for a length that is not 0 (0x56eb00..0x56eb1c); Taunt's Skills.txt row has no auralencalc so its length is 0 at every level and its state has no end event; d2d floors every curse-do length at 25 frames (components/game/fight/strike.cpp std::max(length, 25)), so a taunted monster loses the state after one second; proposed fix until = length == 0 ? ~0u : now + max(length, 25) * 40. Question: in stock game.exe 1.14d, does a monster that Taunt has been cast on still carry the taunt state (States.txt state 27) 60 seconds after the cast, with the caster standing still and the monster unable to reach it? Setup (lab, hidden instance, throwaway Barbarian with Taunt at level 1 and at level 10, created through the OOG tooling and recorded in docs/probes/test-characters.md with any setup cheat, CHEATED tag if used): one stationary or walled-in monster; cast Taunt; read the monster state list (or Taunt stat 25 damagepercent on its merged stat list, docs/d2-1.14d-memory.md) at 0 s, 2 s, 10 s, 60 s; same on the d2d lab binary with the debug verbs 'debug cast 137 unit <id>' and 'debug states' at the same times (docs/forkdbg.md). Looking for: game.exe still shows state 27 (or stat 25 at the Taunt value) at 60 s; d2d before the fix shows curse=137 gone by 2 s; on fid/timedstate-d4-r1 it stays. If game.exe drops it earlier, record the time and which event (monster think, target change) and send it back (claim C5 is then not 'never'). Rules: reading game memory only (no writes after start), hidden instance only, one instance, leave the character in town; the instance number comes from the coordinator (exclusive instance:iN to be added); no Battle.net. Lower priority than the gs pair. Done when: docs/probes/timedstate-r4-live-2026-12-23.md has the four-time table for game.exe level 1 and 10 and for d2d, with the verdict on the claim, or says NOT RUN with the reason.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 game.exe table (state 27 / stat 25 at 0, 2, 10, 60 s) at Taunt level 1 and 10, writes after start 0
- [ ] #2 d2d lab binary table at the same times (before-fix and fid/timedstate-d4-r1) and the verdict on the claim
<!-- AC:END -->
