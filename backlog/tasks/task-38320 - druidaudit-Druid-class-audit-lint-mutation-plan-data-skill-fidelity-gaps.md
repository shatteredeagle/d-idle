---
id: TASK-38320
title: 'druidaudit: Druid class audit (lint mutation test, plan data, skill fidelity, earned-run gaps)'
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
ordinal: 734310
card: "druidaudit"
no_milestone: "owner class order, research only"
branch: agent/audit-druid
lane: next
verified: offline
owns:
  - "docs/research/class-audit-druid-2026-12-10.md"
evidence: "docs only; every claim cites the file or doc it came from, tagged V/S/U; mutation runs done in a scratch copy of the lint branch"
result: "docs/research/class-audit-druid-2026-12-10.md: lint mutation test for the Druid (B1-B4, B6, B7 fire; B5 misses up to 5 extra stat points on a 30-level table and 15 on a 90-level one at clvl 2; hotkey/main-attack purchase and default parity not checked), plan data and default sources, per-skill fidelity table, ranked gaps to an earned Andariel kill, 9 ordered cards DA1 to DA9. Nothing run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner wants every class ready with the same default build, modelled skills and builds that pass a smell check. Done when: a sourced Druid audit with a mutation test of the build lint and an ordered card list exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/class-audit-druid-2026-12-10.md with lint mutation results, plan data, skill fidelity, gaps and ordered cards
- [x] #2 no secrets, private hostnames or IPs in the doc
<!-- AC:END -->
