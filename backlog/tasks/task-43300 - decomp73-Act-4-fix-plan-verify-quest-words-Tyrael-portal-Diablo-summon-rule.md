---
id: TASK-43300
title: 'decomp73: verify the Act 4 fix plan under the emulator (quest words 26/27, Tyrael portal, Diablo summon rule)'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 4330000
card: "decomp73"
no_milestone: "settles the S/U items of the act4plan card list before anyone codes the Act 4 fixes; a one-off decomposition"
branch: agent/decomp73
lane: next
verified: U
owns:
  - "docs/research/decomp73-act4-verify-2026-12-10.md"
  - "tools/emu/d73_*"
  - "docs/research/data/decomp73-*"
exclusive: []
contracts: []
evidence: ""
result: ""
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Run game.exe's own Act 4 quest code under the emulator to settle A4-2 (which quest word is Terror's End and which the Hellforge, and the conflict with docs/saves.md:33), A4-1 (what entering object 566 needs) and A4-3 (the Diablo summon rule), then the other S/U items of docs/research/act4-fix-plan-2026-12-10.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [ ] #1 A4-2 settled with a V run and the saves.md:33 conflict resolved
- [ ] #2 A4-1 and A4-3 settled from the real entry of the operate functions
- [ ] #3 The other S/U items classified; what changes in the fix plan stated
<!-- AC:END -->
