---
id: TASK-25767
title: 'tunefix: saved tuning.json layers over the app preset instead of replacing it'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T22:39:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
milestone: m-21
dependencies: []
priority: medium
ordinal: 25631000
card: "tunefix"
branch: agent/tunefix
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/bot/tuner.go"
  - "internal/bot/tuner_test.go"
  - "internal/bot/tuner_charsel_test.go"
  - "internal/effcfg"
  - "cmd/effcfg"
  - "docs/tuning-saved-file.md"
exclusive: []
result: "Saved tuning.json (instance and per-character) layers over the preset; explicit saved 0 wins; reset returns to the preset; effcfg --state; startup log line. Offline tests only, not verified live."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A saved tuning.json no longer drops preset knobs; explicit saved values win; reset falls back to the preset
- [x] #2 effcfg --state DIR shows saved keys as source dashboard
- [x] #3 Startup log line names saved keys that change a preset knob
<!-- AC:END -->
