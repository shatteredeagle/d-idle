---
id: TASK-25715
title: 'planswitchon: plan switch on in the d.idle app preset (free token)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T04:51:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - feature
milestone: m-19
dependencies: []
priority: medium
ordinal: 25612000
card: "planswitchon"
branch: agent/planswitchon
lane: next
verified: U
result: "respec.planSwitch=1 in dIdleTuning; free token spends, used token with no gold verb shows a plain reason (offline tests, two classes); not verified live."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/switchwire_test.go"
  - "internal/points/switch_test.go"
  - "data/darklaunch/respec.planSwitch.json"
  - "docs/releases/0.1.6.md"
  - "CHANGELOG.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 respec.planSwitch=1 in the d.idle preset, gold half honest
<!-- AC:END -->
