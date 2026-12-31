---
id: TASK-76040
title: 'uiunlocktree: design of the unlock tree view (talent-tree style) and the wire it needs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T02:23:00Z'
labels:
  - docs
  - research
  - lane-ui
dependencies: []
priority: medium
ordinal: 69463000
card: "uiunlocktree"
serves: "player:unlock tree"
no_milestone: "owner idea 2026-12-27 via coordinator; design first, no build until the wire is settled"
branch: agent/uiunlocktree
lane: next
verified: U
result: "design written (docs/ui-unlock-tree.md); not built; wire asks for lane-api in section 4; not verified live"
evidence: "docs/ui-unlock-tree.md read against ADR 0046, data/unlocks/*.json, internal/watch/automationapi.go"
owns:
  - "docs/ui-unlock-tree.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 02:25'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner idea 2026-12-27: unlocks shown like a Diablo II talent tree (ADR 0046 item 8, card 5). Design only; do not build before lane-api settles the data shape. Wire asks are in section 4 of the doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/ui-unlock-tree.md lists the view, the wire asks for lane-api and the dependencies on the engine and data cards
<!-- AC:END -->
