---
id: TASK-16600
title: 'soakmac1208: 8 hour soak of the didle 0.1.5 darwin-arm64 bundle on the M4'
status: To Do
assignee:
  - live-agent
created_date: '2026-12-08T05:20:00Z'
updated_date: '2026-12-08T05:20:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 737000
card: "soakmac1208"
no_milestone: "release gate: 8 hour soak per OS"
branch: agent/soakmac1208
lane: next
verified: U
partial: true
partial_reason: "soak runs until 08:15 EST; verdict added after it ends"
owns:
  - "docs/process/soak-mac-2026-12-08.md"
evidence: "started 2026-12-08 00:14 EST on the M4, macsoak.sh, folder ~/macsoak-0.1.5-20261208-0014; first sample shows running, game ok"
result: "Soak started, not finished. Read the verdict in docs/process/soak-mac-2026-12-08.md after 08:15 EST."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the release gate wants an 8 hour soak per OS (no crash, no stall, bounded memory, no death spiral). Done when: the M4 soak finished, samples.log was read against the pass criteria in the plan doc and the verdict is added to it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Soak ran 8 h on the M4 against the signed bundle and the samples were read
- [ ] #2 Verdict (pass or fail per criterion) written in docs/process/soak-mac-2026-12-08.md
<!-- AC:END -->

remaining: Soak ran 8 h on the M4 against the signed bundle and the samples were read; Verdict (pass or fail per criterion) written in docs/process/soak-mac-2026-12-08.md. (To Do 2026-12-17 by tools/backlog/reap_stale.py: partially merged, no unmerged branch commit for 9 days (limit 3), not in the merge queue; set In Progress when work restarts.)
