---
id: TASK-76400
title: 'd4packfix: timedstate D4 evidence pack edits from verifier round 2 plus r2 tests re-run (local only)'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-02T03:11:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69606000
card: "d4packfix"
serves: "upstream"
no_milestone: "upstream PRs, decomp lane"
branch: agent/d4packfix
lane: next
verified: U
result: "Pack edited per the round-2 verifier (r2 names, 8a owner wording, Limits, Reproduce, Agent line, C5/L7, callers incl. inactive.cpp end_states, gate-7 committer step for the owner). r2 tests re-run on tip and parent: 15+1 data-free and 5 game-data tests exit 0, differentials 0/0/0 after vs 16950/81379/18930 parent rule, M2/M5/M9 killed, sk_resist d2d identical; presubmit --quick 1 FAIL (ruff B007 in the harness) open. Gate-4 hashes not re-run on r2 (carried over, coordinator's call). Not verified live (offline, no game)."
evidence: "docs/upstream/timedstate-d4-r2-tests.md (commands, exit codes, counts)"
owns:
  - "docs/research/pr-timedstate-d4-evidence-pack.md"
  - "docs/upstream/timedstate-d4-r2-tests.md"
exclusive:
  - "fork-branch:fid/timedstate-d4-r2"
contracts: []
updated_date: '2027-01-02 09:07'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Verifier round 2 (2027-01-04, INCOMPLETE not refuted): blockers gate 7 (committer: owner step at post time, do not forge), pack wording, and the r2 test re-run. Consumer: docs/research/pr-timedstate-d4-evidence-pack.md. Local only; every post needs the owner's go; 6-PR cap.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Pack edited per section 8 of the round-2 verifier report (docs/upstream/verifier-timedstate-d4-round2.md): r2 names, 8a wording (owner 2027-01-04), Limits, Reproduce, Agent line, C5/L7 text, callers incl. inactive.cpp end_states, committer set by the owner at post time recorded
- [x] #2 Upstream tests and presubmit re-run on the r2 tip and its parent: results in docs/upstream/timedstate-d4-r2-tests.md (15 data-free related tests, 5 game-data tests, test_sk_resist d2d side, tools/presubmit.py --quick, mutants M2/M5/M9); gate-4 hashes on r2 or the carried-over note left to the coordinator
<!-- AC:END -->
