---
id: TASK-74967
title: 'srp1a: P1a determinism kill test, 5 parallel processes, two levels'
status: Done
assignee:
  - live-agent
created_date: '2026-12-17T17:17:00Z'
updated_date: '2026-12-17T17:43:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: high
ordinal: 68971000
card: "srp1a"
no_milestone: "owner order 2026-12-17 scenario runner"
branch: agent/srp1a
lane: now
verified: "offline"
controls: "negative control, two other seeds gave different streams (see doc)"
owns:
  - "docs/probes/sr-p1a-kill-test-2026-12-17.md"
exclusive: []
contracts: []
result: "GO for P1b at the world tier: 5 same-seed processes, 1000 ticks, four level changes, byte-identical hash streams on upstream d4533c915 (4 rounds) and fork line e882f88bd; different seeds differ. Not verified live (no game). Session tier, frame clock and long runs not covered. | Closed Done offline 2026-12-20 (bclean-verify8): lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live"
evidence: "tests/game/test_sr_p1a_probe.cpp in scratch clone, run5.sh via tools/agentrun.sh d2-srp1a; digests in docs/probes/sr-p1a-kill-test-2026-12-17.md | closing basis: lab/fork/seed record: output is the named probe doc, fork commit or registered seed list; nothing to verify live; tests/commits as listed above, not re-run in the cleanup"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
P1a of the scenario runner plan; scratch clone only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc records commands, build time, the 5 hash digests and the verdict GO or NO-GO for P1b
<!-- AC:END -->
