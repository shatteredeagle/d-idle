---
id: TASK-1347
title: >-
  revealonce: the reveal intro animation plays at most once per reveal (client
  mark plus server intro_seen via ack kind seen)
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T05:58:00Z'
updated_date: '2026-11-30T06:30:00Z'
labels:
  - watch
  - bug
milestone: m-5
dependencies: []
priority: high
ordinal: 639000
card: "revealonce"
branch: agent/revealonce
lane: next
ship: on
evidence: go test ./internal/watch -run Reveal (stub-DOM remount/reload tests) and GET /api/reveals carries intro_seen
wireframe: n/a
owns:
  - "internal/unlock/"
  - "internal/watch/web/panels/video/"
  - "internal/watch/revealapi.go"
  - "internal/watch/revealapi_test.go"
  - "internal/watch/testdata/reveal_anim.mjs"
  - "docs/contracts/vault-tabs.md"
exclusive: []
result: "Reveal intro now plays at most once per reveal, not verified live (stub-DOM fake-clock tests only). Client mark in localStorage and a page-level played set (survives the SPA remount), server intro_seen via POST /api/reveals/ack kind seen (additive, never acknowledges, idempotent), card-only for a pending reveal whose intro was seen; Replay from the [?] records nothing; one overlay at a time. Contract vault-tabs updated. U: a bot older than this change reads kind seen as an ack (same binary serves the page, so no skew in practice). Build-specific: none."
contracts:
  - "vault-tabs"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Bug 2026-11-30: leaving Live and coming back replays the vault reveal animation. Done when the intro never repeats for a still pending reveal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The intro plays at most once per reveal: browser mark and server intro_seen (ack kind seen); remount, reload, other device, poll, restart show the card only
- [x] #2 Ack kind seen is idempotent, typed errors, never acknowledges; Show me/Later still ack; Replay from [?] records nothing; one overlay at a time
- [x] #3 Contract vault-tabs updated; tests green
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
