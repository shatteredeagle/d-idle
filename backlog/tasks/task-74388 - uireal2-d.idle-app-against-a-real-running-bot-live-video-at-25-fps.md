---
id: TASK-74388
title: 'uireal2: d.idle app against a real running bot, live video at 25 fps'
status: Done
assignee:
  - live-agent
created_date: '2026-12-13T19:37:00Z'
labels:
  - watch
  - probe
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68741000
card: "uireal2"
result: "Real game bot on i4: data and pause/resume work; /stream 25.01 fps, 0 gaps over 80 ms (loopback and Mac client); window not run (Mac locked); 2 findings. Verified live, no window. Closed Done 2026-12-20 (verify6): verified live."
branch: agent/uireal2
lane: next
verify: live
verified: live
controls: TODO
evidence: "merge commit 4ec5b9e85f. Closed 2026-12-20 (backlog cleanup verify6): real-bot check on a lab instance, /stream 25.01 fps and pause/resume measured; record docs/probes/ui-real-bot-2026-12-13.md"
owns:
  - "docs/probes/ui-real-bot-2026-12-13.md"
  - "ui/tools/realbot2.sh"
exclusive:
  - "instance:i4"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Real bot: data per section, pause/resume, /stream fps recorded
- [x] #2 Launcher and token-file checks, Mac contract checks recorded
<!-- AC:END -->
