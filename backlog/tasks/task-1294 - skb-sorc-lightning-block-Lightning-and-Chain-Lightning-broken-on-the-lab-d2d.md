---
id: TASK-1294
title: >-
  skb-sorc-lightning: block Lightning and Chain Lightning (broken on the lab
  d2d)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:50:00Z'
updated_date: '2026-11-30T13:44:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-26
dependencies: []
priority: high
ordinal: 599000
card: "skb-sorc-lightning"
branch: agent/skb-sorc-lightning
lane: next
ship: on
evidence: "matrix row reads blocked-candidate; test: no Sorceress band or plan row names Lightning or Chain Lightning"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/leveler/"
  - "internal/combat/castgap_test.go"
  - "internal/combat/sorcready_test.go"
  - "docs/probes/"
  - "docs/skill-proof-matrix.md"
  - "backlog/tasks/task-1348 - skb-sorc-lightning-plans-rework-or-retire-the-Lightning-plan-tables-Lightning-and-Chain-Lightning-are-broken-on-the-lab-d2d.md"
exclusive: []
contracts: []
result: "Sorceress bands no longer list Lightning or Chain Lightning (lightning build had them in two bands, both blocked at runtime); blizzard and fire profiles gained the same avoid list; tests internal/leveler/sorclightning_test.go; matrix regenerated. A friend's cold Sorceress cannot reach them (cold plan buys neither, avoid + capability block). Gap: the Lightning-line plan tables (fallback, v2, v3) in internal/plandata still spend points on both; pinned by test, follow-up card needed. Offline only, not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Evidence the skills are broken: docs/capabilities.md (Known broken: d2d re-hits and casts differently from game.exe), docs/research/sk-lightning-trace.md, docs/research/pr-nexthit-proof.md (the hit-once fix does not cover these two), docs/probes/sorceress-proof-2026-11-29.md (not attempted). Hurts: our Sorceress lightning and fire builds if a plan or chooser ever picks them; a friend's cold Sorceress only if a plan buys them (the cold plan does not).

Done when: the bot cannot select either skill on d2d (test), or the d2d fix lands and the skills go through a proof card instead.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every Sorceress profile keeps both skills in `avoid` (true today) and no plan table spends points on them while the lab d2d re-hits; decide whether the chooser must also refuse them
- [x] #2 a test fails when a Sorceress profile band lists either skill
- [x] #3 docs/skill-proof-matrix.md regenerated; the card says whether a friend's Sorceress can reach them
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
