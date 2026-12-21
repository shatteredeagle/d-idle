---
id: TASK-74892
title: >-
  decompstanding: decomp lane standing mode, pulls d2d work and keeps up to 3
  upstream PRs open
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:01:00Z'
updated_date: '2026-12-17T16:59:00Z'
labels:
  - docs
  - chore
  - lane-decomp
dependencies: []
priority: high
ordinal: 68967000
card: "decompstanding"
no_milestone: "owner decision 2026-12-17"
branch: agent/decompstanding
lane: now
verified: "offline"
result: "contract requirement rewritten into the standing go with cap 3 and scenarios; lanes/decomp/CLAUDE.md has the standing loop; docs only, not verified live | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "docs/decisions.md line 2026-12-17 standing go; tools/preflight-local.sh | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/contracts/upstream-pr.md"
  - "lanes/decomp/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decided 2026-12-17: the decomp lane keeps up to 3 upstream PRs open under the owner's account with a standing go for contract-passing packs; when 3 are open it verifies and extends the pack backlog. The Source: user-decision lines of the contract change only in this card (brief names the approval). Keep: one claim per PR, GPL, no test cheats in a PR, fork push same day to the private remote.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/contracts/upstream-pr.md: the no-posting-without-go line becomes a standing go for packs that pass the contract (proof complete, pr_guard clean, one claim per PR, no cheats), cap 3 open PRs counted with gh pr list --repo psi29a/d2decomped --author @me --state open, stop at 3, resume on merge/close/reply
- [x] #2 lanes/decomp/CLAUDE.md: standing loop (check open count, pull the next pack, else verify/extend packs and answer review comments, lab differentials as cards to lane-lab), report each opened PR to the coordinator in one line
<!-- AC:END -->
