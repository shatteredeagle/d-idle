---
id: TASK-161
title: 'unlockorderqueue: order queue'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-08T03:16:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-4
dependencies: []
priority: low
ordinal: 139000
card: "unlockorderqueue"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/unlockorderqueue.go"
  - "internal/watch/unlockorderqueue_test.go"
  - "internal/watch/orderqueue.json"
  - "internal/watch/funwire.go"
  - "internal/watch/testdata/orderqueue-*.json"
  - "data/unlocks/ladder.json"
  - "docs/unlock-orderqueue.md"
exclusive: []
contracts: []
result: "Offline proof 2026-11-08: go test ./internal/watch ./internal/unlock and ./cmd/d2bot (-run OrderQueueWired|PactHalt) pass; slots, run in turn, stop on death, halt, charter and buy flows, post gates (TestOrderQueue* in internal/watch/unlockorderqueue_test.go, TestOrderQueueWiredThroughTheOrdersPath, TestPactHaltWithoutController). Fixtures only; NOT verified live. Stays open: AC #6 (live run) unticked; the queue is in memory only and the live quest reader is U. closecards3 Remaining (live): #6 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: LIVE check on a real run Den clear opens slot 1, a queued order is placed and run (not run; the live panels ch. Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Offline proof (fixtures, golden payloads, wiring tests) is the acceptance; the browser render and live-run boxes are dismissed by ADR 0031 and stay unticked (they move to docs/live-checks.md)."
verified: offline
evidence: "go test ./internal/watch ./internal/unlock ./cmd/d2bot (-run named in the result, 2026-11-08); browser and live-panel boxes dismissed by ADR 0031 point 1 (synthetic proof replaces a user look); class O in docs/probes/verify-matrix-2026-12-17.md Re-run 2026-12-20 on the builder at bd986c0417: go test -p 1 ./internal/watch/... ./internal/unlock/... ./internal/access/... ./internal/store/... ./internal/merc/... ./internal/invdesk/... all ok (V)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Unlock: Den of Evil cleared once; queue 2 or 3 orders, one slot per town service reached. Not on the two-week playable path. Design note: docs/research/unlockables.md (a brainstorm, not a decision). Technical check: check Den of Evil clear conditions against the data; orders must add agency and not make the watcher redundant.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ladder rows orderqueue (Den of Evil cleared), orderqueue2 and orderqueue3 exist; slots open in turn and stay locked until the trigger (TestOrderQueueLockedUntilTheDenAndSlotsOpenInTurn, two classes)
- [x] #2 orders run one at a time through the normal placer and the player's own orders go first (TestOrderQueueRunsOrdersInTurn, TestOrderQueueCancelsAndPlayersOrdersGoFirst)
- [x] #3 safety: a death stops the queue and it resumes on request; Halt (Pact pause) stops it and a guard refusal goes on to the next order (TestOrderQueueStopsOnDeathAndResumes, TestOrderQueueHaltStopsAndGuardRefusalGoesOn)
- [x] #4 API: GET/POST /api/orderqueue with the answer-route gates and bad-body errors; slot purchase through the ledger once (TestOrderQueuePostGatesAndBadBodies, TestOrderQueueBuySlotThroughTheLedgerOnce, TestOrderQueueCharterFlowAndKey)
- [x] #5 cmd/d2bot wiring: Quote, Halt = Pact Paused, death stop, slot rows from quest events (TestOrderQueueWiredThroughTheOrdersPath, TestPactHaltWithoutController, TASK-185)
- [ ] #6 LIVE check on a real run: Den clear opens slot 1, a queued order is placed and run (not run; the live panels check is pending)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
