---
id: TASK-9850
title: 'macprune: disk guard and run prune for the Mac lab'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-07T18:40:00Z'
updated_date: '2026-12-07T18:40:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: high
ordinal: 985000
card: "macprune"
no_milestone: "ops hardening"
branch: agent/macprune
lane: next
verified: U
owns:
  - "tools/labmac.sh"
  - "tools/labmac_test.sh"
  - "tools/mac/capacity-mac.sh"
  - "tools/mac/capacity-mac-test.sh"
  - "docs/process/mac-lab.md"
evidence: "tools/labmac_test.sh and tools/mac/capacity-mac-test.sh ok (offline, fake ssh/df)"
result: "capacity-mac.sh: NO under 15 GB free after a 6 h prune; labmac.sh prune, run/official pre-prune under 25 GB, fetch --prune; tests and doc paragraph. Offline only; not run live on the Macs."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the M4 ran out of disk (46 GB of finished run dirs) and five A/B jobs died. Done when: the capacity check refuses under 15 GB free, prune exists and never touches running jobs, run prunes first, fetch can prune.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 capacity-mac.sh refuses under 15 GB free after trying the prune
- [x] #2 labmac.sh prune --host --hours skips running jobs and young dirs
- [x] #3 run/official pre-prune under 25 GB; fetch --prune
- [x] #4 offline tests and doc paragraph
<!-- AC:END -->
