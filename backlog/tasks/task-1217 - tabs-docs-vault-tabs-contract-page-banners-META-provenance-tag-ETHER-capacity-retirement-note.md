---
id: TASK-1217
title: >-
  tabs-docs: vault tabs contract page, banners, META provenance tag, ETHER
  capacity retirement note
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T06:52:00Z'
updated_date: '2026-11-29T08:39:00Z'
labels:
  - docs
  - chore
milestone: m-5
dependencies:
  - TASK-1212
priority: medium
parent_task_id: TASK-1333
ordinal: 572000
card: "tabs-docs"
branch: agent/tabsdocs
lane: next
ship: on
evidence: python3 -I tools/contracts/check.py clean on the new page
owns:
  - "docs/contracts/vault-tabs.md"
  - "docs/vault.md"
  - "docs/ether.md"
  - "docs/design/loot-vault-2026-11-16.md"
  - "docs/process/test-heroes.md"
exclusive: []
contracts:
  - "vault-tabs"
result: "Contract page vault-tabs, banners on vault.md, the 2026-11-16 design and ether.md (capacity retirement note), META tag M1-M4 in test-heroes.md. Docs only; nothing built or run."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/contracts/vault-tabs.md written and contracts check clean
- [x] #2 banners on docs/vault.md, the 2026-11-16 design and docs/ether.md
- [x] #3 META tag M1-M4 applied to docs/process/test-heroes.md
<!-- AC:END -->
