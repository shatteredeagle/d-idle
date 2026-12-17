---
id: TASK-40750
title: 'necroaudit2: Necromancer class audit (lint mutation test, skill cap, plan data, skill fidelity, earned-run gaps)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T16:00:00Z'
updated_date: '2026-12-10T16:00:00Z'
labels:
  - ops
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 740750
card: "necroaudit2"
no_milestone: "owner class order, research only"
branch: agent/audit-necro
lane: next
verified: offline
owns:
  - "docs/research/class-audit-necromancer-2026-12-10.md"
evidence: "docs only; every claim cites the file or doc it came from, tagged V/S/U; mutation runs done with a temporary test that was not committed; cap replay by script over internal/plandata"
result: "docs/research/class-audit-necromancer-2026-12-10.md: build lint mutation test for the Necromancer (B1 to B4, B7 fire; B5 slack 5 on 30-level tables and 15 on 90-level; never-bought main attack, hotkey before first point and the cap are not seen), decomp71 cap replay (default table 0 breaks, necromancer_poison_nova_sme 14 rows), plan data against the SME path, skill fidelity (census ids, caps, curses, Bone Wall/Prison never cast, data-name faults), what the earned rows -b/-c need and how this differs from TASK-36100, 9 ordered cards NA1 to NA9. Nothing run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner wants every class ready with the same default build, modelled skills and builds that pass a smell check. Done when: a sourced Necromancer audit with a mutation test of the build lint, a per-level skill cap check and an ordered card list exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/class-audit-necromancer-2026-12-10.md with lint mutation results, cap replay, plan data, skill fidelity, gaps and ordered cards
- [x] #2 no secrets, private hostnames or IPs in the doc
<!-- AC:END -->
