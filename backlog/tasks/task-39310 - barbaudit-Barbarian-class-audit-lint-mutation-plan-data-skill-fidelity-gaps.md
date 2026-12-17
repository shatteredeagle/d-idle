---
id: TASK-39310
title: 'barbaudit: Barbarian class audit (lint mutation test, plan data, skill fidelity, earned-run gaps)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T15:00:00Z'
updated_date: '2026-12-10T15:00:00Z'
labels:
  - ops
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 739310
card: "barbaudit"
no_milestone: "owner class order, research only"
branch: agent/audit-barb
lane: next
verified: offline
owns:
  - "docs/research/class-audit-barbarian-2026-12-10.md"
evidence: "docs only; every claim cites the file or doc it came from, tagged V/S/U; mutation runs done in a scratch copy of the lint branch"
result: "docs/research/class-audit-barbarian-2026-12-10.md: build lint mutation test for the Barbarian (B1-B4, B6, B7 fire; B5 accepts 10 stat points at clvl 2 on 30-level tables and 20 on 90/99-level tables; a never-bought main attack is not seen), plan data and default sources (table main_attack dead for the Barbarian, profile prefers Bash over Double Swing, Frenzy never castable with the shield kit, no clvl 30 continuation), per-skill fidelity, ranked gaps to an earned Andariel kill, 10 ordered cards BA1 to BA10. Nothing run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner wants every class ready with the same default build, modelled skills and builds that pass a smell check. Done when: a sourced Barbarian audit with a mutation test of the build lint and an ordered card list exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/class-audit-barbarian-2026-12-10.md with lint mutation results, plan data, skill fidelity, gaps and ordered cards
- [x] #2 no secrets, private hostnames or IPs in the doc
<!-- AC:END -->
