---
id: TASK-75039
title: 'wallclock: fake clock or load guard for nine wall-clock test ceilings, and TestRunFirstRunWebSetup'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T09:27:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-10
dependencies: []
priority: medium
ordinal: 69008000
card: "wallclock"
branch: agent/wallclock
lane: next
verified: U
owns:
  - "internal/d2dtown/adapter_wait_test.go"
  - "internal/d2denv/freeze_test.go"
  - "internal/d2denv/env_test.go"
  - "internal/d2denv/waits_test.go"
  - "internal/d2denv/fixobj_test.go"
  - "internal/d2dworld/linkabort_test.go"
  - "internal/d2dctl/waits_test.go"
  - "internal/bot/runner_test.go"
  - "internal/input/client_test.go"
  - "cmd/didlebundle/webwizard_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/project-review-2026-12-18.md Q2-4 (VERIFIED): real time.Since bounds with no raceEnabled, testing.Short or skip in default unit tests: internal/d2dtown/adapter_wait_test.go:25 (400 ms), internal/d2denv/freeze_test.go:77, internal/d2dworld/linkabort_test.go:47 (2 s), internal/d2denv/env_test.go:82 (2 s), internal/d2denv/waits_test.go:35 and fixobj_test.go:87 (3.5 s), internal/d2dctl/waits_test.go:33 (5 s), internal/bot/runner_test.go:936 (3 s), internal/input/client_test.go:118 (300 ms to 1 s). The gate host read load 25-30 during the failing attempts, so these are live flake sources (docs/process/timing-tests.md: fake clock, ratio, or raceEnabled guard). Also read and fix TestRunFirstRunWebSetup (cmd/didlebundle/webwizard_test.go; waitFor in run_test.go:213 polls 2000 x 1 ms = 2 s; it failed the whole-repo gate on 2026-12-17; passes alone). Tests only, no production change; if a test needs a production clock seam, list it in the report.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 each listed test uses a fake clock, ratio or raceEnabled/load guard
- [ ] #2 TestRunFirstRunWebSetup waits on a condition with a generous bound
<!-- AC:END -->
