---
id: TASK-75024
title: 'loadsens: do deaths and results depend on host load'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T05:23:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-14
dependencies: []
priority: medium
ordinal: 68999000
card: "loadsens"
branch: agent/loadsens
lane: next
verified: U
owns:
  - "docs/probes/load-sensitivity-2026-12-18.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Question from the owner 2026-12-18: GK 6150-6152 had 15-20 deaths at 800 game minutes vs 12 for GS 6131 at load 26-28. Check from existing journals (no new runs): per run, deaths per equal game minute against the 5-minute load average at that time, and any wall-clock timeouts in the bot or runner that fire under load. Report whether load can shift results. Read-only, docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 table deaths per 100 game minutes vs load for the finished Sorceress runs
- [ ] #2 list of wall-clock timeouts that depend on load, with file:line
<!-- AC:END -->
