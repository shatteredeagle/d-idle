---
id: TASK-1439
title: 'respec5: wire respec chore into cmd/d2bot (slice 5, offline)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T04:02:00Z'
updated_date: '2026-12-01T04:40:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-22
dependencies: []
priority: medium
ordinal: 671000
card: "respec5"
branch: agent/respec5
lane: next
ship: on
evidence: go test -p 1 ./cmd/d2bot -run TestRespec
result: "Slice 5 offline: cmd/d2bot builds RespecDeps (desk Store, locked build as source, token via questmem Progress, Needs-you Ask) only for a locked build with an enabled respec row; Runner.SetRespec; notLiveAkara errors so the chore gives up with a row. Tests: go test -p 1 ./cmd/d2bot -run TestRespec. NOT verified live; no live Akara adapter."
owns:
  - "cmd/d2bot/respecwire.go"
  - "cmd/d2bot/respecwire_test.go"
  - "cmd/d2bot/pointswire.go"
  - "internal/bot/respecset.go"
  - "internal/points/deskstore.go"
  - "docs/design/respec-2026-11-30.md"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the town chore (respec4) was inert; it needs its deps built in the bot. Done when: deps are built for builds with a respec row and the not-live adapter gives up cleanly.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 RespecDeps built in cmd/d2bot, set only when the locked build has an enabled respec row
- [x] #2 Not-live Respecer gives up with a Needs-you row
- [x] #3 Tests: Sorceress builds deps, Paladin and missing adapter stay nil
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
