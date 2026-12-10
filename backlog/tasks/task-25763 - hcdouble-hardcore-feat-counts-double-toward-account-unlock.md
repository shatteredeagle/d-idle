---
id: TASK-25763
title: 'hcdouble: hardcore feat counts double toward account unlock'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T21:04:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - bot
  - feature
milestone: m-22
dependencies: []
priority: medium
ordinal: 25629000
card: "hcdouble"
branch: agent/hcdouble
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/automation"
  - "data/unlocks"
  - "docs/automation-unlocks.md"
  - "internal/watch/web/automation.json"
  - "internal/watch/testdata/settings_test.cjs"
  - "cmd/d2bot"
  - "internal/apppreset"
  - "internal/effcfg"
  - "internal/watch/automationapi.go"
  - "internal/watch/automationapi_test.go"
  - "internal/watch/serve.go"
  - "internal/watch/settingsjs_test.go"
  - "internal/watch/web/settings.js"
  - "release/features.json"
  - "backlog/tasks/task-25757 - unlock-auto-equip-and-quest-auto-start-are-earned-unlocks-hero-and-account-scope.md"
result: "hardcore hero feat counts 2 (hardcore_weight in data), softcore 1; missing mode = softcore; options text says hardcore counts double. Offline tests only, not verified live."
wireframe: n/a
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hardcore hero feat counts hardcore_weight (2) toward N=3; softcore 1; missing mode is softcore
- [x] #2 Options progress text says hardcore counts double
<!-- AC:END -->
