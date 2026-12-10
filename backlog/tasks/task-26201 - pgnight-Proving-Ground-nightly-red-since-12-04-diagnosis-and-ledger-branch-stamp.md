---
id: TASK-26201
title: >-
  pgnight: Proving Ground nightly red since 12-04, diagnosis and ledger branch
  stamp
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T13:02:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - ops
  - bug
milestone: m-14
dependencies: []
priority: medium
ordinal: 25640000
card: "pgnight"
branch: agent/pgnight
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "tools/provingground/nightly.sh"
  - "internal/scenario/pgpage.go"
  - "docs/process/proving-ground-status.md"
  - "docs/probes/pg-nightly-red-2026-12-10.md"
exclusive: []
contracts: []
result: "Nightly red = 47 real scenario reds (board, act2 drills, combat) plus one VOID e2e, not one replay row (docs/probes/pg-nightly-red-2026-12-10.md); status doc was empty because nightly ledger lines had no branch: nightly.sh now exports PG_BRANCH=main, doc regenerated from 894 spooled lines; /pg banner claim removed. Not verified live (log and ledger analysis only). Ledger pull and /pg route are ops-repo work."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause of the red nightly found from the nightly logs
- [x] #2 Ledger lines carry the branch so the status doc is no longer empty
- [x] #3 Dead /pg claim removed from the generated banner
<!-- AC:END -->
