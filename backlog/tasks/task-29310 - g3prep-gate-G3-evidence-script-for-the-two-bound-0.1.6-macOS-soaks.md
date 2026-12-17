---
id: TASK-29310
title: >-
  g3prep: gate G3 evidence script for the two bound 0.1.6 macOS soaks
status: Verify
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
result: "tools/macsoak-gate-evidence.sh (--fetch pulls the two out/ folders from the M4 read-only; then RUN_C_OUT RUN_D_OUT prints the draft docs/probes/mac-soak-0.1.6-rc-bound-DATE.md body: macsoak --verdict-only per run, binding check (bundle sha, bot commit, cfg hash), GATE G3: MET only when C parked cleanly and D is a full 8 h run without a hard tripwire, else PARTIAL with the reason). Self-test with synthetic folders passes; the in-progress samples print PARTIAL (run not finished). Not run on a finished soak yet."
verified: U
evidence: "merged on origin/main, commit 7657764b5 (Merge agent/g3prep: Merge branch 'main' into g3prep); closed by the stale-claim sweep, nothing re-run"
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
