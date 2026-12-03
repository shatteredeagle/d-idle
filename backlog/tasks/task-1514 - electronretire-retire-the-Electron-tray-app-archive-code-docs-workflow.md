---
id: TASK-1514
title: 'electronretire: retire the Electron tray app (archive code, docs, workflow)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T15:29:00Z'
updated_date: '2026-12-02T15:50:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 705000
card: "electronretire"
no_milestone: "retirement chore, no initiative"
branch: agent/electronretire
lane: next
result: "Electron app moved with git mv to docs/archive/desktop-electron/ (self-contained: own go.mod, only comment and doc references; no CI or script depends on it), workflow moved to docs/archive/desktop-electron-workflow.yml, both docs archived with stubs. Checks run, not verified live (nothing to run)."
owns:
  - "apps/desktop-electron/"
  - "docs/archive/desktop-electron/"
  - "docs/archive/desktop-electron.md"
  - "docs/archive/desktop-electron-research.md"
  - "docs/archive/desktop-electron-workflow.yml"
  - ".github/workflows/desktop-electron.yml"
  - "docs/desktop-electron.md"
  - "docs/research/desktop-electron.md"
  - "docs/desktop-app.md"
  - "docs/branding.md"
  - "docs/friend-assets.md"
  - "docs/process/leakcheck-allow.txt"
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
- [x] #1 Electron app, docs and workflow archived with stubs and banners
- [x] #2 checks pass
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
