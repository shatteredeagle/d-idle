---
id: TASK-1172
title: 'townplanwaive: town.plan owner look waived (ADR 0028 amended)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T00:13:00Z'
updated_date: '2026-11-29T00:31:00Z'
labels:
  - docs
  - chore
milestone: m-9
dependencies: []
priority: medium
ordinal: 557000
card: "townplanwaive"
lane: next
owns:
  - "docs/adr/0028-one-supply-need-town-planner.md"
  - "data/darklaunch/town.plan.json"
exclusive: []
contracts: []
allow-adr: true
ship: on
evidence: "docs and ledger JSON only; no behaviour change"
result: "ADR 0028 delivery line and the town.plan ledger criteria no longer require an owner look (user decision 2026-11-28, ADR 0031). Docs and ledger JSON only; not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: user policy 2026-11-28 (ADR 0031) waives the owner look before town.plan stages 3 to 5. Done when: ADR 0028 and the ledger row say synthetic proof per stage.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ADR 0028 and the ledger row say no owner look
<!-- AC:END -->
