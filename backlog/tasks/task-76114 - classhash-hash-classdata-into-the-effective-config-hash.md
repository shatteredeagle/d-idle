---
id: TASK-76114
title: 'classhash: hash classdata into the effective config hash'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:35:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 69498000
card: "classhash"
serves: "infra"
no_milestone: "owner decisions 2026-12-28"
branch: agent/board-triageans
lane: next
verified: U
owns:
  - "cmd/effcfg/main.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner approved 2026-12-28 (drift triage Q18, TASK-75454, docs/probes/hash-classdata-2026-12-22.md): hash classdata into the effective config hash (effcfg tables_hash). ONE commit re-pins every pin (release/gates.json config_hash, night-precheck PC_CFG); schedule it between nights; merge ALONE. Done when: effcfg --app moves on a classdata edit and the pins are re-pinned in the same commit.
<!-- SECTION:DESCRIPTION:END -->
