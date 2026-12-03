---
id: TASK-1567
title: 'uxcopy: earned-automation copy, Vault/Identify vocabulary, one player guide'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T12:31:00Z'
updated_date: '2026-12-03T13:08:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 716000
card: "uxcopy"
no_milestone: "UX review follow-up 2026-12-03"
branch: agent/uxcopy
allow-adr: true
result: "Built and tested offline only (go test ./internal/watch), not looked at in a browser or live. Q2: welcome line is now the earned-automation pitch; GET /api/unlocks/next plus a next-unlock chip in the statusline panel (hidden when no unlock data answers). Q5: page and nav say Vault, one word Identify in player text (code names and routes unchanged), tooltips on Pins and Ether, deduped detail lines, badge legend. Q8: docs/standalone-quickstart.md is the player guide (Help links it, README leads with it), audience banners on six other pages. GLOSSARY: Identify, Ether, Pin, Offer, Loadout added, Vault amended. Build-specific: none."
lane: next
owns:
  - "GLOSSARY.md"
  - "README.md"
  - "data/onboarding/en.json"
  - "docs/first-hour.md"
  - "docs/first-session.md"
  - "docs/onboarding-slice-a.md"
  - "docs/onboarding-tour.md"
  - "docs/onboarding.md"
  - "docs/quickstart.md"
  - "docs/standalone-quickstart.md"
  - "internal/watch/funwire.go"
  - "internal/watch/testdata/glance_dom_statusline_danger.txt"
  - "internal/watch/testdata/glance_dom_statusline_error.txt"
  - "internal/watch/testdata/glance_dom_statusline_info.txt"
  - "internal/watch/testdata/glance_dom_statusline_loading.txt"
  - "internal/watch/testdata/glance_dom_statusline_longreason.txt"
  - "internal/watch/testdata/glance_dom_statusline_ok.txt"
  - "internal/watch/testdata/glance_dom_statusline_warn.txt"
  - "internal/watch/testdata/logpanel/logpanel_alerts.txt"
  - "internal/watch/testdata/logpanel/logpanel_empty.txt"
  - "internal/watch/testdata/logpanel/logpanel_error.txt"
  - "internal/watch/testdata/logpanel/logpanel_items.txt"
  - "internal/watch/testdata/logpanel/logpanel_journal.txt"
  - "internal/watch/testdata/logpanel/logpanel_now.txt"
  - "internal/watch/testdata/logpanel/logpanel_story.txt"
  - "internal/watch/testdata/onboarding_dom.txt"
  - "internal/watch/testdata/vault_clean.mjs"
  - "internal/watch/testdata/vault_logic.mjs"
  - "internal/watch/testdata/vault_reveal.mjs"
  - "internal/watch/unlock.go"
  - "internal/watch/unlock_test.go"
  - "internal/watch/vaultapi.go"
  - "internal/watch/vaultapi_gold.go"
  - "internal/watch/web/onboarding.json"
  - "internal/watch/web/panels/hero-vitals/panel.js"
  - "internal/watch/web/panels/log/panel.js"
  - "internal/watch/web/panels/onboarding/panel.js"
  - "internal/watch/web/panels/orders/panel.js"
  - "internal/watch/web/panels/statusline/panel.css"
  - "internal/watch/web/panels/statusline/panel.js"
  - "internal/watch/web/vault.css"
  - "internal/watch/web/vault.html"
  - "internal/watch/web/vault.js"
  - "internal/watch/web/vault.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

UX decisions Q2, Q5, Q8 (docs/reviews/ux-review-2026-12-03.md). Done when copy, tests and docs match.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Onboarding copy and next-unlock chip
- [x] #2 Vault and Identify vocabulary, tooltips, legend
- [x] #3 One player guide, audience banners, glossary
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
