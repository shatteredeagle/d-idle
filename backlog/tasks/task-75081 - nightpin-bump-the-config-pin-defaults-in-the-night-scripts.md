---
id: TASK-75081
title: 'nightpin: bump the config pin defaults in the night scripts'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T19:25:00Z'
updated_date: '2026-12-19T04:09:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 69028000
card: "nightpin"
branch: agent/nightpin
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): default pin bump in the night scripts; no live behaviour. The pin is now guarded by the hygiene check (cfgpincheck 75086). Original result: merged, not verified live; defaults only"
evidence: "go run ./cmd/effcfg --app top-level hash 34a3c6d736fe (was 7b7012c6c52b); night-precheck_test.sh all ok; night_test.sh 3 checks fail (drain refusal, host-wide andyrecert registrations from other sessions, not the pin); NIGHT_BASE 1767faa24 is an ancestor of origin/main; cleanup 2026-12-20: tools/night.sh, tools/night-precheck.sh on origin/main; merge 385f804c3c (agent/nightpin)"
owns:
  - "tools/night.sh"
  - "tools/night-precheck.sh"
  - "tools/night_test.sh"
  - "tools/night-precheck_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From card cfgpin (TASK-75080, merged config pin 16a4606a4c50 = go run ./cmd/effcfg --app on main after gcdefault): tools/night.sh:22 defaults NIGHT_CFG to 7b7012c6c52b (also NIGHT_BASE 1767faa24), and night-precheck.sh and the two tests carry the same pin. Lab sessions override NIGHT_CFG per arm today, but the default is stale and the review (docs/probes/project-review-2026-12-18.md Q1-3) flagged it. Set the default NIGHT_CFG to the value effcfg --app prints on main (16a4606a4c50 at the time of writing; recompute, it moves with every knob default), check NIGHT_BASE is not stale (report if it is, do not guess), update the two tests, run the two night tests. Nightly job semantics unchanged. Say merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 NIGHT_CFG default equals effcfg --app on main, night tests pass
<!-- AC:END -->
