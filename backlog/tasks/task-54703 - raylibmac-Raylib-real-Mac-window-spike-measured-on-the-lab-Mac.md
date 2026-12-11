---
id: TASK-54703
title: 'raylibmac: Raylib real Mac window spike (measured on the lab Mac)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T04:23:00Z'
labels:
  - docs
  - research
milestone: m-19
dependencies: []
priority: medium
ordinal: 52904000
card: "raylibmac"
branch: agent/raylibmac
lane: next
verified: U
owns:
  - "experiments/raylib-mac/**"
  - "docs/research/ui-mac-window-raylib-2026-12-10.md"
  - "docs/research/data/ui-mac-raylib/**"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Raylib 5.5 (C) window on the lab Mac draws Live, quest strip and Vault grid with tooltip glow from the real local API
- [x] #2 Measured on the Mac: first paint, RSS, idle CPU, scroll p50/p95, bundle and codesign, glow cost
- [x] #3 Pixel diff Mac vs Linux, code size, accessibility and GL notes; doc written
<!-- AC:END -->
