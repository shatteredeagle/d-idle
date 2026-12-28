---
id: TASK-76115
title: 'cfgautopin: generate and re-pin release/gates.json config_hash at merge'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T23:36:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 69494000
card: "cfgautopin"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/board-tooling1228
lane: next
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28, owner decided): every card that moves the effective app config changes release/gates.json config_hash, so such branches can only queue one at a time; a 5-card chain took about 3 hours of serial rebase plus re-pin relays. Detection already exists (tools/ci/cfgpin_check.sh, effcfg --app, TASK-75080 cfgpin and TASK-75086 cfgpincheck) but nothing fixes the pin. Fix: the merge step computes go run ./cmd/effcfg --app after merging onto main and writes config_hash into release/gates.json itself (generated, like the shared files), so authors never re-pin and hash-moving branches stop conflicting. Done proves: two queued branches that both move the hash merge back to back with no rebase relay, and cfgpin_check stays green on main. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Merge step regenerates release/gates.json config_hash from effcfg --app at merge time (ops repo), with unit tests
- [ ] #2 Authors no longer need to touch release/gates.json; cfgpin_check and docs/merging-generated.md updated
- [ ] #3 Live check: two hash-moving branches queued together both merge without a manual re-pin
<!-- AC:END -->
