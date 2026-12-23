---
id: TASK-75476
title: 'notifywire: cmd/d2bot creates NotifyAPI, binds the desk and sets Fun.Notify'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T00:15:00Z'
updated_date: '2026-12-23T04:35:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69257000
card: "notifywire"
no_milestone: "follows notifyapi 75472, wire only"
branch: agent/notifywire
lane: next
verify: live
verified: U
result: "merged, not verified live: ladder.notify desk field, notifyAPI() binds it to Fun.Notify (nil desk: no route), in-memory default desk memNotifyDesk (all three events ON) in notifywire.go; not yet assigned in d2dbackend.go (not owned), persistence is notifyship"
evidence: "go vet ./cmd/d2bot; nice -n 19 go test -p 1 ./cmd/d2bot (ok); TestNotifyWire, TestMemNotifyDeskDefaultsOn"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "GET /api/notify on a running bot answers 200 with the three events (not 503 off) once a desk is bound"
started: 2026-12-22
owns:
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/notifywire.go"
  - "cmd/d2bot/notifywire_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Depends on TASK-75472 notifyapi (agent/notifyapi, internal/watch/notifyapi.go: NotifyAPI, NewNotifyAPI, Bind, NotifyDesk{Events() map[string]bool; SetEvent(kind string, on bool) error}, Fun.Notify). The desk implementation that persists the values in data/didle.json is the ship card notifyship TASK-75475, not this card; this card only wires. Start the worker after notifyapi is on main (text link only: check.py rejects a dependency on a card not yet on main). Small, ON by default, not CFG. Coordinator order 2026-12-22.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ladder.go: a notify watch.NotifyDesk field; when set, rig.Fun.Notify = watch.NewNotifyAPI() and Bind(desk); nil desk leaves Fun.Notify nil (routes absent, as for the other desks)
- [x] #2 test with a fake NotifyDesk: GET answers the three events default on, POST kind/on reaches SetEvent; nil desk: no route
- [ ] #3 Live check: GET /api/notify on a running bot answers 200 with the three events (not 503 off) once a desk is bound (live check)
<!-- AC:END -->
