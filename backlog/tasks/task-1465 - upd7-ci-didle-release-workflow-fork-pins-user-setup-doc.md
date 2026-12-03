---
id: TASK-1465
title: 'upd7-ci: didle-release workflow, fork pins, user setup doc'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:01:00Z'
updated_date: '2026-12-01T16:28:00Z'
labels:
  - ops
  - feature
dependencies: []
priority: medium
ordinal: 684000
card: "upd7ci"
no_milestone: "stand-alone self-update line slice 7, no milestone fits"
branch: agent/upd7ci
lane: next
owns:
  - ".github/workflows/didle-release.yml"
  - "release/"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
result: "Workflow didle-release.yml (build, sign behind environment didle-release, draft only, dry run, gated by DIDLE_RELEASE_ENABLED), release/fork-pins.json, release/didlesign (schema-2 signer, since d2sign refuses schema 2), docs/self-update-didle.md. Lint offline only; never run on GitHub, not verified live."
evidence: "go test ./release/...; yaml.safe_load and bash -n on every run block"
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: slice 7 of docs/design/standalone-selfupdate-2026-12-01.md. Done when: the workflow, pins and the user steps exist and lint offline.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Workflow lints offline and is inert until DIDLE_RELEASE_ENABLED=true
- [x] #2 Signing is a separate job behind environment didle-release; draft release only
- [x] #3 release/fork-pins.json and docs/self-update-didle.md written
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
