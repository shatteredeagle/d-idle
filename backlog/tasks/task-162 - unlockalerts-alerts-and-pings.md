---
id: TASK-162
title: 'unlockalerts: alerts and pings'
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
ordinal: 140000
card: "unlockalerts"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/unlockalerts.go"
  - "internal/watch/unlockalerts_test.go"
  - "internal/watch/web/alerts.js"
  - "internal/watch/testdata/alerts-*.json"
  - "data/alerts/"
  - "docs/unlock-alerts.md"
  - "internal/watch/funwire.go"
  - "internal/watch/web/watch.html"
  - "internal/watch/web/app.css"
  - "data/unlocks/ladder.json"
exclusive: []
contracts: []
result: "Offline proof 2026-11-08: go test ./internal/watch ./internal/unlock passes; rules, cooldowns, filters, golden payloads for Sorceress and Paladin, token gates, outbound off by default and never contacts the network (TestAlertRulesFiltersAndCooldowns, TestAlertsGoalEventsTwoClasses, TestAlertsAPIAndTokenGates, TestOutboundDefaultOffNeverContactsTheNetwork, TestShippedLadderHasTheAlertsRow). Senders tested against httptest only; NOT verified live or in a browser. Stays open: AC #6 (browser) and #7 (live) unticked; cmd/d2bot does not read an outbound profile into FunConfig.Alerts, low-life has no emitter; docs/unlock-ladder.md still says no alerts row (stale, not this card's file). closecards3 Remaining (live): #6, #7 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: alerts toasts and notification centre render in a real browser (not run). Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Offline proof (fixtures, golden payloads, wiring tests) is the acceptance; the browser render and live-run boxes are dismissed by ADR 0031 and stay unticked (they move to docs/live-checks.md)."
verified: offline
evidence: "go test ./internal/watch ./internal/unlock ./cmd/d2bot (-run named in the result, 2026-11-08); browser and live-panel boxes dismissed by ADR 0031 point 1 (synthetic proof replaces a user look); class O in docs/probes/verify-matrix-2026-12-17.md Re-run 2026-12-20 on the builder at bd986c0417: go test -p 1 ./internal/watch/... ./internal/unlock/... ./internal/access/... ./internal/store/... ./internal/merc/... ./internal/invdesk/... all ok (V)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Unlock: tally spend on a charter; phone or desktop notifications on a unique, death, level-up, hero back in town. Not on the two-week playable path. Design note: docs/research/unlockables.md (a brainstorm, not a decision). Technical check: opt-in channels only; no hosts or tokens in the repo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ladder row alerts exists in data/unlocks/ladder.json and the alerts rule table loads; bad tables are errors (TestShippedLadderHasTheAlertsRow, TestAlertRulesShippedAndErrors)
- [x] #2 rules fire on unique, death, level-up and hero back in town, with cooldowns and filters; locked keeps only free rules (TestAlertRulesFiltersAndCooldowns, TestAlertsGoalEventsTwoClasses, TestAlertsLockedKeepsOnlyFreeRules, TestAlertsTownNeedsAFieldFirst)
- [x] #3 GET /api/alerts?since=N behind the viewer token gate, paging by seq (TestAlertsAPIAndTokenGates, TestAlertsSincePaging)
- [x] #4 outbound-off proof: zero config sends nothing, NewSender is nil unless enabled, no URL or token in the repo (TestOutboundDefaultOffNeverContactsTheNetwork, TestOutboundConfigErrorsAndConsent)
- [x] #5 outbound senders (webhook signed, no retry, ntfy, no redirect follow) work against httptest servers (TestWebhookSenderSignsAndDoesNotRetry, TestNtfySender, TestSenderInterfaceAndRedirectNotFollowed)
- [ ] #6 alerts toasts and notification centre render in a real browser (not run)
- [ ] #7 LIVE check on a real run: alerts appear for real events (not run; the live panels check is pending)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
