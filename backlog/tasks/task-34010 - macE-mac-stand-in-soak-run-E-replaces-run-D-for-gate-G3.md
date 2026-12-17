---
id: TASK-34010
title: >-
  macE: mac stand-in soak run-E replaces run-D for gate G3
status: Verify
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
result: "Run-E (Macsoake, current macsoak.sh with h4 record-only, 8 h, started 13:10 EST, planned end 21:10 EST) runs on the M4 as the G3 stand-in after run-D was aborted by the old h4 floor. tools/macsoak-gate-evidence.sh --fetch takes STANDIN_RUN=E; the judge already takes any two dirs; command documented in docs/probes/macsoak-run-E-note-2026-12-10.md. Self-test passes; the soak itself is not finished (not verified live to the end)."
verified: U
evidence: "merged on origin/main, commit 5478030b4 (Merge agent/macE: Merge branch 'main' into macE); closed by the stale-claim sweep, nothing re-run"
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
