---
id: TASK-1498
title: 'rc1d: re-cut the d.idle release candidate as 0.1.3'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T11:39:00Z'
updated_date: '2026-12-02T12:59:00Z'
labels:
  - container
  - chore
milestone: m-12
dependencies: []
priority: medium
ordinal: 697000
card: "rc1d"
branch: agent/rc1d
lane: next
owns:
  - "release/"
  - "docs/self-update-didle.md"
  - "docs/standalone-licences.md"
exclusive: []
contracts: []
result: "Re-cut as 0.1.3 (seq 4, rc, min_updatable_from 0.1.0) pinned to fork tag-push run 46873038160 (cbd04ef7, didle-line-20261203). V readelf on d2d-Linux: libSDL3 3.4.16 NEEDs only libm and libc, so linux_abi.system_libs cut to six libs; libs list unchanged. SDL3.txt byte-equal to release-3.4.16. 0.1.2 installs cannot self-update (old VERSION reader), documented. Not verified live (release workflow not run)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release pins and release.json re-cut as 0.1.3 against the fork tag-push run 46873038160
- [x] #2 Linux ABI allow-list checked against the fork artifact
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
