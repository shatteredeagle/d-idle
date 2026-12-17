---
id: TASK-74994
title: 'gatepack: both packs get the scenario-runner gate (PROOF complete) and the PR bodies'' Limits; PRs opened under the standing go'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T22:30:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68986000
card: "gatepack"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/gatepack
lane: now
verified: U
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
  - "docs/research/pr-death-corpse-evidence-pack.md"
  - "docs/upstream/bodies/monster-block-body.md"
  - "docs/upstream/bodies/death-corpse-exp-body.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing go; gate result from the lab (agent/sr-gate 320c161e9). Done when: packs updated and the PRs opened (or the reason they were not); each PR reported to the coordinator in one line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 both packs cite the scenario-runner gate doc (sr-gate-monster-block-death-corpse.md) as the 'nothing else moved' proof, with its numbers and the NOT-covered list in Limits; PROOF line and posted: lines honest
- [ ] #2 pr_guard re-checked on fid/monster-block-r4 and fid/death-corpse-exp-r3 against current upstream main; both rebased if main moved (counts rerun)
<!-- AC:END -->
