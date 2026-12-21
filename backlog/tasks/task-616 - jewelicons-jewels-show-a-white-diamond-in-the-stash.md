---
id: TASK-616
title: 'jewelicons: jewels show a white diamond in the stash'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-17T14:36:00Z'
updated_date: '2026-11-27T02:02:00Z'
labels:
  - watch
  - bug
  - lane-api
milestone: m-20
dependencies: []
priority: medium
ordinal: 310000
card: "jewelicons"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/watch/web/inventory.js"
  - "internal/watch/web/components.css"
  - "internal/status/inventory.go"
  - "cmd/d2bot/display.go"
  - "tools/uishots/fixtures_phone.go"
  - "docs/inventory-ui.md"
  - "internal/watch/web/inventory-canvas.css"
  - "internal/data/invfile_real_test.go"
  - "cmd/d2bot/itemart_test.go"
  - "tools/uishots/fit_char_test.go"
result: "Cause (S, no install on the build hosts): the icon was already picked by base class; the game jewel art is untinted grey-white, so all jewels looked alike. Fix: status.Item.kind, jewel cells tinted by quality, type-letter fallback for items with no icon, console debug log once per code, fixture, TestRealIconAudit (not run: no install). Pictures viewed on the worker host, not live. closecards3 Remaining (live): #4 need the live game, a browser or a worker-host run; not verified here. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: Pictures viewed at 1366x768 and 412x780, dark and light. Backlog cleanup 2026-12-20 (bclean-verify1): closed Done. Box 4 (pictures viewed at two widths) dismissed by ADR 0031 point 1."
exclusive: []
contracts: []
verified: offline
evidence: "go test ./internal/watch (item kind, jewel tint, type-letter fallback; card result); pictures viewed at two sizes is a look dismissed by ADR 0031 point 1 (synthetic proof replaces a user look) Re-run 2026-12-20 on the builder at bd986c0417: go test -p 1 ./internal/watch/... ./internal/unlock/... ./internal/access/... ./internal/store/... ./internal/merc/... ./internal/invdesk/... all ok (V)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause found and stated
- [x] #2 Jewels tinted by quality, missing icons show a type glyph, logged once in debug
- [x] #3 Audit of item codes against the icon set listed in docs
- [ ] #4 Pictures viewed at 1366x768 and 412x780, dark and light
<!-- AC:END -->
