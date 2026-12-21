---
id: TASK-26531
title: 'updrun: real 0.1.5 to 0.1.6 update drill record, drill script fixes'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T14:00:00Z'
labels:
  - ops
  - drill
  - lane-ops
dependencies: []
priority: medium
ordinal: 26101100
card: "updrun"
no_milestone: "follow-up of drills card"
branch: agent/updrun
lane: next
verified: live
result: "verified live by the later real drill: the real 0.1.5 client updated to 0.1.6, data rule holds, rollback ok, GATE G5 MET (docs/probes/update-drill-real-2026-12-11-macos.md); this card's offline record (0.1.5 predates DIDLE_UPDATE_BASE) stands in docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md."
controls: 'free: offline, no game, nothing published'
evidence: "docs/probes/update-drill-real-2026-12-11-macos.md (GATE G5: MET)"
owns:
  - "docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md"
  - "tools/updatedrill.sh"
  - "docs/bundle-drills.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Run the new update drill against the real 0.1.5 and 0.1.6 draft assets on Linux and record it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 drill run against the real 0.1.5 bundle and 0.1.6 signed assets, outcome per assertion recorded
- [x] #2 script bugs found are fixed (rc channel, old bundle without the override)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (live). verified live by the later real drill: the real 0.1.5 client updated to 0.1.6, data rule holds, rollback ok, GATE G5 MET (docs/probes/update-drill-real-2026-12-11-macos.md); this card's offline record (0.1.5 predates DIDLE_UPDATE_BASE) stands in docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md.
