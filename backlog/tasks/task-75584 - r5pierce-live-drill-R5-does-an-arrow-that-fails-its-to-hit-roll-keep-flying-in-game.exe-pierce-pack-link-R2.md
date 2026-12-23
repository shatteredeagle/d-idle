---
id: TASK-75584
title: 'r5pierce: live drill R5, does an arrow that fails its to-hit roll keep flying in game.exe (pierce pack link R2)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-23T16:19:00Z'
labels:
  - d2d
  - drill
  - lane-lab
dependencies: []
priority: low
ordinal: 69307000
card: "r5pierce"
no_milestone: "unblocks the upstream PR candidate of the lane-decomp pierce pack (agent/piercepack)"
branch: agent/r5pierce
lane: next
verified: U
controls: TODO
partial: true
partial_reason: "card filed, work not started (drill not run)"
result: "not started: card only"
owns:
  - "docs/probes/pierce-r5-live-2026-12-23.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: lane-decomp pierce pack docs/research/pr-pierce-evidence-pack.md (branch agent/piercepack 655d1d475c, section "Lab card DRAFT", text adapted, drill not run). Claim: a Pierce row (28 rows, arrows, javelins, throwing weapons; tools/emu/pp_rows.py) with ToHit and CollideKill and no hit/damage function, explosion or NextHit: when its to-hit roll (FUN_0057d9b0) FAILS, game.exe FUN_005adf10 does not end the missile (d2d Fight::skill_missile_hits ends every CollideKill missile after its strike, hit or miss). The pack has the differential against game.exe's own code; its one unverified link (R2) is real play: does an arrow that misses a monster keep flying and then hit the next one. Question: in the live game, does an arrow that fails its to-hit roll keep flying, and does the d2d lab binary built from the tip match? Setup (hidden instance, throwaway Amazon with a bow created through the OOG tooling, recorded in docs/probes/test-characters.md): three Fallen (or any Block 0 kind) in a line 4 to 10 subtiles apart; a low hit chance by raising a monster's defense (U: which debug verb sets monster defense; otherwise take the natural miss rate); shoot a plain arrow 100 times at the first monster with the missile list sampled each tick. Look for: a missile still listed after a miss on the first monster and a later hit on the second. Expected: parent lab binary, the arrow disappears at the first monster after a miss; tip binary and game.exe, it flies on. Rules: reading only (no memory writes after start), hidden instance only, instance number from the coordinator (exclusive instance:iN to be added), no Battle.net, leave the character in town, stop the own instance. Low priority behind the Act 2 rows. Done when: docs/probes/pierce-r5-live-2026-12-23.md has the 100-shot table (misses, misses that kept flying, second-monster hits) for game.exe, parent and tip lab binaries with the verdict, or says NOT RUN with the reason.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 100-shot table on game.exe (misses, misses that kept flying, second-monster hits), writes after start 0
- [ ] #2 same table on the parent and tip d2d lab binaries and the verdict on the claim
<!-- AC:END -->
