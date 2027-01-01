---
id: TASK-75986
title: 'launcher-stamp-env: launcher sets DIDLE_BUNDLE_VERSION/COMMIT/DATE when it starts the UI window (merge after the 0.1.11 cut)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-27T18:55:00Z'
labels:
  - ops
  - feature
  - lane-ship
dependencies: []
priority: low
ordinal: 69443000
card: "launchstamp"
no_milestone: "one-package follow-up of TASK-75982 (docs/process/one-package-scope-2026-12-27.md section 6); owner approved filing 2026-12-27"
branch: agent/launchstamp
lane: next
verified: U
result: "tested offline (vet, unit test TestOpenUIStampEnv, GOOS=windows vet), not verified live. Vars: VERSION=bundleVersion, COMMIT=botCommit or vcs.revision, DATE=vcs.time; empty ones are not exported, never \"unknown\"."
evidence: "go vet ./cmd/didlebundle; go test -p 1 ./cmd/didlebundle; GOOS=windows go vet of the package and its d2lod-bot deps"
owns:
  - "cmd/didlebundle/"
exclusive: []
contracts: []
updated_date: '2026-12-28 00:35'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Section 6 card D. MERGE AFTER THE 0.1.11 CUT: changes the content of the 0.1.11 bundle (tag path). Lane ship. Pair with card uistamp (ui lane), which reads the vars.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The launcher passes DIDLE_BUNDLE_VERSION, DIDLE_BUNDLE_COMMIT, DIDLE_BUNDLE_DATE to the window process at start (RunUI env, cmd/didlebundle main.go/uiapp); test in cmd/didlebundle; per-package go vet and go test -p 1; GOOS=windows go vet ./cmd/didlebundle plus its imports
<!-- AC:END -->
