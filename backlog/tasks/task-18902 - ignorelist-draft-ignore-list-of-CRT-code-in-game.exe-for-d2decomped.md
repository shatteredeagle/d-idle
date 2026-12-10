---
id: TASK-18902
title: 'ignorelist: draft ignore list of CRT code in game.exe for d2decomped'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T13:08:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - docs
  - research
milestone: m-18
dependencies: []
priority: medium
ordinal: 15004100
card: "ignorelist"
branch: agent/ignorelist
lane: next
verified: U
result: "Local draft only, nothing posted. d2decomped ignores code three ways in tools/gaps.py (Ghidra-named library, stubs.md Address cells, win32.tsv). Draft library.tsv of 206 unnamed CRT functions (39,638 bytes, all rows of crt.md) plus a three-line gaps.py change; run on a scratch copy of upstream main: library 748 to 954, cited 4153 to 3948, ported/verified/oracle unchanged. 7 CRT-span functions held back, 5 math entries flagged. Not V read in a disassembly (derived from upstream TSVs and crt.md). Not verified live."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/ignore-list-draft-2026-12-08.md"
  - "docs/research/ignore-list-draft-2026-12-08.library.tsv"
  - "tools/emu/ign_build.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc: how d2decomped ignores code, the 206-function CRT list, held-back entries and risks
- [x] #2 Draft library.tsv and gaps.py change run before/after on a scratch copy
<!-- AC:END -->
