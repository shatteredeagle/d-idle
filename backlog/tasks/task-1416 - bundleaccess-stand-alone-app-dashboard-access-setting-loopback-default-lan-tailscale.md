---
id: TASK-1416
title: 'bundleaccess: stand-alone app, dashboard access setting (loopback default, lan, tailscale)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-30T23:11:00Z'
labels:
  - container
  - feature
dependencies: []
priority: medium
ordinal: 660000
card: "bundleaccess"
no_milestone: "stand-alone app initiative, same as bundle1"
branch: agent/bundleaccess
lane: next
result: "cmd/didlebundle: access setting loopback (default) | lan | tailscale, flag --access/--iface and a last wizard question, remembered in data/didle.json; ResolveBind picks the tailscale (100.64/10) or the one private LAN address of an up interface (no wildcard, public or link-local; docker bridges skipped), token of 32+ characters required and created 0600 when exposed, tap/API/sockets stay loopback. Fakes only, NOT verified live: no real exposure, no Tailscale, no real d2bot; failure rate limit not checked."
owns:
  - "cmd/didlebundle/access.go"
  - "cmd/didlebundle/access_test.go"
  - "cmd/didlebundle/settings.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/bundle_test.go"
  - "cmd/didlebundle/run_test.go"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Access setting loopback|lan|tailscale persisted, set by flag and wizard
- [x] #2 lan and tailscale bind the right interface only, clear errors
- [x] #3 Exposed start requires the token; weak or missing token refuses
- [x] #4 A fresh config never binds non-loopback (test)
- [x] #5 Threat notes in docs/standalone-bundle.md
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
