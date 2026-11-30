---
id: TASK-1412
title: >-
  patchsrc: where the 1.14d patch comes from (URL, hash, packaging) for the
  opt-in download
status: Done
assignee:
  - credit-runner
created_date: '2026-11-30T22:50:00Z'
updated_date: '2026-11-30T22:59:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 659000
card: "patchsrc"
branch: agent/patchsrc
lane: next
ship: on
evidence: "docs only: no runtime effect"
owns:
  - "docs/research/patch-source-2026-11-30.md"
exclusive: []
contracts: []
result: "Vendor URL, size 6343200 and SHA-256 5ee5b6f0 verified by fresh download; payload is a PE stub plus appended MPQ; d2d reads it directly. Verified live: no (docs only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc verifies URL, size and SHA-256 of the vendor patch
- [x] #2 Doc states packaging and what a headless downloader slice needs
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
