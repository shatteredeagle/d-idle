---
id: TASK-16742
title: 'updatepath: design the d.idle update path after the feed retirement'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T05:20:00Z'
updated_date: '2026-12-08T05:20:00Z'
labels:
  - ops
  - chore
  - lane-ship
dependencies: []
priority: high
ordinal: 735200
card: "updatepath"
no_milestone: "release gate item: update path (docs only)"
branch: agent/updatepath16742
lane: next
verified: offline
owns:
  - "docs/design/update-path-2026-12-08.md"
evidence: "docs only; code read at origin/main af8496ef9 and tags didle-v0.1.4/0.1.5; read-only GitHub checks 2026-12-08 (gh api releases and releases/latest, curl -I of the asset URL); tools/preflight-local.sh"
result: "Design doc docs/design/update-path-2026-12-08.md: the stand-alone client never used the retired feed (it asks the GitHub Releases API directly); 0.1.4 is blocked by the rc/prerelease channel and the darwin asset in MANIFEST.json, not by the feed. Recommends stable releases, a frozen MANIFEST.json plus MANIFEST-darwin.json, a second d.idle-only key, update_check off with Check now, a data backup fix; 8 cards (about 24.5 agent-hours) and 5 owner decisions. Docs only, nothing verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the update feed was retired 2026-12-07 and 0.1.4 cannot update to 0.1.5; the release gate needs a decided update path. Done when: a decision-ready design doc with cards and owner decisions exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/design/update-path-2026-12-08.md answers the seven questions with V/S tags
- [x] #2 cards with agent-hours and non-overlapping owns, and the owner decisions listed
<!-- AC:END -->
