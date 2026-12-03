---
id: TASK-1550
title: 'winsoak: Windows bundle 8h soak and drill on the test PC'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T05:24:00Z'
updated_date: '2026-12-03T13:39:00Z'
labels:
  - ops
  - drill
dependencies: []
priority: medium
ordinal: 711000
card: "winsoak"
no_milestone: "one-off drill record"
branch: agent/winsoak
lane: next
owns:
  - "docs/probes/"
exclusive: []
contracts: []
result: "Verified live on the test PC: published 0.1.3 Windows zip (hash matches SHA256SUMS and MANIFEST) ran 8 h 04 min with no crash, clvl 1 to 9, d2d restarted 54 times by design, clean stop saved the hero; autostart, status, stop, background, reused pid (F4 reproduces on main, not on 0.1.3) checked on a main-built bundle; open and no-redist only partly (U); 0.1.3 cannot self-update (code, no newer release to try). Record: docs/probes/bundle-windows-soak-2026-12-03.md. No code changed."
evidence: "docs/probes/bundle-windows-soak-2026-12-03.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Record in docs/probes/bundle-windows-soak-2026-12-03.md
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 8 hour soak of the published 0.1.3 Windows zip recorded
- [x] #2 autostart, status, stop, reused pid, open, no-redist items checked or noted
- [x] #3 0.1.3 self-update path checked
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
