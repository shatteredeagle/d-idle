---
id: TASK-3150
title: >-
  necroctl: shared-judge regression check, Paladin and Sorceress against the
  necrosolid tip
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T23:00:00Z'
updated_date: '2026-12-06T23:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 737000
card: "necroctl"
no_milestone: "release gate earned-leveling path"
branch: agent/necroctl
lane: now
verified: live
ship: on
owns:
  - "data/seeds/heldout.d/necroctl.json"
  - "docs/probes/shared-judge-check-2026-12-06.md"
evidence: "Mac lab M1 bossarena jobs 20261206-144743-20454c-0f8d7a (pal-base), 20261206-153140-27681f-a2bfec (pal-tip), 20261206-161927-2b607b-67eae0 (sorc-base), 20261206-170525-312938-a375e0 (sorc-tip); writes after start 0 in all 48 runs."
result: "Paladin base 12/12 vs tip 11/12, Sorceress 12/12 vs 12/12 under the killtime judge; the judge change only flips RED to GREEN; no regression detectable at n=12 (Paladin tip seed 6606 died in Catacombs 2 before Andariel). Verified live on the Mac lab, uncheated. Doc: docs/probes/shared-judge-check-2026-12-06.md."
controls: |
  1 claim: direction only; no regression detectable at n=12 per arm for the necrosolid judge and approach change, label V live.
  2 measured event: Andariel dead by runner judge (combat kill or killtime); budget end without it is a miss.
  3 entry: fresh Paladin and Sorceress level 18, auto gear, merc on, from town (bossarena row), source fresh.
  4 gear and supply: gear auto, belt hp1,hp1,mp1,mp1; no drops needed.
  5 seeds: held-out register data/seeds/heldout.d/necroctl.json, Paladin 6600-6611, Sorceress 6620-6631, fresh, n=12 per arm, same seeds on both arms.
  6 code: base origin/main d3982f275 vs tip b15a0a1e1 merged in; engine and data version equal on M1.
  7 clock: budget 45 virtual minutes, ARENA_PARALLEL=1, M1 one slot.
  8 judge: runner verdict; base arms ran the old judge, observer killtime re-judge by summ.py.
  9 can fail: seeds 6606 (Paladin tip) ended RED, so the assert can fail.
  10 rule: no pass threshold; a drop of 2 or more seeds per class would block the necrosolid merge, otherwise record only.
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the necrosolid tip changes shared bossarena judge and Andariel approach code. Done when: Paladin and Sorceress held-out seeds run on base and tip with writes after start 0 and the verdict is recorded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Four arms of 12 seeds each ran on the Mac lab with writes after start 0
- [x] #2 Flip list and regression read written to docs/probes/shared-judge-check-2026-12-06.md
<!-- AC:END -->
