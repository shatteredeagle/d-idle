---
id: TASK-76210
title: 'standintap: POST /api/quests/<id>/start|try carries the caller, so the board stand-in is distinguishable from a human tap'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T00:52:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies: []
priority: high
ordinal: 69540000
card: "standintap"
serves: "player:a human Start tap always works while the harness stand-in can be held"
branch: agent/standintap
lane: next
ship: on
evidence: "go test -count=1 -short -p 1 ./internal/watch ./internal/questboard (TestQuestsCallerHeader); the board start event carries Caller=standin when the request header X-Board-Caller: standin is set"
verified: U
owns:
  - "internal/watch/questsapi.go"
  - "internal/watch/questsapi_test.go"
  - "internal/questboard/audit.go"
  - "docs/questboard.md"
exclusive: []
contracts: []
result: "merged, not verified live: X-Board-Caller: standin sets Caller=standin on the questboard.AuditEvent of start and try (audit ring and Desk.Record); human unchanged; bot behaviour untouched (the hold is a follow-up card)."
updated_date: '2026-12-31 01:45'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-30 (popup): the Andariel potion hold applies to the BOT only; a human Start tap must always work (docs/questboard.md line stays true). Today a human tap and the cmd/d2scenario board-taps stand-in (cmd/d2scenario/tap.go t.post) both POST /api/quests/<id>/start and the board cannot tell them apart. Wire part (api lane): the handler reads the request header X-Board-Caller; the value standin sets Caller="standin" on the board start/try event (the action struct in internal/watch/questsapi.go around line 184-189); any other or missing value is a human. Additive wire change, no new endpoint; the response is unchanged. Follow-up cards (not this one): lane-lab sets the header in cmd/d2scenario/tap.go (every post of the stand-in); lane-bot (andgatehold TASK-76200) applies the Andariel potion hold only when Caller is standin, after both merge.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the request header X-Board-Caller: standin sets Caller standin on the board start and try action (tested: standin, human with no header, human with another value; the response body and status are unchanged for a human)
- [x] #2 the api doc names the header (ask the coordinator if docs are not on the card owns); go test -count=1 -short -p 1 ./internal/watch; preflight clean; result says merged, not verified live
<!-- AC:END -->
