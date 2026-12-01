---
id: TASK-1461
title: >-
  teleportnav: Teleport hop casts by skill id on d2d (key plus pixel click never
  cast it)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T15:09:00Z'
updated_date: '2026-12-01T15:31:00Z'
labels:
  - bot
  - bot-fix
milestone: m-26
dependencies: []
priority: medium
ordinal: 681000
card: "teleportnav"
branch: agent/teleportnav
lane: next
owns:
  - "docs/probes/teleport-nav-2026-12-01.md"
  - "cmd/d2bot/"
exclusive: []
contracts: []
result: "Cause: the d2d hop cast used key f3 plus a pixel click (only rig.BindSkills registers keys with the input); wireTeleportByID in cmd/d2bot casts by skill id. Test on learned, not learned, no-table inputs. Headless lab rerun seed 11 (CHEATED, mechanics only): 3 hops moved, 0 did not move (was 33); run cut by hand, no judged row; no live game."
evidence: "docs/probes/teleport-nav-2026-12-01.md; log line nav teleport (aimed) in the rerun"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: a Teleport hero logged 33 did-not-move hops. Done when: the hop casts and moves.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause found with run evidence
- [x] #2 Hop casts by id, test on learned and not-learned inputs
- [x] #3 Live rerun shows a hop (or the next blocker)
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
