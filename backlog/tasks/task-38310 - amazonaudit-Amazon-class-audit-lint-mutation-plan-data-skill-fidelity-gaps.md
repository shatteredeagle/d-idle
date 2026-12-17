---
id: TASK-38310
title: 'amazonaudit: Amazon class audit (lint mutation test, plan data, skill fidelity, earned-run gaps)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T14:00:00Z'
updated_date: '2026-12-10T14:00:00Z'
labels:
  - ops
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 734300
card: "amazonaudit"
no_milestone: "owner class order, research only"
branch: agent/audit-amazon
lane: next
verified: offline
owns:
  - "docs/research/class-audit-amazon-2026-12-10.md"
evidence: "docs only; every claim cites the file or doc it came from, tagged V/S/U; mutation runs done in a scratch copy of the lint branch"
result: "docs/research/class-audit-amazon-2026-12-10.md: build lint mutation test for the Amazon (every rule fires except B5, which accepts up to 20 stat points at clvl 2), blind spots, plan data and default sources, per-skill fidelity table, ranked gaps to an earned Andariel kill, 7 ordered cards AM1 to AM7. Nothing run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner wants every class ready with the same default build, modelled skills and builds that pass a smell check. Done when: a sourced Amazon audit with a mutation test of the build lint and an ordered card list exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/class-audit-amazon-2026-12-10.md with lint mutation results, plan data, skill fidelity, gaps and ordered cards
- [x] #2 no secrets, private hostnames or IPs in the doc
<!-- AC:END -->
