---
id: TASK-74988
title: 'detdcprep: r3 binary for the death-corpse hash check'
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T21:23:00Z'
updated_date: '2026-12-17T22:00:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 68983000
card: "detdcprep"
no_milestone: "owner order 2026-12-17"
branch: agent/detdc-prep
lane: now
verified: "offline"
result: "r3 binary built (rc 0, 509 s) from detmb-base plus only the 2 r3 claim commits; branch detdc-r3 on the private remote at 419de750a; not run, not verified live | Closed Done offline 2026-12-20 (bclean-verify8): lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live"
evidence: "git diff detmb-base detdc-r3 --stat (4 claim files); git ls-remote of detdc-r3 on the private remote; ninja rc=0; docs/probes/detdc-prep.md | closing basis: lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live; tests/commits as listed above, not re-run in the cleanup"
controls: "free: build-prep card, nothing is measured; seeds, hero, judge and decision rule belong to TASK-74986"
owns:
  - "docs/probes/detdc-prep.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Prep for TASK-74986.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the binary is built from detmb-base plus only the r3 claim commits
<!-- AC:END -->
