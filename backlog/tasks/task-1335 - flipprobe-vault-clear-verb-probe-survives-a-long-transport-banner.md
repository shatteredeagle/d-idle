---
id: TASK-1335
title: 'flipprobe: vault-clear verb probe survives a long transport banner'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T01:03:00Z'
updated_date: '2026-11-30T01:22:00Z'
labels:
  - ops
  - bug
milestone: m-12
dependencies: []
priority: medium
ordinal: 631000
card: "flipprobe"
branch: agent/flipprobe
lane: next
ship: on
evidence: "tools/flip tests: banner-prefix probe finds the verb, old release still refused"
result: "Fixed: _x keeps the tail of stderr, probe_verb searches for the exact refusal text; tests python3 -I -m unittest discover (tools/flip). Dry-run proof on a sandbox in the report. Not verified live for a real flip."
owns:
  - "tools/flip/"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 probe_verb finds the refusal behind any banner length
- [x] #2 release without the verb is still refused (test)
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
