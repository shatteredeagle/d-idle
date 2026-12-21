---
id: TASK-75145
title: >-
  drvproto: the driver protocol our bot needs (needs first, upstreamable parts
  marked)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T18:44:00Z'
updated_date: '2026-12-20T00:53:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 69072000
card: "drvproto"
branch: agent/drvproto
lane: next
verified: offline
result: "Closed 2026-12-20 (cleanup TASK-75229): research doc on main; the spike it proposed ran as drvspike 75154. Original result: Docs only, not verified live: docs/research/driver-protocol-2026-12-19.md lists the five needs with verbs.json counts (reads 44 verbs, input 60, stepping 4, hash 1, session 2 + 20 setup), compares socket adapter, tick-synchronous contract and game-connection client, and recommends the tick contract over the existing socket; tick-sync sized at 25 to 40 h (U) with a 4 h spike (drvspike) and four proposed card texts."
evidence: "verbs.json summed by family (python3 -I); goroutine and wall-call inventory of cmd/d2bot and internal/ by a read-only Sonnet helper; upstream modding.md and determinism.md by gh api GET at 8df787b31; tools/preflight-local.sh; cleanup 2026-12-20: docs/research/driver-protocol-2026-12-19.md present on origin/main (checked 2026-12-20); merge 5b3d8647bf (agent/drvproto)"
owns:
  - "docs/research/driver-protocol-2026-12-19.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-19: build for our needs; upstream fit is a goal, never a gate. 3.3 is one option; D2 unanswered, nothing waits on it.
Consumer: dxstepper, and the proposed drvspike, ticksync1, tickinput cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the five needs of an outside driver (reads, input, stepping, hash and events, session control) each with what the bot reads or sends today
- [x] #2 two or three shapes compared with what each costs us and lets upstream use
- [x] #3 a short section could go upstream, and a recommendation for our first step; no code
<!-- AC:END -->
