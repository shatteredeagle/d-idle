---
id: TASK-76284
title: 'pgstatusfresh: Proving Ground status page regenerated and committed on a schedule, CHEATED-only rows flagged'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T17:28:00Z'
labels:
  - ops
  - chore
  - lane-lab
serves: "evidence"
dependencies: []
priority: high
ordinal: 69410000
card: "pgstatusfresh"
no_milestone: "follow-up of the Proving Ground ledger wave (pgledger, pgnightly)"
branch: agent/pgstatusfresh
lane: next
verify: live
verified: U
result: "merged, not verified live. Cause: the ledger pull regenerates the page only in a disposable checkout, nothing ever committed it after 2026-12-10. Added status_commit.sh (regenerate+commit on change), cheated-only flag column, newest-run date; page regenerated from the live ledger (461 rows, 392 cheated-only). Ops-repo wiring prepared as text in docs/process/pg-ledger-ops.md, not applied. No streak column added (stability and runs suffice)."
evidence: "bash tools/provingground/status_doc_test.sh; go test -p 1 ./internal/scenario ./cmd/d2scenario"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "regenerated page on main shows a date after 2027-01-01 and a CHEATED-only flag column"
started: 2027-01-01
owns:
  - "tools/provingground/status_doc.sh"
  - "tools/provingground/status_doc_test.sh"
  - "docs/process/proving-ground-status.md"
  - "docs/process/pg-ledger-ops.md"
  - "internal/scenario/ledger.go"
  - "internal/scenario/ledger_test.go"
  - "cmd/d2scenario/ledger.go"
  - "internal/scenario/pgpage.go"
  - "internal/scenario/pgpage_test.go"
  - "tools/provingground/status_commit.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator ask 2027-01-01 (owner go): the page holds 375 rows but was last generated 2026-12-10, every row is candidate, none stable. Investigate why it stopped, fix, and make CHEATED-only rows visible. Owns widening into internal/scenario and cmd/d2scenario ledger code is blanket-allowed. Drills (barbdualdrill, mercdowndrill) and class-A runs stay with lab.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause found and written on the card: why docs/process/proving-ground-status.md was not regenerated and committed after 2026-12-10 (nightly job, board host ledger, status_doc.sh commit step)
- [x] #2 The page is regenerated and committed on a schedule (or by the nightly after each batch), with a test; owner-applied steps (timer, workflow, private ops repo) prepared as exact text, not applied
- [x] #3 The page marks every scenario/class row whose runs are all CHEATED or IMPOSSIBLE as 'cheated-only: cannot count toward stable'; a per-scenario streak/run count column is added only if the existing stability column is not enough (say which on the card)
- [x] #4 Regenerated page committed from the current ledger if reachable, else procedure documented
- [ ] #5 Live check: regenerated page on main shows a date after 2027-01-01 and a CHEATED-only flag column (live check)
<!-- AC:END -->
