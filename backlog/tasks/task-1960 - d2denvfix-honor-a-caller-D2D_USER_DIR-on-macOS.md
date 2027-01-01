---
id: TASK-1960
title: 'd2denvfix: honor a caller D2D_USER_DIR on macOS (bundle regression)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - ops
  - bug
  - unverified-live
  - lane-core
dependencies: []
priority: high
ordinal: 735000
card: "d2denvfix"
no_milestone: "urgent regression fix for the Mac app"
branch: agent/d2denvfix
lane: later
live_check: "Mac mini app start with D2D_USER_DIR set in the caller's environment; success: the d2d child process uses that directory (no per-instance darwin directory is added); go test of d2denv and d2dinput caller-wins already green"
verified: offline
result: "merged, not verified live: offline: the macOS user-dir env is table-tested; the Mac drill re-run was never done. Earlier result: UserDirEnv(goos, configDir, env) adds the darwin per-instance D2D_USER_DIR only when env has none; both callers (d2denv.Proc.Start, d2dinput lifecycle) pass cmd.Env. Table tests incl. caller-wins for every GOOS. NOT verified live on a Mac. Cleanup 2026-12-20: stays Verify; lane label changed from bot to core (owns internal/d2denv and d2dinput)."
evidence: "go test -p 1 ./internal/d2denv ./internal/d2dinput ./cmd/didlebundle ./cmd/d2bot ./internal/gclock ok; GOOS=darwin/windows vet ok; live proof is the macbuild4 drill, to be re-run | 2026-12-24 verifybatch1, tip 8c98abb7e5: go test -p 1 -run UserDir ./internal/d2denv ./internal/d2dinput ok (TestUserDirCallerValueWins, TestUserDirEnv, TestUserDirEnvCallerWins; the worker host via labrun, nice 19); the Mac mini app-start half is still open; stays Verify"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/d2denv/proc.go"
  - "internal/d2denv/userdir_test.go"
  - "internal/d2dinput/userdir.go"
  - "internal/d2dinput/userdir_test.go"
  - "internal/d2dinput/lifecycle.go"
  - "docs/probes/d2denv-darwin-userdir-2026-12-05.md"
exclusive: []
contracts: []
controls: "caller-wins test in internal/d2denv for every GOOS"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the maclab default overrode the bundle's D2D_USER_DIR, so a fresh bot found no characters. Done when: the caller's value wins and lab slots without one keep the per-instance dir.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 D2D_USER_DIR set only when unset, in d2denv and d2dinput
- [x] #2 table tests for darwin with and without a caller value, caller-wins guard for every GOOS
- [ ] #3 live: macbuild4 drill re-run on a Mac (Characters > 0, d2bot stays up)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).

Verify batch 2026-12-24 (verifybatch1, tip 8c98abb7e5): go test -p 1 -run UserDir ./internal/d2denv ./internal/d2dinput ok (TestUserDirCallerValueWins, TestUserDirEnv, TestUserDirEnvCallerWins; the worker host via labrun, nice 19); the Mac mini app-start half is still open; stays Verify
