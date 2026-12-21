---
id: TASK-160
title: 'unlockatlas: waypoint atlas'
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
ordinal: 138000
card: "unlockatlas"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/unlockatlas.go"
  - "internal/watch/unlockatlas_test.go"
  - "internal/watch/funwire.go"
  - "internal/watch/web/"
  - "internal/watch/testdata/atlas-*.json"
  - "data/atlas/"
  - "data/unlocks/ladder.json"
  - "docs/unlock-atlas.md"
exclusive: []
contracts: []
result: "Offline proof 2026-11-08: go test ./internal/watch ./internal/unlock and ./cmd/d2bot (-run BestiaryWired, which also fetches the atlas) pass; golden payloads for Sorceress and Paladin, dark and lit proposal node, token gates (TestAtlasGoldenTwoClasses, TestAtlasReplayAndGates, TestAtlasTableAndErrors). Fixtures only; NOT verified live or in a browser. Stays open: AC #5 (browser) and #6 (live) unticked. closecards3 Remaining (live): #5, #6 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: atlas panel renders in a real browser (not run). Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Offline proof (fixtures, golden payloads, wiring tests) is the acceptance; the browser render and live-run boxes are dismissed by ADR 0031 and stay unticked (they move to docs/live-checks.md)."
verified: offline
evidence: "go test ./internal/watch ./internal/unlock ./cmd/d2bot (-run named in the result, 2026-11-08); browser and live-panel boxes dismissed by ADR 0031 point 1 (synthetic proof replaces a user look); class O in docs/probes/verify-matrix-2026-12-17.md Re-run 2026-12-20 on the builder at bd986c0417: go test -p 1 ./internal/watch/... ./internal/unlock/... ./internal/access/... ./internal/store/... ./internal/merc/... ./internal/invdesk/... all ok (V)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Unlock: first waypoint taken; lit nodes, silhouettes for locked, the hero's proposed next zone. Not on the two-week playable path. Design note: docs/research/unlockables.md (a brainstorm, not a decision). Technical check: view only; check which waypoint data the bot already records.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ladder row atlas opens on the first waypoint taken (Codex waypoint), offline (TestAtlasGoldenTwoClasses)
- [x] #2 GET /api/atlas returns watch.atlas/1: lit nodes from the Codex, silhouettes for locked, the first pending proposal as the hero's next zone, on a dark and a lit node (TestAtlasGoldenTwoClasses)
- [x] #3 viewer token gates and replay safety (TestAtlasReplayAndGates); waypoint table errors name the row (TestAtlasTableAndErrors)
- [x] #4 cmd/d2bot needs no config: NewFun builds the atlas from the ladder row, Codex and proposal desk (docs/unlock-atlas.md, TestBestiaryWiredWithTableAndRestart, TASK-185)
- [ ] #5 atlas panel renders in a real browser (not run)
- [ ] #6 LIVE check on a real run: nodes light as waypoints are taken (not run; the live panels check is pending)
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Closed in the 2026-11-10 true-up (docs/research/project-review-2026-11-10.md section 3.1): merged, offline acceptance proven; open live checks moved to docs/live-checks.md (TASK-253).
<!-- SECTION:NOTES:END -->
