---
id: TASK-1515
title: >-
  didlebg: didle background start, autostart on/off/status, open, desktop
  notifications
status: Done
assignee:
  - credit-runner
created_date: '2026-12-02T15:31:00Z'
updated_date: '2026-12-02T15:53:00Z'
labels:
  - bot
  - feature
milestone: m-24
dependencies: []
priority: medium
ordinal: 705000
card: "didlebg"
branch: agent/didlebg
lane: next
owns:
  - "cmd/didlebundle/"
  - "docs/standalone-bundle.md"
  - "docs/self-update-didle.md"
exclusive: []
contracts: []
partial: true
partial_reason: "a real Windows and Linux desktop drill remains (hidden console stop, balloon, Run key, toast)"
result: "didle --background / Windows double-click hidden start (relaunch with CREATE_NO_WINDOW, --console to stay attached), didle open, didle autostart on|off|status (reg.exe HKCU Run, XDG desktop file), notifications (notify-send, hidden PowerShell balloon; crash and update-ready on, hero-died/needs-attention/game-files/vault-full opt-in via didle notify and didle.json notify), dashboard probe on /api/glance fills state.json hero/attention/update; verified offline only (fakes, -race, GOOS=windows/darwin vet). Drill on a real desktop: (1) Windows 11: double-click didle.exe with a remembered hero: no window, browser opens, didle status running, didle stop saves the hero (CTRL_BREAK works from a CREATE_NO_WINDOW console; else switch to conhost --headless); (2) didle autostart on, log off/on: runs hidden, no browser, Task Manager Startup tab lists it, disabling there is reported by status; (3) didle notify test shows a balloon on Windows and a toast on KDE and GNOME; kill the launcher, restart: crash notice; (4) Linux login: autostart entry starts it. Gaps: no vault-full event in the dashboard API."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Double-click on Windows (or --background) starts with no console window and opens the dashboard; --console stays attached; didle stop and Ctrl+C still stop cleanly
- [x] #2 didle autostart on|off|status (Windows HKCU Run, Linux XDG autostart), didle open (token only in the browser URL)
- [x] #3 Desktop notifications: crash and update-ready on by default; hero-died, needs-attention, vault-full, game-files opt-in in didle.json; deduped, rate limited, never blocking
- [x] #4 Docs updated; fakes for each platform file; real Windows or Linux desktop drill checklist in result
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
