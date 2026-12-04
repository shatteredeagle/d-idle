---
id: TASK-1629
title: >-
  testrules: variable-control checklist, controls: card field, claims rules,
  release_rule
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T18:02:00Z'
updated_date: '2026-12-04T18:29:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 736000
card: "testrules"
no_milestone: "process docs from the 2026-12-04 testing review"
branch: agent/testrules
lane: next
verified: offline
owns:
  - "docs/process/variable-control.md"
  - "docs/process/labels-and-claims.md"
  - "docs/process/proving-ground.md"
  - "docs/backlog-howto.md"
  - "docs/agents/brief-template.md"
  - "tools/backlog/check.py"
  - "tools/backlog/new_task.py"
  - "tools/backlog/test_check.py"
  - "tools/backlog/test_new_task.py"
  - "data/seeds/heldout.json"
  - "data/seeds/check.py"
  - "data/seeds/test_check.py"
  - "GLOSSARY.md"
  - "docs/decisions.md"
  - "docs/probes/andariel-heldout-paladin-2026-12-03.md"
  - "docs/probes/andariel-recert-paladin-2026-12-03.md"
  - "docs/probes/andariel-heldout-sorceress-2026-12-03.md"
  - "docs/probes/sorceress-strength-2026-12-03.md"
  - "docs/probes/nav-sweep-2-2026-12-04.md"
  - "docs/probes/bossarena-sweep-2026-12-03.md"
  - "docs/probes/sorceress-atk-arena-2026-12-03.md"
  - "docs/research/act1-leveling-curve-2026-12-04.md"
  - "docs/probes/dark-queue-final-2026-11-27.md"
  - "docs/soaks/gate2-multiseed-20261107-1811-g2h.md"
exclusive: []
contracts: []
allow-adr: true
result: "Docs and process only. Ran python3 -I tools/backlog/test_check.py, test_new_task.py, data/seeds/test_check.py and data/seeds/check.py (all OK); not run on a game."
evidence: "tools/backlog/test_check.py test_controls_for_measuring_cards; data/seeds/test_check.py test_release_rule_and_tiers"
controls: "free: docs-only card, no run. 1 claim: none. 2 event: n/a. 3 hero: n/a. 4 gear: n/a. 5 seeds: none drawn. 6 code: tools/backlog and data/seeds on main. 7 clock: n/a. 8 judge: unit tests. 9 can fail: tests assert the RED paths. 10 rule: the owner decisions of 2026-12-04."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decisions 2026-12-04 on the testing methodology review. Done when: the checklist, the controls: field, the claims rules and the 8-of-10 release_rule are written and checked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 variable-control.md and claims rules written
- [x] #2 controls: field checked and tested
- [x] #3 review banners applied, release_rule in heldout.json
<!-- AC:END -->
