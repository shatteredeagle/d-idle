---
id: TASK-75350
title: >-
  pvpdeath5: pvp-death two-player gate (scenario runner loader extended, base vs
  fix)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T13:46:00Z'
updated_date: '2026-12-22T14:16:00Z'
labels:
  - docs
  - upstream-pr
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 69211000
card: "pvpdeath5"
branch: agent/pvpdeath5
lane: next
verified: U
result: "two-player gate V run: Fire Bolt and Spirit Wolf kills lose experience in base (7879 to 7876), none in fix; zombie control identical; fork branches gate-pvp5-fix c1ac9c302 and gate-pvp5-base aabfad9bd private; not verified live; PROOF stays incomplete for the PR slot"
evidence: "scenario-run base vs fix x2 on 3 files, docs/probes/sr-gate-pvp-death-exp.md; tools/preflight-local.sh"
owns:
  - "docs/research/pr-pvp-death-penalty-evidence-pack.md"
  - "docs/upstream/bodies/pvp-death-penalty-body.md"
  - "docs/probes/sr-gate-pvp-death-exp.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 loader answer: second hero, hostile, player killer, pet killer (kinds 2 and 3) placed in the scenario runner; scenarios written
- [x] #2 base vs fix run twice each: kind 2 and 3 no loss in fix, kind 1 identical; fork branches pushed private
- [x] #3 pack, body and probe doc updated; claim wording stated
<!-- AC:END -->
