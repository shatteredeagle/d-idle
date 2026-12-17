---
id: TASK-74978
title: >-
  mbrun3: monster-block verifier report attached, PR body and Limits fixed,
  commits re-authored plan
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T19:24:00Z'
updated_date: '2026-12-17T19:39:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68980000
card: "mbrun3"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/mbrun3
lane: now
verified: U
result: "Docs plus fork work, no game. Verifier report (GO WITH FIXES) attached verbatim; pack section 14 lists F1-F5 with status; body rewritten (commits, m14 caught, m18 equivalent, Limits). Fork: fid/monster-block-r4 tip 87b31853b on the private remote, three commits authored and committed by the owner noreply identity, tree hash identical to r3 (d41281baab3784aa76ddd999f047c79f89786f99 both), pr_guard 0/0. Determinism hashes not run: no allowed way for an agent; lab card draft in the pack. PROOF stays incomplete."
evidence: "git rev-parse fid/monster-block-r3^{tree} fid/monster-block-r4^{tree}; git log --format on r4; tools/pr_guard.py upstream/main fid/monster-block-r4; read of tools/d2ddet/pair.sh and docs/d2d-determinism.md"
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
  - "docs/upstream/bodies/monster-block-body.md"
  - "docs/research/pr-monster-block-verifier-r3.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode; monster-block r3 verifier says GO WITH FIXES. Done when: docs updated; fork commits re-authored on a new branch with identical tree; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 verifier report (GO WITH FIXES) attached verbatim; pack lists each finding F1-F5 with its fix and status
- [x] #2 PR body draft current (commit list, m14/m18 corrected, Limits paragraph incl. uniques/champions/MonEquip, D3 monsters outside spawn_monsters, pets never block, determinism hashes not run)
<!-- AC:END -->
