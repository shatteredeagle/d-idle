---
id: TASK-76218
title: 'apiany: scenario assert api_any (any reply in an index range satisfies a path comparison)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-31T09:13:00Z'
labels:
  - bot
  - feature
  - lane-lab
milestone: m-15
dependencies: []
priority: medium
ordinal: 69544000
card: "apiany"
result: "api_any scenario assert added (board.go evalAPIAny, validation like api_falls, state.go dispatch); offline unit tests only, not verified live"
serves: "evidence"
branch: agent/apiany-code
lane: next
ship: on
evidence: "go vet and go test -short -count=1 -p 1 ./internal/scenario (TestAPIAny, hit, no hit, missing path, no replies in range, bad range)"
verified: U
owns:
  - "internal/scenario/board.go"
  - "internal/scenario/board_test.go"
  - "internal/scenario/state.go"
exclusive: []
contracts: []
updated_date: '2026-12-31 09:32'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
senses.target.lifepct.* cannot pass with api_reply (one index) or api_falls (needs two numbers): the target unit is present in only 2 to 3 of 12 replies. Add the assert kind api_any: true when ANY recorded reply of trigger.api in index..to_index has a numeric or string value at path that satisfies equals, min or max. Evidence: lane-lab rerun6, replies.json of senses.target.lifepct.* (target in 2-3 of 12 replies, reply 6 had none). Spec: kind api_any, fields index, to_index (above index), path, one of equals/min/max (reuse api_reply path semantics, including units[target=true] filter), validation errors like api_falls; unit test in internal/scenario/board_test.go covering: a hit in a middle reply, no hit anywhere, a missing path, bad range; the failing assert reason names the range and the values seen. Then senses.json rows switch to api_any in a follow-up data card (lane-bot).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 api_any assert kind added to internal/scenario/board.go with the fields and validation above
- [x] #2 unit tests in internal/scenario/board_test.go cover a hit, no hit, missing path and a bad range
- [x] #3 go vet and go test ./internal/scenario pass; docs line for the kind where api_falls is documented
<!-- AC:END -->
