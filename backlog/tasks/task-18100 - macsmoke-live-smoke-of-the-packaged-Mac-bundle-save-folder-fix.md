---
id: TASK-18100
title: 'macsmoke: live smoke of the packaged Mac bundle (save-folder fix)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T07:30:00Z'
updated_date: '2026-12-08T07:30:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "macsmoke"
no_milestone: "follows macrelease line"
branch: agent/macsmoke
lane: next
verified: live
owns:
  - "docs/probes/mac-bundle-smoke-2026-12-08.md"
evidence: "docs/probes/mac-bundle-smoke-2026-12-08.md: unsigned bundle of main 6c25da7b9 on the M4, packaged layout, GET /api/characters lists the hero (200), gamecheck ready"
result: "Verified live on the M4 (unsigned bundle 0.1.5-smoke, packaged data layout, throwaway lab hero): /api/characters lists the hero, gamecheck ok, page has the header. The Setup page auto-open itself was not observed (no browser); inferred from gamecheck ready:true."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner saw 'No saves yet' with a hero present. Done when: the packaged bundle lists a hero from the packaged data layout.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Unsigned bundle of main run headless on the M4, /api/characters lists the hero
- [x] #2 Evidence recorded, everything started on the M4 stopped and removed
<!-- AC:END -->
