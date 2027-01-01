---
id: TASK-75981
title: >-
  chanchk: do we need separate rc and stable release channels? options A/B/C
  (doc only)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T18:34:00Z'
updated_date: '2026-12-27T19:16:00Z'
labels:
  - ops
  - research
  - lane-ops
dependencies: []
priority: low
ordinal: 69441000
card: "chanchk"
no_milestone: "ops process doc, no milestone"
branch: agent/chanchk
lane: next
verified: U
result: "Doc docs/process/channel-simplification-2026-12-27.md written; recommends B (rename labels only, wire values rc/stable frozen by installed clients) plus a publish-time flag check, C not yet. Doc only, not verified live."
evidence: "gh release list/view/download (read-only), reading internal/didleupdate, release scripts and workflows"
owns:
  - "docs/process/channel-simplification-2026-12-27.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner approved 2026-12-27 via coordinator. Doc only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc states what each channel guards (what stable installs refuse) and whether any install exists on either channel, every claim tagged V or U
- [x] #2 Doc gives options A (keep), B (rename rc to preview, open stable when G1-G5 green), C (one channel, gates enforced at publish): per option code/manifest/docs changes, risk to 0.1.10 installs and the update path, and a recommendation
- [x] #3 No code, manifest or workflow change; tools/preflight-local.sh clean
<!-- AC:END -->
