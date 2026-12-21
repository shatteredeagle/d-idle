---
id: TASK-74961
title: >-
  packinv2: correct the cairn row, find the third PR candidate, rank the lab
  differentials
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:39:00Z'
updated_date: '2026-12-17T17:19:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68970000
card: "packinv2"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/packinv2
lane: now
verified: "offline"
result: "Cairn row corrected: merged upstream (d8c4c89ad, 2026-11-18), fork branch r2 exists. Audit of every fork fid/* branch against upstream main d4533c915 (read only): 7 stems without a PR of ours; 2 still open (monster-block, death-corpse-exp), 1 merged (merc-levelup-life = #604), 3 oracle-only, 1 cairn merged; P08 partly merged. Third candidate: death-corpse-exp. Lab differentials ranked with 7 card drafts. Docs only, nothing run or posted; not verified live. | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "gh pr list (199 PRs), gh api commits/main and contents (GET), git diff upstream/main...fid/* on the fork checkout; docs/upstream/pack-inventory-2026-12-17.md section 0b, 5, 6 | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/upstream/pack-inventory-2026-12-17.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode keeps 3 PRs open; both best packs are NO-GO today. Done when: inventory corrected and the lab list ranked; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cairn row says merged upstream (d8c4c89ad); fid/cairn-portal-r2 and every other unposted fork branch checked against upstream main
- [x] #2 third candidate named (or none) with its next missing proof; lab differentials ranked per pack with card drafts
<!-- AC:END -->
