---
id: TASK-75080
title: >-
  cfgpin: bump release/gates.json config_hash to the current effective app
  config
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T18:28:00Z'
updated_date: '2026-12-18T19:43:00Z'
labels:
  - bot
  - chore
  - lane-ship
milestone: m-10
dependencies: []
priority: medium
ordinal: 69027000
card: "cfgpin"
branch: agent/cfgpin
lane: next
verified: offline
owns:
  - "release/gates.json"
exclusive: []
contracts: []
result: "Closed 2026-12-20 (cleanup TASK-75229): config pin of release/gates.json config_hash; a pin has no live behaviour. Later bumps and the new hygiene check cfgpincheck 75086 keep it true. Original result: config pin only: release/gates.json config_hash set to 16a4606a4c50 (effcfg --app on this branch, after gcdefault); no shipped-code change; merged, not verified live. Stale pins left outside owns: tools/night.sh (NIGHT_CFG 7b7012c6c52b), tools/night-precheck.sh (PC_CFG 7b7012c6c52b), tools/night_test.sh and tools/night-precheck_test.sh (test stubs, 7b7012c6c52b); the NIGHT_CFG default lives in tools/night.sh, not tools/provingground/"
evidence: "go run ./cmd/effcfg --app -> top-level hash 16a4606a4c50; grep -rn 7b7012c6c52b --include=*.sh --include=*.json --include=*.md .; cleanup 2026-12-20: release/gates.json; tools/ci/cfgpin_check.sh; merge 0e7831708b (agent/cfgpin)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
release/gates.json line 3 pins config_hash 7b7012c6c52b; the review (docs/probes/project-review-2026-12-18.md Q1-3) already found it stale (main printed 97739ada4ec3), and gcdefault (bot.gcPercent 100 to 200), runswitch and the other knob changes move it again. The note in that file says: bump it in the same commit that changes the shipped config. After gcdefault is on main: run go run ./cmd/effcfg --app, put the printed 12-hex value in config_hash (and check the night-script defaults NIGHT_CFG references in tools/provingground/ for a stale pin, report them, do not edit outside owns). Say in the result that it is a config pin only. The didle-gate-check / hygiene line that compares the two is a separate card (cfgpin check from the review, not filed).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 config_hash equals go run ./cmd/effcfg --app on main after gcdefault
<!-- AC:END -->
