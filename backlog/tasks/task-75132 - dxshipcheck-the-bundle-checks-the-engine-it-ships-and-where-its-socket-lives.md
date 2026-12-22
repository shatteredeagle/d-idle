---
id: TASK-75132
title: 'dxshipcheck: the bundle checks the engine it ships and where its socket lives'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:10:00Z'
labels:
  - bot
  - bug
  - lane-ship
milestone: m-8
dependencies:
  - TASK-75127
  - TASK-75166
  - TASK-75167
priority: high
ordinal: 69059000
card: "dxshipcheck"
branch: agent/dxshipcheck
lane: later
verified: U
partial: true
partial_reason: "box 1 (launcher caps check refusing when a shipped verb is missing) is no longer blocked on dxwirelive (TASK-75127, Done); it is open work for the launcher owner. Box 2 wiring is carried by shipwire (TASK-75166, launcher, Proposed) and d2botsock (TASK-75167, d2bot, Proposed); the container part is merged. hygsweep dropped its dependency on this card. Text refreshed 2026-12-22"
owns:
  - "cmd/didlebundle/enginecheck.go"
  - "cmd/didlebundle/enginecheck_test.go"
  - "deploy/d2d-container/entrypoint.sh"
  - "docs/probes/dx-shipcheck.md"
exclusive: []
result: "Audit done (docs/probes/dx-shipcheck.md): channel is unix-socket only, default paths private (bundle run dir 0700 when it creates it, container /run/d2d 0700); gaps are a pre-existing wider dir and d2bot alone falling back to the temp dir. Container entrypoint now chmods the socket dir 0700; D7 done (timescale arm removed). EnsureSocketDir/CheckSocketDir added and tested but not wired (main.go not owned). Criteria 1 and 2 open: follow-up cards in the probe doc. Merged, not verified live."
evidence: "go test -p 1 -run TestEnsureSocketDir ./cmd/didlebundle ok; GOOS=windows go vet ./cmd/didlebundle clean; ENTRYPOINT_DRYRUN checks below"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 15, NOW, 3 h. Socket location and permissions audit (decision D1 is pinned: ship the channel for now, revisit when a game-connection client exists; this card is D1's condition). The plan table also lists fkdevctlopt as a dependency: it is NOT made one here, because the audit and the caps check need no build option; only a later 'refuse when the channel is built out' branch would. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 at start the launcher asks caps and refuses to run, with the missing names, when a verb the verb map marks shipped is absent (test with the fake)
- [ ] #2 the control socket is created in a directory only the user can enter (mode 0700) in the bundle and in the container; the check fails closed when the directory is wider (test with a runtime.GOOS guard for Windows)
- [x] #3 the card result says what the audit of socket location and permissions found today (plan risk R7)
- [x] #4 GOOS=windows go vet ./cmd/didlebundle and the packages it imports pass
<!-- AC:END -->
