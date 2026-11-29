---
id: TASK-370
title: 'mine1: mine awesome-diablo for names, packets and item validation'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-12T16:52:00Z'
updated_date: '2026-11-12T17:14:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 238000
card: "mine1"
owns:
  - "docs/research/awesome-diablo-mining-1-2026-11-12.md"
  - "docs/research/d2-name-map-2026-11-12.md"
  - "docs/research/item-packets-2026-11-12.md"
exclusive: []
contracts: []
result: "Three research docs: ranked mining table (13 repos with licence), name map of 1,142 of our FUN_ addresses (33 V against our own oracle-backed findings, 12 flagged), item packet and validation reference (all item packets with ids, layouts, handler addresses, gates). Offline docs only, nothing verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Docs-only research for the decomp/oracle work and the item-verbs design. Consumer: TASK-367 (item verbs design) and the decomp/oracle cards. Done when the three files are committed and checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Mining table with licence, activity and use per repo
- [x] #2 Name map of our FUN_ addresses with tags (at least 10 V)
- [x] #3 Item packet and validation reference
<!-- AC:END -->
