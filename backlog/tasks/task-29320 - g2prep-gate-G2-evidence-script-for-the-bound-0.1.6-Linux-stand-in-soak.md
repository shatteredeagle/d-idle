---
id: TASK-29320
title: "g2prep: gate G2 evidence script for the bound 0.1.6 Linux stand-in soak"
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T15:40:00Z'
updated_date: '2026-12-10T15:40:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-16
dependencies: []
priority: medium
ordinal: 4931000
branch: "agent/g2prep"
card: "g2prep"
owns:
  - "tools/linuxsoak-gate-evidence.sh"
  - "tools/linuxsoak-gate-evidence_test.sh"
exclusive: []
contracts: []
result: "offline-verified: tools/linuxsoak-gate-evidence_test.sh ok 2026-12-20; G2 judged in docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md (GATE G2: MET)."
verified: offline
evidence: "tools/linuxsoak-gate-evidence_test.sh ok; docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Script prints verdicts, binding check and a GATE G2 line that is MET only for a full 8 h run without a hard tripwire and final clvl 14
- [x] #2 Self-test with synthetic folders passes; in-progress and 4 h samples give PARTIAL
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/linuxsoak-gate-evidence_test.sh ok 2026-12-20; G2 judged in docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md (GATE G2: MET).
