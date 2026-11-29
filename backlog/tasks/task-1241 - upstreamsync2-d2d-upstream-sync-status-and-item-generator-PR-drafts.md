---
id: TASK-1241
title: 'upstreamsync2: d2d upstream sync status and item generator PR drafts'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T14:39:00Z'
labels:
  - docs
  - upstream-pr
dependencies: []
priority: medium
ordinal: 586000
card: "upstreamsync2"
lane: next
ship: on
evidence: "docs-only: git fetch + merge-tree of the private fork against upstream main, recorded in docs/probes/upstream-sync-2026-11-29.md; nothing posted"
owns:
  - "docs/probes/upstream-sync-2026-11-29.md"
  - "docs/upstream/drafts/"
exclusive:
  - "upstream-pr:itemgen"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

User asked 2026-11-29: are we in sync with d2d upstream, and did we open a PR for the rare item fixes (no: nothing is posted without the user's go). Done when the probe doc and the drafts are committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Sync status: upstream head, tags, our base, behind count, drift timer output, merge-tree preview, recommendation
- [ ] #2 Per-topic list: upstream already fixed vs real gap, for rare, crafted, forced affixes, base upgrade, cube output mods, ethereal cube outputs, cube make
- [ ] #3 One draft PR body per real gap in docs/upstream/drafts/, own words, V/S/U tags, oracle tables, tests, files, risk
- [ ] #4 Submission order and maintainer-attention points; nothing posted to GitHub
<!-- AC:END -->
