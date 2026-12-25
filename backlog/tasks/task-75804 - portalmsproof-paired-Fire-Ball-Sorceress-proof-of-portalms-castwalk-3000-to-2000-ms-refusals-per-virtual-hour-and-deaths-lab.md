---
id: TASK-75804
title: 'portalmsproof: paired Fire Ball Sorceress proof of portalms (cast+walk 3000 to 2000 ms): refusals per virtual hour and deaths (lab)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T18:25:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 69382000
card: "portalmsproof"
no_milestone: "portalms proof, coordinator request 2026-12-25"
branch: agent/seedsbatch
lane: next
partial: true
partial_reason: "card only, nothing run yet"
result: "seeds registered, nothing run: portalmsproof 6683 (control b324610be8) and 6684 (treatment c46da2bb86); Amazon quivercheck pair 6685 (control c46da2bb86) and 6686 (treatment b5043f9e13) in quiverproof.json. Not verified live."
verified: U
evidence: "python3 -I data/seeds/check.py clean; go test -count=1 -p 1 ./internal/scenario ok"
controls: TODO
owns:
  - "docs/probes/portalmsproof-2026-12-25.md"
  - "data/seeds/heldout.d/portalmsproof.json"
  - "data/seeds/heldout.d/quiverproof.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: coordinator, portalms (bot.portalCastMs and bot.portalWalkMs 3000 to 2000, main #4324, config hash 81932c53f3f6). Paired arm on level.fresh-andariel-sorc-b (Fire Ball Sorceress): treatment = pin c46da2bb86 or later, control = pin b324610be8 (main before #4324, no portalms). Each tree runs its own fresh seed: a seed spent on one tree is spent for the other, so two distinct never-run seeds registered by a worker before any run (one per tree; more pairs only with more seeds). Earned, writes after start 0, sidecar on (both pins contain the ff797a3a55 fix; check with git merge-base). Read per arm: portal cast refused lines per virtual hour (the fields obsKnown, obsDps, exposureSec of refuselog 32c3749d42), deaths per Andariel run, Andariel kill yes or no and vmin. Gate: refusals per vh against the earlier 8.5 to 18.5 (below 2 is the old gate target; report the number, do not call it a pass or fail). One seed per arm is a read, not a verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Two fresh registered seeds (one per tree), both pins in ARM.txt, Earned, writes after start 0, sidecar present
- [ ] #2 Per arm: refusals per vh, deaths per Andariel run, kill and vmin; number against the 8.5 to 18.5 baseline; no default flips
<!-- AC:END -->
