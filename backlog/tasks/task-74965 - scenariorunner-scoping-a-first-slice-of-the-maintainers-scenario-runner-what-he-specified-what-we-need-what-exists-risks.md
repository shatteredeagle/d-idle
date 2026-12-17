---
id: TASK-74965
title: >-
  scenariorunner: scoping a first slice of the maintainer's scenario runner
  (what he specified, what we need, what exists, risks)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T17:01:00Z'
updated_date: '2026-12-17T17:29:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68971000
card: "scenariorunner"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/scenariorunner
lane: now
verified: U
result: "Scoping doc docs/research/priorart/scenario-runner-slice.md: maintainer spec, our needs vs fork patches, upstream tree at d4533c915 (no runner on main), first slice, ranked ask list, risks. Docs only, nothing posted; verified U."
evidence: "gh api GET of modding.md and the git tree of main; repo reads named in the doc; tools/preflight-local.sh"
owns:
  - "docs/research/priorart/scenario-runner-slice.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner told the maintainer we would look into getting the scenario runner created. Done when: scoping doc on branch; the owner decides what to send.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc covers: the maintainer's spec, what our drills/scenarios/differentials need (V/U from the repo), what exists on upstream d4533c915, the smallest first slice with files/size/determinism proof, questions for him
- [x] #2 risks listed: fork conflicts, GPL, same-day private-remote push, lane time vs SoloLeveling; nothing posted anywhere
<!-- AC:END -->
