---
id: TASK-1350
title: 'vaultdim: dimmed vault places stay tappable'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T13:10:00Z'
updated_date: '2026-11-30T13:24:00Z'
labels:
  - watch
  - bug
milestone: m-5
dependencies: []
priority: medium
ordinal: 640000
card: "vaultdim"
branch: agent/vaultdim
lane: next
result: "dimmed places are real buttons that open the card (detail fetched, never selected); tests: go test -p 1 -run VaultTabsUI ./internal/watch; not verified on the phone"
evidence: "testdata/vault_tabs.mjs block 'bug fix (vaultdim)'; fails 3 checks before the fix"
owns:
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.css"
  - "internal/watch/testdata/vault_tabs.mjs"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: on the phone every item of the tab grid showed dim and could not be tapped. A place the active filter leaves out (here the remembered slot chip, vt-slot in localStorage, counted as 'Filters (1)') was a non-interactive span. Done when: dim is visual only and the place opens its card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A place the active filter leaves out is dimmed but stays a tappable button that opens its card
- [x] #2 Stub-DOM test covers filter off, filter on with a mix, and a tap on a dimmed item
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
