---
id: TASK-29310
title: "g3prep: gate G3 evidence script for the two bound 0.1.6 macOS soaks"
status: Done
assignee:
  - pro-runner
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
branch: "agent/g3prep"
card: "g3prep"
owns:
  - "tools/macsoak-gate-evidence.sh"
  - "tools/macsoak-gate-evidence_test.sh"
exclusive: []
contracts: []
result: "offline-verified: tools/macsoak-gate-evidence_test.sh ok 2026-12-20; the script produced the body of docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md (header: Body from tools/macsoak-gate-evidence.sh)."
verified: offline
evidence: "tools/macsoak-gate-evidence_test.sh ok; docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Script prints verdicts, binding check and a GATE G3 line that is MET only for a parked-clean C and a full 8 h D without a hard tripwire
- [x] #2 Self-test with synthetic folders passes; in-progress samples give PARTIAL
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: tools/macsoak-gate-evidence_test.sh ok 2026-12-20; the script produced the body of docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md (header: Body from tools/macsoak-gate-evidence.sh).
