---
id: TASK-1243
title: >-
  upstreamindex: maintainer index of fidelity PRs and fork-only features, with
  draft PRs
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T15:28:00Z'
updated_date: '2026-11-29T15:47:00Z'
labels:
  - docs
  - upstream-pr
milestone: m-8
dependencies: []
priority: medium
ordinal: 587000
card: "upstreamindex"
lane: next
ship: on
evidence: docs/upstream/MAINTAINER-INDEX.md exists with Part 1 (fidelity) and Part 2 (beyond-game features) tables; tools/ci/check.sh green
owns:
  - "docs/upstream/"
exclusive:
  - "upstream-pr:index"
contracts: []
result: "docs/upstream/MAINTAINER-INDEX.md: summary table, Part 1 = itemgen I1..I6 (after side equal V, before-counts and verifier owed) plus W1 warp click whole pixels (fork 6e1556ee2, no differential yet); Part 2 = 15 fork-only features F1..F15 with a draft each (docs/upstream/drafts/fork-*.md), pushed commits by hash, completeness; --ladder-runewords built fork side (runewords only, cube ladder rows still refused) and bot side (knob items.ladderRunewords), enabled nowhere today; fork defect found: 554cff0ee renamed the Town strings in load.cpp and skillpad portal_name. Docs only, read-only on the fork, nothing posted; not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Index the user can present to the d2d maintainer. Read-only on the fork; nothing posted or pushed upstream. Done when the index and drafts are committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 MAINTAINER-INDEX.md: summary table, Part 1 fidelity PR candidates with status, size, risk, order
- [x] #2 Part 2: one pitch per fork-only feature with pushed commit hashes and an honest completeness line
- [x] #3 a draft PR file under docs/upstream/drafts/ for each fork-only feature that lacked one
- [x] #4 ladder-runewords answered: built fork side and bot side, enabled anywhere today
- [x] #5 contracts, backlog, leakcheck, ownscheck checks pass
<!-- AC:END -->
