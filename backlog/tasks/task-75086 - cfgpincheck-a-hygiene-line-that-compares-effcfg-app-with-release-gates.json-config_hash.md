---
id: TASK-75086
title: 'cfgpincheck: a hygiene line that compares effcfg --app with release/gates.json config_hash'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T20:45:00Z'
labels:
  - ops
  - chore
  - lane-ship
milestone: m-10
dependencies: []
priority: medium
ordinal: 69028000
card: "cfgpincheck"
branch: agent/cfgpincheck
lane: next
verified: U
owns:
  - "tools/ci/check.sh"
  - "tools/ci/cfgpin_check.sh"
  - "tools/ci/test_cfgpin_check.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review (docs/probes/project-review-2026-12-18.md Q1-3) card 8, now proven: cfgpin (TASK-75080) set release/gates.json config_hash to 16a4606a4c50 after gcdefault; a few hours later the effective app config hash prints 34a3c6d736fe (corpseorder/corpseolder knob rows moved it), so the pin was stale again within hours, and the night scripts carry the same pin (nightpin, TASK-75081). A hand-bumped pin cannot work. Add a hygiene line in tools/ci/check.sh --hygiene-only: run go run ./cmd/effcfg --app and compare its top-level hash with release/gates.json config_hash; mismatch is a FAIL on main (the note in that file says: bump it in the same commit that changes the shipped config) and a WARN on agent branches whose diff does not touch the effective config; a fake effcfg in the test. Alternative the card may choose and say so: make config_hash derive from the effcfg output at release time (a generated file) instead of a pinned literal. Then bump the pins once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 check compares hash, fake-effcfg test, bump the two pins once
<!-- AC:END -->
