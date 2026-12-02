---
id: TASK-1502
title: 'drill013: drill of the draft didle-v0.1.3 bundles'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T13:06:00Z'
updated_date: '2026-12-02T13:16:00Z'
labels:
  - docs
  - drill
dependencies: []
priority: medium
ordinal: 699000
card: "drill013"
no_milestone: "one-off drill of a draft release"
branch: agent/drill013
lane: next
owns:
  - "docs/probes/"
exclusive: []
contracts: []
result: "Drilled the draft didle-v0.1.3: signature, checksums, 13 licence files byte-equal; B1 (VERSION) and B2 (libsndio) fixed, d2d --help runs without stubs on Linux; Linux floor is glibc 2.38 / GLIBCXX 3.4.32; Windows bundle ok but the PC still has the system-wide VC redist. Verified live on the worker host and the Windows PC; no bundle bug found."
evidence: "docs/probes/bundle-drill-0.1.3.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: confirm the 0.1.2 findings are fixed before publishing 0.1.3. Done when: findings are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Signature, checksums and licence bytes checked
- [x] #2 Linux and Windows bundles drilled, B1 and B2 fixes confirmed
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
