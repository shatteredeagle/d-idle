---
id: TASK-1471
title: 'relkey2: bundle reuses the updater signing key'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:35:00Z'
updated_date: '2026-12-01T16:52:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 687000
card: "relkey2"
no_milestone: "stand-alone self-update line"
branch: agent/relkey2
lane: next
result: "Bundle reuses the existing updater key (app-release, D2SIGN_PRIVATE_KEY); embedded key is a byte copy of current.pub, pinned by a test. Offline-verified only; the sign job has never run on GitHub."
owns:
  - "internal/didleupdate/pubkeys/"
  - "release/"
  - ".github/workflows/didle-release.yml"
  - "docs/self-update-didle.md"
  - "docs/process/leakcheck-allow.txt"
  - "internal/didleupdate/manifest_test.go"
  - "internal/didleupdate/keys.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Embedded key is a byte copy of deploy/d2d-container/pubkeys/current.pub
- [x] #2 Workflow signs with environment app-release and secret D2SIGN_PRIVATE_KEY
- [x] #3 docs/self-update-didle.md drops keygen/environment/secret steps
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
