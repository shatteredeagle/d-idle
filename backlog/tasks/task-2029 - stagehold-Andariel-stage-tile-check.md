---
id: TASK-2029
title: 'stagehold: check our Andariel stage tile against the Rush script tile and the 3 second hold'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - probe
  - lane-lab
milestone: m-21
dependencies: []
priority: medium
ordinal: 2029000
card: "stagehold"
branch: agent/stagehold
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
owns:
  - "docs/probes/stagehold-2026-12.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Rush script stages at 22582,9612 and holds a radius 40 clear for 3 seconds before the pull (horde tools/RushThread.js:103-121); our stage world tile is read at run time and never recorded. Done when: the report holds our arrival tile, the distance to theirs, and whether the hold adds anything over the rings.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 one lab read of the arrival tile in three Andariel runs, no code
<!-- AC:END -->
