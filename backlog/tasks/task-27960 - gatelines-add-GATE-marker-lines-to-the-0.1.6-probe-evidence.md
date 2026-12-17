---
id: TASK-27960
title: >-
  gatelines: add GATE marker lines to the 0.1.6 probe evidence
status: Done
assignee:
  - pro-runner
created_date: '2026-12-10T15:00:00Z'
updated_date: '2026-12-10T15:00:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-16
dependencies: []
priority: medium
ordinal: 4796000
branch: "agent/gatelines"
card: "gatelines"
owns:
  - "docs/probes/linux-soak-0.1.6-2026-12-09.md"
  - "docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md"
  - "docs/probes/update-drill-0.1.5-to-0.1.6-2026-12-10.md"
  - "docs/probes/update-drill-standin-2026-12-10.md"
exclusive: []
contracts: []
result: "Docs only. GATE G2 PARTIAL and GATE G5 PARTIAL lines (with what is missing) added to four probe docs; no gate marked MET because none is fully evidenced. G1, G3, G4, G7 stay MISSING (no evidence files; Windows smoke was not run, Mac 0.1.6 soaks have no verdict). Table for didle-v0.1.6 unchanged: G6 and G8 MET, G2 and G5 PARTIAL. Not verified live."
verified: offline
evidence: "merged on origin/main, commit 1df292798 (Merge agent/gatelines: Merge branch 'main' into gatelines); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: XS

Add `GATE Gn:` lines to existing evidence only where it supports them; strict PARTIAL otherwise.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Marker lines added only where evidence supports them, PARTIAL with the missing part elsewhere
<!-- AC:END -->
