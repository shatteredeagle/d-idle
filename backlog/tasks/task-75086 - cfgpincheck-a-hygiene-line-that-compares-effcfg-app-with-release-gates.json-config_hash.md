---
id: TASK-75086
title: >-
  cfgpincheck: a hygiene line that compares effcfg --app with release/gates.json
  config_hash
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T20:45:00Z'
updated_date: '2026-12-19T05:45:00Z'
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
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): hygiene check tools/ci/cfgpin_check.sh is wired into tools/ci/check.sh --hygiene-only (3 references); test_cfgpin_check.sh covers six cases; runs on every preflight. Original result: merged, not verified live. Chose the check (not a generated file): tools/ci/cfgpin_check.sh in check.sh --hygiene-only. FAIL on main; on a branch FAIL when the diff touches internal/, data/, cmd/effcfg/ or release/, else WARN. Pin bumped once to 4e9695111314 (gates.json ride-along allowed by the coordinator). It goes stale with every knob default, so a branch that changes one must bump it in the same commit."
evidence: "bash tools/ci/test_cfgpin_check.sh: 6 ok (fake effcfg). go run ./cmd/effcfg --app hash 4e9695111314 equals release/gates.json. The night scripts carry their own pin (card nightpin, 4e9695111314 at the time) and are not checked here.; cleanup 2026-12-20: tools/ci/cfgpin_check.sh, tools/ci/test_cfgpin_check.sh on origin/main; merge c1e2cb1052 (agent/cfgpincheck)"
owns:
  - "tools/ci/check.sh"
  - "tools/ci/cfgpin_check.sh"
  - "tools/ci/test_cfgpin_check.sh"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review (docs/probes/project-review-2026-12-18.md Q1-3) card 8, now proven: cfgpin (TASK-75080) set release/gates.json config_hash to 16a4606a4c50 after gcdefault; a few hours later the effective app config hash prints 34a3c6d736fe (corpseorder/corpseolder knob rows moved it), so the pin was stale again within hours, and the night scripts carry the same pin (nightpin, TASK-75081). A hand-bumped pin cannot work. Add a hygiene line in tools/ci/check.sh --hygiene-only: run go run ./cmd/effcfg --app and compare its top-level hash with release/gates.json config_hash; mismatch is a FAIL on main (the note in that file says: bump it in the same commit that changes the shipped config) and a WARN on agent branches whose diff does not touch the effective config; a fake effcfg in the test. Alternative the card may choose and say so: make config_hash derive from the effcfg output at release time (a generated file) instead of a pinned literal. Then bump the pins once.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 check compares hash, fake-effcfg test, bump the two pins once
<!-- AC:END -->
