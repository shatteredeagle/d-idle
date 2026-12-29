---
id: TASK-76124
title: 'armsdbfollow: armsdb spike follow-ups: coverage, still-gaining view, rebuild hook'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:38:00Z'
labels:
  - ops
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69503000
card: "armsdbfollow"
serves: "evidence"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/armsdbfollow
lane: later
verified: U
owns:
  - "tools/provingground/armsdb.py"
  - "tools/provingground/armsdb_test.py"
  - "tools/provingground/armsdb_refresh.sh"
  - "docs/probes/armsdb-spike-2026-12-28.md"
exclusive: []
contracts: []
result: "armsdb.py: default corpus is every experiment dir (34 dirs, 147 arms, 13 skipped-arm warnings, 209 s, 98 MB); v_green_lever (definition flagged pending owner confirmation) and v_arm_summary; build --since incremental; armsdb_refresh.sh; both definition findings in the spike doc. AC #2 left open (view documented, definition still pending owner confirmation); AC #3 partial: the script exists but nothing calls it when arms finish yet. Not verified live (offline tool, corpus only read)."
evidence: "python3 -I tools/provingground/armsdb_test.py (10 tests ok); full build of ~/.cache/andyrecert to a scratch file; tools/preflight-local.sh"
partial: true
partial_reason: "AC #2 waits for the owner to confirm the definition; AC #3 (hook runs when arms finish): armsdb_refresh.sh is delivered, wiring it into the arm launcher or Orrery is another lane's card"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-ups of the armsdb spike (docs/probes/armsdb-spike-2026-12-28.md on origin/main once merged; else tools/provingground/armsdb.py). Work: extend corpus coverage beyond the 5 spike experiments; add the 'still gaining at 1000' definition as a documented view after the owner or lab confirms the definition; rebuild hook when arms finish; record two known definition findings (necro doc median 1955 vs 2082.4, and the 'no bound attack skill' lower-bound count). Done proves: the db covers all current experiments and rebuilds itself when arms finish.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Corpus covers more than the 5 spike experiments
- [ ] #2 Still-gaining-at-1000 view documented after the definition is confirmed
- [ ] #3 Rebuild hook runs when arms finish
- [x] #4 Known definition findings recorded in the doc
<!-- AC:END -->
