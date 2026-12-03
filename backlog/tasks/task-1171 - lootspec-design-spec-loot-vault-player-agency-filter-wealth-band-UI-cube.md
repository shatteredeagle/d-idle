---
id: TASK-1171
title: 'lootspec: design spec, loot vault player agency (filter, wealth band, UI cube)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:10:00Z'
updated_date: '2026-11-29T00:31:00Z'
labels:
  - docs
  - research
milestone: m-5
dependencies: []
priority: medium
ordinal: 556000
card: "lootspec"
lane: now
ship: on
evidence: "docs only: the spec file exists, leakcheck and backlog checks pass"
owns:
  - "docs/design/loot-vault-player-agency-2026-11-28.md"
exclusive: []
contracts: []
result: "Design spec written (docs only, nothing built, not verified live): docs/design/loot-vault-player-agency-2026-11-28.md. Finding: the vault already is a read-only copy (ground take is never called). Seven open questions for the user in section 14; 12 follow-up cards in section 11. Build-specific parts: none (costs come from the hero's own gear, belt and merc)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User-requested Fable design spec (2026-11-28): player-facing loot filter, bot pack vs vault copy, wealth band, UI cube. Done when the spec is committed and the open questions are listed for the user. Consumer: the cards of the spec, section 11 (vaultcount, twinsafe, filterscope, appetite, forkcube first).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Spec covers goals, model, filter and editor, wealth band, sell pacing, UI cube, migration, synthetic verification, cards, risks, open questions
- [x] #2 How the bot gets physical items today is established from code with V tags
- [x] #3 leakcheck, contracts check and backlog check pass
<!-- AC:END -->
