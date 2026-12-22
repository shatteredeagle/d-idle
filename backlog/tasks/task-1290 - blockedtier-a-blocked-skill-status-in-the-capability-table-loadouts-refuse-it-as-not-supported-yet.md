---
id: TASK-1290
title: >-
  blockedtier: a blocked skill status in the capability table; loadouts refuse
  it as not supported yet
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T18:44:00Z'
updated_date: '2026-11-29T20:09:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-6
dependencies:
  - TASK-1289
priority: medium
ordinal: 595000
card: "blockedtier"
branch: agent/breakerdrop
lane: next
ship: on
evidence: PUT /api/loadout with a blocked skill returns code skill_blocked 'not supported yet'; go test ./internal/loadout ./internal/delivery ./internal/combat
owns:
  - "data/capabilities/"
  - "internal/delivery/"
  - "internal/loadout/"
  - "internal/combat/"
  - "internal/watch/"
  - "cmd/d2bot/"
  - "tools/capgen/"
  - "internal/agency/"
  - "docs/loadout.md"
exclusive: []
contracts: []
result: "blocked + blocked_reason in capabilities.json (loader refuses one without the other), seeded Lightning, Chain Lightning (d2d deviation), Charge (driver none, RED in the Paladin proof); own lists refused with skill_blocked '<skill>: not supported yet', editor and tray greyed as unsupported; followed lists, profile lists drop it silently, move rows refuse it (MoveBlocked), Playable no. Tests (Sorceress and Paladin): go test -short ./internal/delivery ./internal/loadout ./internal/combat -run Blocked, ./cmd/d2bot TestLoadoutDeskBlocked; tools/ci/check.sh, d2scenario smoke, whole repo on the worker host. Build-specific data lives in capabilities.json. Not verified live."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-29 (with breakerdrop): ensure skills work by proof per class/build and block known-broken skills instead of skipping them automatically at run time. Done when the boxes are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 capabilities.json rows may carry blocked: true with a required blocked_reason; seeded Lightning, Chain Lightning, Charge (no merely-unproven skill blocked)
- [x] #2 loadout validation refuses a blocked skill with the plain text 'not supported yet'; the editor shows it greyed with that text
- [x] #3 example and profile lists skip blocked skills silently, like the avoid lists
- [x] #4 tests per rule on two classes (Sorceress, Paladin)
- [x] #5 docs/loadout.md section 'Blocked skills': how a skill becomes blocked and unblocked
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
