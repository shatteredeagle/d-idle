---
id: TASK-1346
title: 'vaultart: vault grid shows item art and names, never the 3-letter code'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-30T05:57:00Z'
labels:
  - watch
  - bug
  - lane-api
milestone: m-5
dependencies: []
priority: medium
ordinal: 639000
card: "vaultart"
branch: agent/vaultart
lane: next
ship: on
evidence: GET /api/vault places carry name and art; Go tests TestVaultViewResolvesFromCode and TestVaultTabsUIJS
wireframe: n/a
result: "Cause: the tab grid drew every place the filter or search left out of the list as a dim cell labelled with the raw item code (Filters (1) hid all but one item). Places now carry name, art and tint from the server, the dim cell draws the icon (object-fit contain over its w x h span) or the name, a record stored without a name gets its base type name, and no code label path remains. Unit and stub-DOM tests only, not verified on the phone. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Look at the Vault tab on the phone (390 px) with art on every item."
owns:
  - "internal/watch/"
  - "cmd/d2bot/vaultart_test.go"
  - "tools/uishots/"
exclusive: []
contracts: []
partial: true
partial_reason: "merged on origin/main (3a5dde66d Merge agent/vaultart: vaultart: gofmt); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #4 Look at the Vault tab on the phone (390 px) with art on every item; #6 Live-check status stated: verified live (how), or verify: live set"
merge_hash: "3a5dde66d"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Phone screenshot: dimmed tab-grid places (items the filter left out) drew the raw base code. Done when every cell shows icon or name.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A place the filter or search dims draws the item icon and name from the server, never its code
- [x] #2 GET /api/vault carries name, art, w, h and tint for recorded items from the item code (base, unique, set, ethereal), Paladin and Sorceress tests
- [x] #3 Art 404 or failed load keeps the name; no code label path remains; stub-DOM and uishots tabs-art fixture tests pass
- [ ] #4 Look at the Vault tab on the phone (390 px) with art on every item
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
