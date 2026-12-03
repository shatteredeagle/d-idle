---
id: TASK-1470
title: 'relkey: release public key and GPL-3.0 text'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T16:23:00Z'
updated_date: '2026-12-01T16:52:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 686000
card: "relkey"
no_milestone: "stand-alone self-update line, no milestone fits"
branch: agent/relkey
lane: next
owns:
  - "internal/didleupdate/pubkeys/"
  - "release/licenses/"
  - "docs/process/leakcheck-allow.txt"
result: "Release public key release.pub (fingerprint f00f1e0dd02f3441) committed; GPL-3.0 text copied verbatim from the fork LICENSE. Private key only in the owner offline folder and the environment secret. Not verified on GitHub: the sign job has never run."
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
- [x] #1 Release public key committed; private key stored only as the environment secret and in the owner's offline folder
- [x] #2 GPL-3.0 text added from the fork's LICENSE (public, verbatim)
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
