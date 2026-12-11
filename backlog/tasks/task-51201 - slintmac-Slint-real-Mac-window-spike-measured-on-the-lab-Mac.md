---
id: TASK-51201
title: 'slintmac: Slint real Mac window spike (measured on the lab Mac)'
status: Proposed
assignee:
  - live-agent
created_date: '2026-12-11T01:49:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 50301000
card: "slintmac"
no_milestone: "one-day spike, owner decision 2026-12-10: real-Mac-window test of Slint and Flutter side by side"
branch: agent/slintmac
lane: next
verified: U
owns:
  - "experiments/slint-mac/**"
  - "docs/research/ui-mac-window-slint-2026-12-10.md"
  - "docs/research/data/ui-mac-slint/**"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Slint window on the lab Mac (arm64) shows Live from the real local API (SSE), Vault grid with tooltip, quest strip; close works
- [ ] #2 Measured on the Mac: first frame, RSS, idle CPU, size, 2x, scroll p50/p95, cold start
- [ ] #3 Pixel diff Mac vs Linux render; bundle and codesign facts; doc written
<!-- AC:END -->
