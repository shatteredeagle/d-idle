---
id: TASK-75027
title: 'projreviewfable: whole-project review of evidence, rules and gate trust'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T05:43:00Z'
updated_date: '2026-12-18T06:21:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-24
dependencies: []
priority: medium
ordinal: 69001000
card: "projreviewfable"
branch: agent/projreview
lane: next
verified: "offline"
owns:
  - "docs/probes/project-review-2026-12-18.md"
exclusive: []
contracts: []
result: "Review written (docs/probes/project-review-2026-12-18.md): go-race failures of 2026-12-18 are the one-job gate host refusing the parallel race job (exit 7), not tests; failed attempts keep output only when a FAIL line matched; 9 of 19 bulk-stamped verified-live evidence lines contradict their result; measured runs (D2BOT_RUN) play other paths than the packaged app; hygiene fails by date on 2026-12-24. 12 proposed cards as text. Read-only, not verified live (docs only), no fix tried. | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "queue records and worker log of #3652 to #3654 read; ops merge.sh, labrun, mergeq.py, auto_done.py read; python3 -I tools/darklaunch/check.py --today 2026-12-24 (2 FAIL); env -u D2BOT_RUN go run ./cmd/effcfg --app (hash 97739ada4ec3 vs pin 7b7012c6c52b); run dir of F Paladin 6140 and ledgers of 6120, 6141, 6142; card scripts over backlog/tasks; go run ./cmd/leakcheck -mode fail 0 hits | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner go 2026-12-18 (Fable review, read-only). Questions: (1) do result/evidence lines of Done and Verify cards match code, journals and gate docs; (2) breaches of the crutch rule, build-flexibility rules, dark-launch rule, wall-clock timing in default tests; (3) can the merge gates pass or fail for reasons unrelated to the change (go-race failures of 2026-12-18 with no saved output). Report with file:line findings; proposed cards as text, filed by nobody.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report with findings per question and file:line references
- [x] #2 proposed cards listed as text
<!-- AC:END -->
