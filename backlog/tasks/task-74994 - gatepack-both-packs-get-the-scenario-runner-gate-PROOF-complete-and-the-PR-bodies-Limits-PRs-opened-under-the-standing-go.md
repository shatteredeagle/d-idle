---
id: TASK-74994
title: >-
  gatepack: both packs get the scenario-runner gate (PROOF complete) and the PR
  bodies' Limits; PRs opened under the standing go
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T22:30:00Z'
updated_date: '2026-12-17T22:54:00Z'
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
result: "Docs only; nothing pushed or posted. Both packs cite the scenario-runner gate (monster-block r4: GO for melee at Normal; death-corpse r3: GO) with its numbers and the not-covered list in Limits (packs and both body drafts). PROOF: complete for each, scoped by those Limits; gate 8 (spacing) is the owner's check at push time. Upstream main moved to a1d3292c4 (5 missile-port commits): both branches merge-tree clean, so no rebase branch; pr_guard 0/0 on both against current main. Commit hygiene verified (owner noreply identity, Agent: Claude Code, no Co-Authored-By, diffs have no game data). Whole ctest on the death-corpse branch: same 20 failures as clean main. The PR commands are prepared in the packs, not run. The merged tree was not rebuilt (U)."
evidence: "git fetch upstream; git merge-tree --write-tree upstream/main <branch>; tools/pr_guard.py upstream/main <branch>; git log --format on both branches; git diff --name-only; ninja -j6 -k 0 and ctest -j4 on the death-corpse r3 tree; read of docs/probes/sr-gate-monster-block-death-corpse.md"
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
- [x] #1 both packs cite the scenario-runner gate doc (sr-gate-monster-block-death-corpse.md) as the 'nothing else moved' proof, with its numbers and the NOT-covered list in Limits; PROOF line and posted: lines honest
- [x] #2 pr_guard re-checked on fid/monster-block-r4 and fid/death-corpse-exp-r3 against current upstream main; both rebased if main moved (counts rerun)
<!-- AC:END -->
