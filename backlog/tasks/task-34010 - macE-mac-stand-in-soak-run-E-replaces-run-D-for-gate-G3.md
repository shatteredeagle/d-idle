---
id: TASK-34010
title: "macE: mac stand-in soak run-E replaces run-D for gate G3"
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T18:15:00Z'
updated_date: '2026-12-10T18:15:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-16
dependencies: []
priority: medium
ordinal: 4934010
branch: "agent/macE"
card: "macE"
owns:
  - "tools/macsoak-gate-evidence.sh"
  - "docs/probes/macsoak-run-E-note-2026-12-10.md"
exclusive: []
contracts: []
result: "obsolete: run E died under set -u (TASK-44302) and was replaced by runs F and G; G3 was judged and waived in docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md (GATE G3: WAIVED), tools/macsoak-gate-evidence_test.sh ok 2026-12-20."
verified: offline
evidence: "docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md; docs/probes/mac-soak-runF-abort-2026-12-10.md; docs/probes/mac-soak-runG-2026-12-10.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Run-E started on the M4 with the bound bundle and the current macsoak.sh
- [x] #2 Evidence script fetches and judges run-E in place of run-D; command documented
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). obsolete: run E died under set -u (TASK-44302) and was replaced by runs F and G; G3 was judged and waived in docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md (GATE G3: WAIVED), tools/macsoak-gate-evidence_test.sh ok 2026-12-20.
