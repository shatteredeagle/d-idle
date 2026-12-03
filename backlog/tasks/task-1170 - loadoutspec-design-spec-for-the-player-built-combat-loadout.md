---
id: TASK-1170
title: 'loadoutspec: design spec for the player-built combat loadout'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:08:00Z'
updated_date: '2026-11-29T00:31:00Z'
labels:
  - docs
  - research
milestone: m-6
dependencies: []
priority: medium
ordinal: 556000
card: "loadoutspec"
lane: next
ship: on
evidence: "docs only: leakcheck and backlog check pass on the doc; no behaviour change"
owns:
  - "docs/design/combat-loadout-2026-11-28.md"
exclusive: []
contracts: []
result: "Design spec written (docs only, nothing built, nothing run against a game): docs/design/combat-loadout-2026-11-28.md. Loadout = a second writer of delivery.Rotation; v1 slice is four cards for Sorceress, Paladin, Barbarian, Amazon; 11 open questions for the user with defaults (section 12); not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: L

A design spec (docs only) for the player-built combat loadout the user asked for on 2026-11-28. Done when: the spec is committed and its open questions are listed for the coordinator. Consumer: the cards of its section 9 (loadout-model first).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Spec covers goals, data model didle.loadout/1, executor, editor UX, unlock progression, safety rails, verification, cards, risks
- [x] #2 Every fact tagged V, S or U; open questions for the user listed with a recommended default
<!-- AC:END -->
