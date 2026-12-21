---
id: TASK-46800
title: 'nophone: d2d never gets a crash-report flag or a SENTRY env'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - bot-fix
  - bot
  - lane-core
milestone: m-14
dependencies: []
priority: medium
ordinal: 468000
card: "nophone"
branch: "agent/w-nophone"
owns:
  - "internal/d2dinput/crashenv.go"
  - "internal/d2dinput/crashenv_test.go"
  - "internal/d2dinput/lifecycle.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/nophone_test.go"
exclusive: []
contracts: []
result: "offline-verified: go test ./internal/d2dinput ./cmd/didlebundle ok 2026-12-20 (TestStartScrubsSentryEnv, TestBundleNeverEnablesCrashReports, red before)."
verified: offline
evidence: "go test -p 1 -count=1 ./internal/d2dinput ./cmd/didlebundle ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S. Guards 1 and 2 of docs/research/phone-home-audit-2026-12-10.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test pins D2DArgs and plan args without crash flags
- [x] #2 d2d child env and plan env scrubbed of SENTRY_* and D2D_CRASH_NOTES, tests fail on the old code
- [x] #3 Exact fork patch for the empty launcher DSN written in the result
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./internal/d2dinput ./cmd/didlebundle ok 2026-12-20 (TestStartScrubsSentryEnv, TestBundleNeverEnablesCrashReports, red before).
