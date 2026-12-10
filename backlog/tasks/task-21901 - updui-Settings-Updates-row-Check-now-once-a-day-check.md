---
id: TASK-21901
title: 'updui: Settings Updates row, Check now, once-a-day check'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-08T18:29:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - watch
  - feature
dependencies: []
priority: medium
ordinal: 18208000
card: "updui"
no_milestone: "update path 2026-12-08 design, user decisions"
branch: agent/updcards
lane: next
verified: U
result: "Settings sheet Updates section (version, Check now, check-on-start switch off by default) over GET /api/update/settings and POST /api/update/setting; shared once-a-day stamp (data/update/auto_check.json) for the launcher line and the dashboard start check; manual check unlimited. Offline tests only (go, node DOM stub). NOT done: a row on the first-run Setup wizard; pagechecks.sh not run; not viewed in a browser."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/watch/update.go"
  - "internal/watch/update_test.go"
  - "internal/watch/web/settings.js"
  - "internal/watch/testdata/settings_test.cjs"
  - "internal/didleupdate/adapter.go"
  - "internal/didleupdate/adapter_test.go"
  - "internal/didleupdate/autocheck.go"
  - "internal/didleupdate/autocheck_test.go"
  - "cmd/didlebundle/update.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Settings sheet has an Updates section: version, Check now, check-on-start switch (off by default)
- [x] #2 at most one automatic check a day (shared stamp), manual check is not limited
<!-- AC:END -->
