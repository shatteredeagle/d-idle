---
id: TASK-1462
title: 'upd1-manifest: schema-2 didle update manifest and verify'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T15:34:00Z'
updated_date: '2026-12-01T15:52:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-ship
dependencies: []
priority: medium
ordinal: 683000
card: "upd1-manifest"
no_milestone: "slice 1 of the standalone self-update design"
branch: agent/upd1manifest
owns:
  - "internal/didleupdate/"
  - "cmd/didlemanifest/"
exclusive: []
contracts: []
result: "internal/didleupdate (schema-2 manifest, strict parse, asset pick, Admit floors, embedded pubkeys with ReplaceKeys, Verify) and cmd/didlemanifest (build, summary); offline tests pass; no real key shipped; not verified live. [bclean-verify2 2026-12-20] Verified live: manifest schema 2, strict parse, Admit floors and Verify ran on a real signed 0.1.6 manifest in the real drill (verified live, macOS M4, owner-pasted output)."
evidence: "docs/probes/update-drill-real-2026-12-11-macos.md (GATE G5 MET: a real 0.1.5 client updated to 0.1.6 and rolled back, data rule holds, 12 checks PASS)"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Slice 1 of docs/design/standalone-selfupdate-2026-12-01.md section 13. Done when tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Schema-2 manifest strict parse, validate, asset pick, floors, Verify, tests pass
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

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
