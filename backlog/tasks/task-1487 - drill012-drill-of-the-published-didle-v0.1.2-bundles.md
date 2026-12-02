---
id: TASK-1487
title: 'drill012: drill of the published didle-v0.1.2 bundles'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T05:28:00Z'
updated_date: '2026-12-02T05:51:00Z'
labels:
  - docs
  - drill
dependencies: []
priority: medium
ordinal: 695000
card: "drill012"
no_milestone: "one-off drill of a published release"
branch: agent/drill012
lane: next
owns:
  - "docs/probes/bundle-drill-0.1.2.md"
exclusive: []
result: "Drilled the published didle-v0.1.2 (signature, checksums, 13 licence files byte-equal; Linux and Windows launchers and d2d start and exit cleanly without game files). Two bugs found: VERSION first line breaks --update and --selftest-update (B1), bundled libSDL3 needs libsndio.so.7 (B2). Verified live on Windows PC (not a redist-free machine) and Linux worker."
evidence: "docs/probes/bundle-drill-0.1.2.md"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: prove the published rc bundles start. Done when: findings are in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Signature, checksums and licence bytes checked
- [x] #2 Linux and Windows bundles drilled, findings written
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
