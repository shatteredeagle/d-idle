---
id: TASK-50900
title: 'tapskip: stand-in tapper gives up an optional quest after two parks'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T01:36:00Z'
updated_date: '2026-12-15T20:49:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
milestone: m-14
dependencies: []
priority: medium
ordinal: 50900000
card: "tapskip"
branch: agent/w-tapskip
lane: next
verified: offline
evidence: "go test -p 1 -count=1 ./cmd/d2scenario ok; docs/probes/earned-andariel-f6140-2026-12-18.md"
result: "offline-verified: go test ./cmd/d2scenario ok 2026-12-20; tapskip default(2) is in use in the earned runs (RUN.txt lines cited in docs/probes/earned-andariel-f6140-2026-12-18.md)."
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Optional quest parked twice is never tapped again; log line written
- [x] #2 Required quest keeps the Stop limit
<!-- AC:END -->

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). offline-verified: go test ./cmd/d2scenario ok 2026-12-20; tapskip default(2) is in use in the earned runs (RUN.txt lines cited in docs/probes/earned-andariel-f6140-2026-12-18.md).
