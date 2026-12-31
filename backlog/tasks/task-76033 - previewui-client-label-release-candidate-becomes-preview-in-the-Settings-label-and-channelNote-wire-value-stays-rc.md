---
id: TASK-76033
title: 'previewui: client label ''release candidate'' becomes ''preview'' in the Settings label and channelNote (wire value stays rc)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-27T23:50:00Z'
labels:
  - ops
  - feature
  - lane-ship
dependencies: []
priority: low
ordinal: 69459000
card: "previewui"
serves: "infra"
no_milestone: "option B approved by the owner 2026-12-27 (docs/process/channel-simplification-2026-12-27.md, sections 3-4)"
branch: agent/previewui
lane: next
verified: U
owns:
  - "cmd/didlebundle/settings.go"
  - "cmd/didlebundle/update.go"
  - "cmd/didlebundle/update_test.go"
exclusive: []
contracts: []
result: "channelNote and the settings.go comment say preview; wire values stable and rc untouched. Tested offline, not verified live; merge after launchstamp (same package)."
evidence: "go vet ./cmd/didlebundle; go test -p 1 ./cmd/didlebundle ok; GOOS=windows go vet of didlebundle, didleupdate and deps clean"
updated_date: '2026-12-28 01:33'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Bundle content change, lands after the 0.1.11 cut. Shares cmd/didlebundle with card launchstamp (TASK-75986); rebase on main after it merges. Re-filed from chancards (TASK-75992) on its own branch.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 User-visible strings say preview; update_channel and manifest channel values stay stable and rc (manifest.go:160, settings.go:106-107 untouched); tests updated; go vet and go test -p 1 for cmd/didlebundle; GOOS=windows go vet ./cmd/didlebundle plus its imports
<!-- AC:END -->
