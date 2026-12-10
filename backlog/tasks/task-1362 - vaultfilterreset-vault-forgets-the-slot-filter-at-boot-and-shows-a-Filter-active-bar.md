---
id: TASK-1362
title: >-
  vaultfilterreset: vault forgets the slot filter at boot and shows a Filter
  active bar
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:56:00Z'
updated_date: '2026-11-30T14:49:00Z'
labels:
  - watch
  - bug
milestone: m-5
dependencies: []
priority: medium
ordinal: 643000
card: "vaultfilterreset"
branch: agent/vaultfilterreset
result: "vt-slot no longer restored at boot (reset to All every load); Filter active bar (44 px, clears all) when Filters count > 0; go test -p 1 ./internal/watch ok incl. new stub-DOM checks in vault_tabs.mjs; 390 px before/after shots in the status wireframes dir; not verified on the phone"
evidence: "internal/watch/testdata/vault_tabs.mjs filter-bar block; wireframe n/a (small bar)"
wireframe: n/a
lane: next
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.json"
  - "internal/watch/web/vault.css"
  - "internal/watch/testdata/vault_tabs.mjs"
  - "internal/watch/testdata/vault_reveal.mjs"
exclusive: []
contracts: []
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

User decision 2026-11-30 (Reset).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A stored vt-slot is no longer restored at boot (reset to All on every load)
- [x] #2 A Filter active bar (44 px, 390 px wide) shows whenever Filters count > 0 and clears all filters on tap
- [x] #3 Stub-DOM test in vault_tabs.mjs; before/after screenshots at 390 px (wireframe n/a: small bar)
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
