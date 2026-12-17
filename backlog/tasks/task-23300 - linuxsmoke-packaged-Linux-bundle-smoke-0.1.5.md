---
id: TASK-23300
title: 'linuxsmoke: packaged Linux bundle smoke 0.1.5'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T20:00:00Z'
updated_date: '2026-12-08T20:15:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 735000
card: "linuxsmoke"
no_milestone: "follows macrelease line"
branch: agent/linuxsmoke
lane: next
verified: live
owns:
  - "docs/probes/linux-bundle-smoke-2026-12-08.md"
evidence: "headless run of the 0.1.5 linux bundle on the worker host, curl checks recorded in the probe"
result: "Linux bundle smoke passed: characters lists the hero, gamecheck ready, /watch 200, no token 401, stop clean. Verified live. Finding: didle open launches the browser and leaves a tray process."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: confirm the packaged Linux app lists a hero and answers the dashboard basics. Done when: probe doc records the checks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 smoke run recorded in docs/probes/linux-bundle-smoke-2026-12-08.md
<!-- AC:END -->
