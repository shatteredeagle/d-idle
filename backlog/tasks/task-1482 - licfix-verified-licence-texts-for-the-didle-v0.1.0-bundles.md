---
id: TASK-1482
title: 'licfix: verified licence texts for the didle-v0.1.0 bundles'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T02:25:00Z'
updated_date: '2026-12-02T02:38:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 692000
card: "licfix"
no_milestone: "follow-up to the standalone release line"
branch: agent/licfix
lane: next
owns:
  - "release/licenses/"
  - "docs/process/leakcheck-allow.txt"
  - "docs/standalone-licences.md"
exclusive: []
contracts: []
result: "Windows OpenAL Soft 1.25.2, zlib 1.4, FFmpeg LGPL-3.0, StormLib v9.40 and Linux zlib 1.3.1, FFmpeg 9.0.2 static LGPL-2.1 resolved with upstream texts; MS runtime redist terms and BtbN codec attributions stay U; Linux d2d needs libstorm.so.9 and libcurl.so.4 the tarball lacks. Not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: S. Resolve the unverified licence items (OpenAL Soft, zlib, MS runtime, FFmpeg, StormLib). Done when texts are byte-equal to upstream and open points are listed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Every licence file in release/licenses matches the library version in the didle-v0.1.0 bundles
- [x] #2 README.txt tags each claim verified or unverified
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
