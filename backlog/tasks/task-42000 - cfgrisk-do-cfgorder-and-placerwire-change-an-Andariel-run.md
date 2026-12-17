---
id: TASK-42000
title: 'cfgrisk: do cfgorder and placerwire change a measured Andariel run versus the rc'
status: Done
verified: offline
assignee:
  - live-agent
created_date: '2026-12-10T15:00:00Z'
updated_date: '2026-12-10T15:00:00Z'
labels:
  - research
  - docs
  - lane-lab
milestone: m-16
dependencies: []
priority: medium
card: "cfgrisk"
branch: agent/cfgrisk
owns:
  - "docs/probes/cfgorder-placerwire-andariel-2026-12-10.md"
exclusive: []
contracts: []
result: "Read-only analysis: both changes give identical effective behaviour on the shipped-preset Andariel recert run (no dashboard edit, nothing earned); effcfg --app and --lab output identical rc vs main; no build or live run"
evidence: "merged to main, merge commit 9e7999f5d (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Docs only. Decide whether cfgorder (knob layering) and placerwire (vault placer) can change a measured Andariel run versus the rc 1767faa24.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Verdict per change with proof and the constructed differing cases
- [x] #2 effcfg --app and --lab diffed rc vs main
<!-- AC:END -->
