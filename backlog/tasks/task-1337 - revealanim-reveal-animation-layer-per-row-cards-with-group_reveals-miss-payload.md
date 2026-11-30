---
id: TASK-1337
title: 'revealanim: reveal animation layer, per-row cards with group_reveals, miss payload'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T03:12:00Z'
labels:
  - watch
  - feature
milestone: m-5
dependencies: []
priority: medium
ordinal: 633000
card: "revealanim"
branch: agent/revealanim
lane: next
ship: on
evidence: d2d scenario vault.tabs-nowhere opens the three ladder rows; GET /api/reveals carries miss on each pending card (go test ./internal/watch -run Reveal)
wireframe: https://claude.ai/artifact/D1dQaUmguirRfQnuFzExdS
owns:
  - "internal/unlock/"
  - "internal/watch/web/panels/video/"
  - "internal/watch/revealapi_test.go"
  - "internal/watch/unlock.go"
  - "internal/watch/http_view.go"
  - "internal/watch/web/reveal-fx.css"
  - "internal/watch/testdata/reveal_anim.mjs"
  - "internal/loot/vault.go"
  - "internal/loot/vaulttabs.go"
  - "internal/loot/vaulttabs_test.go"
  - "cmd/d2bot/tabwire.go"
  - "cmd/d2bot/vaultwire.go"
  - "data/unlocks/"
  - "tools/uishots/"
  - "docs/contracts/vault-tabs.md"
  - "docs/unlock-reveal.md"
exclusive: []
contracts:
  - "vault-tabs"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Animation layer above the toolbar: freeze, lift on an arc, hang with bob, shake and red mark, card at about 3.2-3.6 s; Show me flies to the target (generic emblem variant for other rows), Later shrinks into the [?]
- [ ] #2 Reduced motion crossfade, hidden tab skips the intro, Esc skips and Esc on the card is Later, several pending play in turn, never repeats once acknowledged, replay saves nothing
- [ ] #3 Data: one overlay per ladder row by default, group_reveals flag (default false) groups the three vault rows; both modes tested
- [ ] #4 Miss event payload (item name, quality, footprint, ground position, hero position) additive and versioned, contract updated; older bot falls back to a fade-in at the hang spot
- [ ] #5 Tests: fake-clock stub-DOM stages, Go payload tests, uishots stages at 1200 and 390 px
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
