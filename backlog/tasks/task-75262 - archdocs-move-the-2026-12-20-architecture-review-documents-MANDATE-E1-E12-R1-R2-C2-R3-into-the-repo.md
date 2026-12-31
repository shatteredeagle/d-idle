---
id: TASK-75262
title: >-
  archdocs: move the 2026-12-20 architecture review documents (MANDATE, E1-E12,
  R1, R2, C2, R3) into the repo
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T05:07:00Z'
updated_date: '2026-12-21T05:32:00Z'
labels:
  - docs
  - research
  - lane-ops
dependencies: []
priority: medium
ordinal: 69148000
card: "archdocs"
no_milestone: "architecture review 2026-12-20 (owner order: move the documents)"
branch: agent/archdocs
lane: now
verified: offline
result: "17 review documents plus INDEX.md moved into docs/research/architecture-review-2026-12-20/; 11 leakcheck hits generalised (worker host, scratch path, Forgotten Tower knob wording). Docs only, not verified live."
evidence: "go run ./cmd/leakcheck -staged -list: 0 hits; tools/preflight-local.sh via agentrun; verified offline 2026-12-25 (verifysprint): files present under docs/research/architecture-review-2026-12-20/ (18 entries), merge d74a84e382 on origin/main"
owns:
  - "docs/research/architecture-review-2026-12-20/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: docs/research/ readers, the lane leads and the next architecture round. Owner order 2026-12-21 'Move the documents'. Source ~/.cache/tick/archreview/*.md (copy, do not edit the originals). Done when: the branch merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 all 17 documents under docs/research/architecture-review-2026-12-20/ with an INDEX.md (reading order R3 first, status banner: R3 is final, R2 partly withdrawn, C2 challenge, evidence E1-E12 and which claims are V/S/U)
- [x] #2 leakcheck clean: hostnames, home paths and people names removed or generalised without changing numbers; tools/preflight-local.sh clean
<!-- AC:END -->
