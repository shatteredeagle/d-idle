---
id: TASK-75493
title: 'notifyassign: cmd/d2bot assigns the persisting notify desk to ladder.notify'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T03:04:00Z'
updated_date: '2026-12-23T04:36:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69271000
card: "notifyassign"
no_milestone: "follows notifywire 75476 and notifyship 75475"
branch: agent/notifyassign
lane: next
verify: live
verified: U
result: "merged, not verified live: d2dbackend assigns didleupdate.NewNotifyDesk(<o.data>/didle.json) to ladder.notify when o.data is set (nil otherwise: routes absent); offline test passes"
evidence: "go vet + go test -p 1 ./cmd/d2bot ok; GOOS=windows go vet ./cmd/d2bot ./internal/didleupdate ok"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "GET /api/notify on a running bot answers 200 with the events and a POST survives a restart (didle.json notify object)"
started: 2026-12-22
owns:
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/notifyassign_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-22 (option b): an unsaved toggle is worse than no route, so assign only the persisting desk. Constructor: didleupdate.NewNotifyDesk(didleJSONPath string) didleupdate.NotifyDesk (internal/didleupdate/autocheck.go, card notifyship TASK-75475, agent/notifyship ba62521c09); satisfies watch.NotifyDesk structurally; atomic writes keeping other keys; SetEvent rejects kinds outside crash/update-ready/hero-died/needs-attention/vault-full/game-files (the API route only offers three: check the route still answers for those). Start the worker ONLY after notifyship AND notifywire (75476) are on main (text links only). Check that cmd/d2bot may import internal/didleupdate (import cycle, Windows vet GOOS=windows go vet ./cmd/d2bot ./internal/didleupdate).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2dbackend.go next to o.ladder.labels: o.ladder.notify = didleupdate.NewNotifyDesk(filepath.Join(dataDir, "didle.json")) (dataDir as the launcher resolves it; if d2bot has no data dir, a nil desk and say so in the report)
- [x] #2 test: the ladder gets a desk satisfying watch.NotifyDesk, SetEvent rejects an unknown kind, and the memNotifyDesk default stays for tests only
- [ ] #3 Live check: GET /api/notify on a running bot answers 200 with the events and a POST survives a restart (didle.json notify object) (live check)
<!-- AC:END -->
