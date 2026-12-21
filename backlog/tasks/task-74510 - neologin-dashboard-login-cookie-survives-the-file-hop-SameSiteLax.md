---
id: TASK-74510
title: 'neologin: dashboard login cookie survives the file:// hop (SameSite=Lax)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T02:11:00Z'
updated_date: '2026-12-15T22:37:00Z'
labels:
  - watch
  - bug
  - lane-api
milestone: m-19
dependencies: []
priority: medium
ordinal: 68803000
card: "neologin"
branch: agent/neologin
lane: next
verified: offline
evidence: "rebind_test.go, uiaddr_test.go; headless Chromium+Firefox repro in the card ; earlier: rebind_test.go, uiaddr_test.go; headless Chromium+Firefox repro in the card ; earlier: merged via queue #3285 (commit 7ac4e5c, 2026-12-15); not verified live"
owns:
  - "internal/watch/serve.go"
  - "internal/watch/rebind_test.go"
  - "cmd/didlebundle/uiaddr_test.go"
exclusive: []
contracts: []
result: "Root cause: SameSite=Strict d2dview cookie is not sent on the 303 hop after a cross-site (file) meta-refresh; reproduced headless Chromium+Firefox, fixed with Lax. Not verified in Safari or on a Mac. | Cleanup 2026-12-20 (bclean-verify7): cookie SameSite=Lax fix reproduced and fixed in headless Chromium and Firefox (the card's root-cause run); Safari and Mac not tested, ADR 0031 covers synthetic proof | Cleanup 2026-12-20 (bclean-verify7): cookie SameSite=Lax fix reproduced and fixed in headless Chromium and Firefox (the card's root-cause run); Safari and Mac not tested, ADR 0031 covers synthetic proof"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2dview cookie is SameSite=Lax so the login from the file:// page works
- [x] #2 offline tests: cookie attributes, cross-site login flow, token only in the login file on 3 platforms
<!-- AC:END -->
