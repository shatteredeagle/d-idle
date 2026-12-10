---
id: TASK-23001
title: 'd2dbin: one lab binary pointer (d2d.current + d2dbin.sh)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T19:41:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 18210000
card: "d2dbin"
no_milestone: "tooling audit, user rule 2026-12-08"
branch: agent/d2dbin
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/lib/d2dbin.sh"
  - "tools/lib/d2dbin-test.sh"
  - "tools/smoke-worker.sh"
  - "tools/sweeps/nightly.sh"
exclusive: []
contracts: []
result: "tools/lib/d2dbin.sh (D2D_LAB_BIN, else ~/d2d-lab/fork/bin/d2d.current, else ERROR naming the file) with offline test tools/lib/d2dbin-test.sh (PASS); smoke-worker.sh and sweeps/nightly.sh converted; d2d.current created pointing at d2d.rebase-20261130-d7e6d776-linuxbuild (behaviour unchanged). Audit and 5-step switch: ops repo docs/audits/lab-binary-pins-2026-12-08.md, runbook section 7. Not verified live (no game); mercrun.sh and others left, listed in the audit."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/lib/d2dbin.sh prints the lab binary (D2D_LAB_BIN, else d2d.current, else ERROR)
- [x] #2 live scripts converted; switch = repoint one symlink (ops runbook section 7)
<!-- AC:END -->
