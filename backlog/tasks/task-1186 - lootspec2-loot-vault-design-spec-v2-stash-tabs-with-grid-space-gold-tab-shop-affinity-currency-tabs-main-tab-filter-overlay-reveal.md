---
id: TASK-1186
title: >-
  lootspec2: loot/vault design spec v2 (stash tabs with grid space, gold tab
  shop, affinity, currency tabs, main-tab filter, overlay reveal)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T01:39:00Z'
updated_date: '2026-11-29T01:57:00Z'
labels:
  - docs
  - research
milestone: m-5
dependencies: []
priority: high
ordinal: 563000
card: "lootspec2"
lane: next
ship: on
evidence: "docs only: docs/design/vault-tabs-2026-11-28.md exists and the v1 spec carries the v2 status banner; contracts and backlog checks pass"
owns:
  - "docs/design/loot-vault-player-agency-2026-11-28.md"
  - "docs/design/vault-tabs-2026-11-28.md"
exclusive: []
contracts: []
result: "Docs only, nothing built, not verified live (no game ran). Spec v2 written: docs/design/vault-tabs-2026-11-28.md (tab model, schema, placement chain, shelf migration, shop and price placeholders, twin safety, main-tab filter, reveal overlay, cube inputs, UI, pacing, synthetic verification, 19 cards, META tag text); v1 page revised with a change map and per-section v2 notes. Ten open questions with defaults in section 17. Nothing build-specific. Checks: leakcheck 0 hits, contracts ok, backlog check 0 findings."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M Consumer: the cards of section 14 of docs/design/vault-tabs-2026-11-28.md (tabstore first).

User asked for spec v2 (Fable) after the vault restructure direction of 2026-11-28 20:30 EST: PoE-style stash tabs replace the item-count vault. Docs only. Done when both docs are committed and the checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/design/vault-tabs-2026-11-28.md covers the tab model, schema, migration, placement and overflow chain, capacity and gold price curve, twin safety, filter, reveal overlay, UI cube inputs, dashboard UI, pacing, verification, cards, risks, with V/S/U tags
- [x] #2 docs/design/loot-vault-player-agency-2026-11-28.md is revised to v2 and marks what is superseded
- [x] #3 META provenance tag text proposed for docs/process/test-heroes.md (not edited here)
- [x] #4 open questions for the user listed with recommended defaults
<!-- AC:END -->
