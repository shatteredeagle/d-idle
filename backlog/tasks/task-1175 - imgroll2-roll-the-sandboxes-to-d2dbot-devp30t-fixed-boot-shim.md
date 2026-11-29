---
id: TASK-1175
title: 'imgroll2: roll the sandboxes to d2dbot:devp30t (fixed boot shim)'
status: Done
assignee:
  - live-agent
created_date: '2026-11-29T00:32:00Z'
updated_date: '2026-11-29T04:45:00Z'
labels:
  - container
  - chore
milestone: m-12
dependencies: []
priority: medium
ordinal: 558000
card: "imgroll2"
lane: now
ship: on
evidence: "docs/probes/image-rollout2-2026-11-28.md: six sandboxes recreated on devp30t, 30-minute watch each, autodeploy deploy to the canary passed its watch"
owns:
  - "docs/probes/image-rollout2-2026-11-28.md"
exclusive: []
contracts: []
result: "verified live: all six sandboxes recreated on d2dbot:devp30t (shim 07553152, d2d 4be8fb23), each clean after a 30-minute watch; autodeploy deploys to the canary passed the 900 s watch twice (74a9e5b2b4c1, d213454eb673); no build-specific part"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the shim in devp30s cannot parse the two-column boot.pid, so autodeploy fails with 'boot.pid is not a pid' (fix 01402b785, TASK-1164). Done when: all six sandboxes run devp30t and one autodeploy deploy to the canary passes its watch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 image d2dbot:devp30t built from main with the devp30s d2d, shim holds the boot.pid fix
- [x] #2 followers sorc, necro, pal2, pal19 recreated one at a time, each clean after 30 minutes
- [x] #3 canary d2play-20261108 recreated, clean after 30 minutes
- [x] #4 Questy d2play-20261125q recreated last, clean after 30 minutes
- [x] #5 one autodeploy run deploys to the canary and passes its 15-minute watch
<!-- AC:END -->
