---
id: TASK-75895
title: >-
  labscope: gate scope rule so lab-data-only branches skip the whole-repo Go
  gates (ops repo)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T14:52:00Z'
updated_date: '2026-12-26T16:22:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69407000
card: "labscope"
no_milestone: "ops hygiene"
branch: agent/labscope
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
live_check: "After the owner hand-merges agent/labscope-ops: a queue merge of a seed-only branch; the result JSON shows lab-data: go gates skipped and no go-whole run."
result: "ops repo agent/labscope-ops tip 66500c4ea: merge_classify answers lab-data (seed rows, arms files, scenario/campaign rows with no own-path Go reader), gate_scope prints lab-data, merge.sh skips the Go gates for it; data checks already run in hygiene. Verified offline by unit tests, not verified live."
evidence: "python3 -m unittest tools/tests/test_gate_scope_labdata.py tools/tests/test_merge_classify.py tools/test_mergespeed.py (ops repo): OK"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: 2026-12-26 a JSON seed branch (data/seeds/heldout.d/recipenight1.json) failed an unrelated whole-repo Go test and the queue was unusable for hours before the RN1 launch; gate_scope.py answers 'full' for such a file ('no Go package above it'). Done when: a diff confined to lab data paths (data/seeds/heldout.d/*, tools/provingground/arms.txt, scenario rows, backlog/, docs/) skips the whole-repo Go gates when no Go package reads the changed file by path (go_reads.py), and the data checks run instead. Source: docs/research/lab-redesign-2026-12-26.md A.6, C.5 item 2, D.2 (labscope). Ops repo branch agent/labscope-ops, owner hand merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ops repo branch agent/labscope-ops: tools/gate_scope.py (and merge.sh/mergeq.py if they need it) treat a diff confined to data/seeds/heldout.d/*, tools/provingground/arms.txt, scenario rows, backlog/ and docs/ as no-Go-gate when no Go package reads the file by path, and run the data checks (data/seeds/check.py, d2scenario smoke/validate, knobs3way.sh check) instead
- [x] #2 tests next to the scripts: a seed-only diff gives the lab-data answer, a mixed diff with a Go file does not, a file a Go test reads by path still scopes to its readers; documented in docs/merging.md and docs/process/merging-scoped-gates.md; ready for owner hand merge, tip in the result
- [ ] #3 live check: a real queue merge of a seed-only branch skips the Go gates (result JSON says lab-data)
<!-- AC:END -->
