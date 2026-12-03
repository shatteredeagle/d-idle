---
id: TASK-1241
title: 'upstreamsync2: d2d upstream sync status and item generator PR drafts'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T14:39:00Z'
updated_date: '2026-11-29T14:53:00Z'
labels:
  - docs
  - upstream-pr
milestone: m-8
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
result: "Not in sync: our line (integrate-20261129 on rebase-20261128, base 28a6c6491 of 2026-11-27) is 194 upstream commits behind main 10cc53438 (v0.15.0 contained); drift timer says rebase due; merge-tree 5 small conflicts; recommend rebase now, before the integrate rollout. No itemgen PR was opened; upstream ported the rare roll itself (#730); 6 real gaps drafted in docs/upstream/drafts/itemgen-*.md (cube flags, cube mods, base upgrade, crafted, forced affix, class affix); before counts on upstream owed. Read-only, nothing posted, not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

User asked 2026-11-29: are we in sync with d2d upstream, and did we open a PR for the rare item fixes (no: nothing is posted without the user's go). Done when the probe doc and the drafts are committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sync status: upstream head, tags, our base, behind count, drift timer output, merge-tree preview, recommendation
- [x] #2 Per-topic list: upstream already fixed vs real gap, for rare, crafted, forced affixes, base upgrade, cube output mods, ethereal cube outputs, cube make
- [x] #3 One draft PR body per real gap in docs/upstream/drafts/, own words, V/S/U tags, oracle tables, tests, files, risk
- [x] #4 Submission order and maintainer-attention points; nothing posted to GitHub
<!-- AC:END -->
