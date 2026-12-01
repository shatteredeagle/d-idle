---
id: TASK-1443
title: 'winfix: Windows hero save on stop, token ACL, dir fsync'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-01T05:51:00Z'
updated_date: '2026-12-01T06:15:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 674000
card: "winfix"
no_milestone: "follow-up of the windrill drill"
branch: agent/winfix
lane: next
owns:
  - "cmd/didlebundle/"
  - "cmd/d2dview/"
  - "internal/store/"
  - "internal/d2denv/"
  - "docs/standalone-windows.md"
result: "Root cause: a console-wide Break (Ctrl+Break, scripts) ended the tap and the engine before the bot saved, so the dial of d2d.sock.ctl was refused; plain Ctrl+C was never affected. Fixed: tap and engine run with no console, the tap drops Ctrl events and is killed by the launcher after the bot. Also: no directory fsync on Windows, watch.token and data folder get a protected owner-only ACL by SID (icacls failed because USERDOMAIN is WORKGROUP over ssh), the real LODPatch download passed. Verified on a real Windows 11 PC (old build reproduced the refusal and no save, new build saved on Break and on Ctrl+C); tests: go test -p 1 ./cmd/didlebundle ./cmd/d2dview ./internal/store ./internal/d2denv, GOOS=windows go vet. Not re-drilled: Task Scheduler launch, console close, wizard, 20 minute run."
evidence: "docs/standalone-windows.md section 7"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Windows bugs from docs/probes/bundle-windows-drill-2026-12-01.md. Done when the stop saves the hero on Windows.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Root cause of the missing hero save on Windows found and fixed
- [x] #2 Directory fsync is a no-op on Windows
- [x] #3 watch.token ACL has no inherited entries
- [x] #4 --check needs no hero name confirmed in docs
- [x] #5 Re-drilled on a real Windows PC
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
