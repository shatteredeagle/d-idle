---
id: TASK-74942
title: 'monsterblock: fid/monster-block-r2 (P07 monster block gate)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:22:00Z'
updated_date: '2026-12-17T17:19:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68966000
card: "monsterblock"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/packcards
lane: next
verified: U
result: "Pack written, PROOF: incomplete (no-go today): the claim is still unmerged and the d2d rule still wrong on the 2026-12-11 upstream ref, but r2 is on a 2,700-commit-old base, Monster::target moved to ai/units.hpp, the verifier covered r1 only, full ctest unread, U links L5 to L7 narrowed to limits, five lab cards drafted. Docs only, nothing run, verified: U."
evidence: "docs/research/pr-monster-block-evidence-pack.md; read-only git queries on the fork checkout (V read); numbers copied from decomp43/44 (S), none re-run"
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode, take one of the best two packs (docs/upstream/pack-inventory-2026-12-17.md) to 'passes the contract'. Done when: pack on branch; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 evidence pack written per docs/contracts/upstream-pr.md with PROOF: complete or PROOF: incomplete and the named missing proof
- [x] #2 every U link in the chain verified or listed as a narrowed limit; lab differential card drafted if one is needed
<!-- AC:END -->
