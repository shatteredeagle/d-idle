---
id: TASK-74987
title: 'pvpdeath: game.exe skips the death experience penalty when a player or player-owned monster kills; d2d still takes it (one claim, candidate pack)'
status: To Do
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
branch: agent/pvpdeath
lane: later
verified: U
partial: true
partial_reason: "box 2 asks for a row in docs/upstream/pack-inventory, a shared file this card does not own: the proposed row and the lab card draft are in the pack (sections 7 and 8)"
result: "V run in the emulator, no live game. Phase 1 only: claim stated with the exact game.exe condition (FUN_00535ab0 0x535ac4..0x535adb: killer type 0, or killer owner type 0, skips FUN_005359f0), upstream a1d3292c4 checked (not fixed; gold half fixed by d5b52a012), oracle extended with killer kinds on fork branch fid/pvp-death-exp-r1 (tip 4387e4e0f, private remote), parent counts per kind on 120,000 cases (kinds 2/3/4: game.exe tells the corpse 0, d2d 62,315; experience column differs in 62,393). No d2d fix written. Pack PROOF: incomplete; the inventory listing is a proposed row only (shared file)."
evidence: "disasm.py 535ab0 and 58f0d0; git fetch upstream and git log; death_penalty.py game cases KIND and test_death_penalty --death-penalty cases KIND for KIND 0..4 on 120,000 cases (seed 1); per-column diff"
owns:
  - "docs/research/pr-pvp-death-penalty-evidence-pack.md"
exclusive: []
contracts: []
updated_date: '2026-12-18 01:06'
remaining: "AC 2 pack-inventory row (shared file this card does not own; proposed row is in the pack, sections 7 and 8). (hygsweep 2026-12-22: no unmerged agent branch and not in the merge queue (hygiene in_progress_idle); set In Progress when work restarts.)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: found by the Opus verifier of death-corpse-exp-r2 (0 of 2,000 probe cases told the corpse anything when the killer was a player or a player-owned monster). Source: docs/research/pr-death-corpse-verifier-r2.md and pack section 10.1 (agent/dcfix). Done when: pack on branch; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pack states the claim (killer is a player or a player-owned monster: no experience penalty in game.exe FUN_00535ab0, d2d takes experience and sets exp_lost), the chain tagged V/S/U, the differential plan, and the next missing proof
- [ ] #2 listed in docs/upstream/pack-inventory with its readiness; lab/emu card draft if a run is needed
<!-- AC:END -->
