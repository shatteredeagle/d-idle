---
id: TASK-1337
title: >-
  revealanim: reveal animation layer, per-row cards with group_reveals, miss
  payload
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T03:12:00Z'
updated_date: '2026-11-30T03:51:00Z'
labels:
  - watch
  - feature
  - merged-not-verified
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
result: "Reveal animation built, not verified live (stub-DOM tests with a fake clock and headless pictures only). New layer above the toolbar (reveal-anim.js, reveal-fx.css): freeze, lift on an arc, hang with bob, shake and red mark, card at 3.6 s; Show me flies to the target and outlines the controls (the vault page opens when none are on the page), Later shrinks into the [?], emblem variant for other rows; reduced motion crossfade 0.65 s, hidden tab skips, Esc skips and Esc on the card is Later, several cards in turn, ack once, replay saves nothing. Data: one overlay per ladder row, group_reveals false (grouped mode built and tested). Miss payload v1 (name, quality, w x h, ground and hero position) rides on the seen event, loot.VaultWiring.SeenMiss, contract vault-tabs updated. U: the ground-spot projection and the page controls carrying data-reveal-target. Build-specific: none (item data comes from the drop). Tests: go test -p 1 ./internal/unlock ./internal/watch ./internal/loot ./cmd/d2bot ./tools/uishots, whole repo via labrun; pictures tools/uishots/revealshots.sh."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Animation layer above the toolbar: freeze, lift on an arc, hang with bob, shake and red mark, card at about 3.2-3.6 s; Show me flies to the target (generic emblem variant for other rows), Later shrinks into the [?]
- [x] #2 Reduced motion crossfade, hidden tab skips the intro, Esc skips and Esc on the card is Later, several pending play in turn, never repeats once acknowledged, replay saves nothing
- [x] #3 Data: one overlay per ladder row by default, group_reveals flag (default false) groups the three vault rows; both modes tested
- [x] #4 Miss event payload (item name, quality, footprint, ground position, hero position) additive and versioned, contract updated; older bot falls back to a fade-in at the hang spot
- [x] #5 Tests: fake-clock stub-DOM stages, Go payload tests, uishots stages at 1200 and 390 px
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
