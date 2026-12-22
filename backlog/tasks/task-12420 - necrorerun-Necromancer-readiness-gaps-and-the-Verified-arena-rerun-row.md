---
id: TASK-12420
title: 'necrorerun: Necromancer readiness gaps (curse memory from the table) and the Verified arena rerun row'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T21:30:00Z'
updated_date: '2026-12-07T21:30:00Z'
labels:
  - bot
  - feature
  - lane-bot
  - merged-not-verified
milestone: m-6
dependencies: []
priority: medium
ordinal: 12420000
card: "necrorerun"
branch: agent/necrorerun
verified: offline
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/combat/necro.go"
  - "internal/combat/necro_test.go"
  - "tools/provingground/scenarios/official.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "data/seeds/heldout.d/necrorerun.json"
  - "docs/probes/necrorerun-2026-12-07.md"
evidence: "go test -p 1 ./internal/combat ./internal/scenario ./cmd/d2scenario ok at nice 19 on the worker host; d2scenario validate ok | docs/probes/necrorerun-2026-12-07.md; docs/probes/act1-ready-necromancer-2026-12-20.md."
result: "Curse memory now follows the skills.txt duration (ln34) capped by the profile; Necromancer official row and 12 registered seeds added; gaps (a) (b) (d) found already done, (c) caps are not in skills.txt, (e) cause already in necrosolid. NOT run: the rerun (M4 slots full, M1 disk), commands in the probe doc. Not verified live. | Cleanup 2026-12-20 (bclean-verify4): AC4 (Verified arena rerun, never started) is obsolete: arena Verified rows no longer count; the Necromancer earned rows level.fresh-andariel-necro-b/-c (TASK-21500) are the live path. Offline gaps are closed."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Necromancer clvl 18 arena cell needs a Verified rerun on main and the offline gaps checked. Done when: gaps answered, row and seeds registered, rerun commands handed back.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Offline gaps (a) to (e) answered with evidence in docs/probes/necrorerun-2026-12-07.md
- [x] #2 Curse memory from the table, tests on Necromancer and a necro-less profile
- [x] #3 Necromancer official row and fresh seeds registered
- [ ] #4 Verified arena rerun (not started: no free Mac slot)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
