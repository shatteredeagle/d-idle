---
id: TASK-74831
title: 'decomplane: add the decomp lane (manifest, lane label, lane file)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T14:31:00Z'
updated_date: '2026-12-17T15:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68955000
card: "decomplane"
no_milestone: "lane process card, owner decision 2026-12-17"
branch: agent/decomplane
lane: next
ship: on
evidence: "python3 -I tools/lanes/check.py; python3 -I tools/lanes/test_check.py; tools/preflight-local.sh | closing basis: offline class O; tests/commits as listed above, not re-run in the cleanup"
verified: "offline"
result: "Lane decomp added: 5 files, docs/upstream/ and 65 docs/research/decomp*.md moved to it in tools/lanes/lanes.tsv; both check.py files, backlog/config.yml and the Code lanes table know lane-decomp; lanes/decomp/CLAUDE.md written. Offline tooling, merged, not verified live. Not moved: tools/emu (lab), tools/research (ops). | Closed Done offline 2026-12-20 (bclean-verify8): offline class O (verify-matrix 2026-12-17): tooling/checker covered by the tests named in evidence"
owns:
  - "backlog/config.yml"
  - "tools/lanes/lanes.tsv"
  - "tools/lanes/check.py"
  - "tools/backlog/check.py"
  - "docs/backlog-howto.md"
  - "lanes/decomp/CLAUDE.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants a lane that only handles decomposition work (2026-12-17). Done when: lane decomp is in the manifest, the lane checks and the card label accept it, and lanes/decomp/CLAUDE.md exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 lanes.tsv: decomp paths moved to lane decomp (docs/decomp-queue.md, d2-1.14d-memory.md, d2-knowledge.md, upstreamsync.md, contracts/upstream-pr.md, docs/upstream/, the 65 docs/research/decomp*.md)
- [x] #2 tools/lanes/check.py and tools/backlog/check.py accept lane decomp and label lane-decomp; backlog-howto Code lanes table lists it
- [x] #3 lanes/decomp/CLAUDE.md exists (80 lines at most); no session is started
<!-- AC:END -->
