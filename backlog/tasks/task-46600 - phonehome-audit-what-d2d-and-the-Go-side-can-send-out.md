---
id: TASK-46600
title: 'phonehome: audit what d2d (Sentry) and the Go side can send out'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T12:00:00Z'
updated_date: '2026-12-10T12:00:00Z'
labels:
  - docs
  - probe
  - lane-ship
milestone: m-14
dependencies: []
priority: medium
ordinal: 460000
card: "phonehome"
branch: "agent/phonehome"
owns:
  - "docs/research/phone-home-audit-2026-12-10.md"
exclusive: []
contracts: []
result: "Engine: Sentry Native with Crashpad is compiled into d2d, but it starts only with --send-crash-reports plus a SENTRY_DSN env; no DSN is in the engine binary (strings), the bundle never passes the flag. Go: no automatic outbound request by default (update check is opt-in, the rest is click, opt-in or loopback). Three guards proposed (flag test, env scrub, empty launcher DSN). Read-only; nothing run live; component table and open questions in the doc."
verified: offline
evidence: "merged on origin/main, commit 33cd9ca0d (Merge agent/phonehome: Merge branch 'main' into phonehome); closed by the stale-claim sweep, nothing re-run"
controls: "free: read-only audit or log read, no measured run, nothing varied"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Docs-only audit of every outbound call of the engine and the Go side, for the offline-first friends beta.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Engine crash-reporting facts (flag, DSN source, data) with evidence tags
- [x] #2 Table of every Go outbound call with default and opt-out
- [x] #3 Recommendations with file and line
<!-- AC:END -->
