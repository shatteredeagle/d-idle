---
id: TASK-29320
title: >-
  g2prep: gate G2 evidence script for the bound 0.1.6 Linux stand-in soak
status: Verify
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
result: "tools/linuxsoak-gate-evidence.sh RUN_DIR prints the draft docs/probes/linux-soak-0.1.6-standin-DATE.md body: macsoak --verdict-only (TRIP_SHIPPED=0), binding check (bundle sha, bot commit, cfg hash), 48 samples, no hard tripwire, final clvl >= 14; GATE G2: MET only if all hold, else PARTIAL with the reason. Self-test with synthetic dirs and old run-D (PARTIAL) passes. Not run on finished run E yet."
verified: U
evidence: "merged on origin/main, commit 7f1694046 (Merge agent/g2prep: Merge branch 'main' into g2prep); closed by the stale-claim sweep, nothing re-run"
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
