---
id: TASK-75475
title: >-
  notifyship: notify settings writer, vault-full on by default, edge-triggered
  monitor
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T00:06:00Z'
updated_date: '2026-12-23T04:35:00Z'
labels:
  - bot
  - feature
  - lane-ship
milestone: m-19
dependencies:
  - TASK-75472
priority: medium
ordinal: 69257000
card: "notifyship"
branch: agent/notifyship
result: 'merged, not verified live: vault-full default on in NoticeKinds, didleupdate.NotifyDesk (watch.NotifyDesk) shares one writer with didle notify, probe fires vault-full once per false-to-true glance edge; lane-bot still has to Bind the desk in cmd/d2bot'
evidence: 'go test -p 1 ./cmd/didlebundle ./internal/didleupdate ok; GOOS=windows go vet clean'
lane: next
verified: U
owns:
  - "cmd/didlebundle/notify.go"
  - "cmd/didlebundle/notifycmd.go"
  - "cmd/didlebundle/settings.go"
  - "cmd/didlebundle/monitor.go"
  - "internal/didleupdate/autocheck.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-22 (card notifydefaults, 75471): hero-died, needs-attention and vault-full notifications are all on by default. Ship side of the notify toggles: the writer implements the NotifySettings interface defined by card notifyapi (75472), which also adds the glance field vaultFull. Done when: defaults on incl. vault-full, edge trigger fires once per transition, didle notify on|off still works.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Defaults on: hero-died, needs-attention and vault-full are all ON by default; vault-full is in NoticeKinds and removed from retiredKinds in cmd/didlebundle/notify.go; test covers the defaults
- [x] #2 The didle.json writer implements internal/watch NotifySettings (pattern: SetUpdateCheck in internal/didleupdate/autocheck.go, notify object in data/didle.json); Notify in cmd/didlebundle/monitor.go is edge-triggered on the additive GET /api/glance field vaultFull and fires once per transition (test)
- [x] #3 didle notify on|off still works, with tests; no existing field or command changes
<!-- AC:END -->
