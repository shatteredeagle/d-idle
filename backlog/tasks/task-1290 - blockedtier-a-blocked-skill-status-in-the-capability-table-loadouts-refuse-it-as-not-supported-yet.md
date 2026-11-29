---
id: TASK-1290
title: 'blockedtier: a blocked skill status in the capability table; loadouts refuse it as not supported yet'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T18:44:00Z'
labels:
  - bot
  - feature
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

User decision 2026-11-29 (with breakerdrop): ensure skills work by proof per class/build and block known-broken skills instead of skipping them automatically at run time. Done when the boxes are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 capabilities.json rows may carry blocked: true with a required blocked_reason; seeded Lightning, Chain Lightning, Charge (no merely-unproven skill blocked)
- [ ] #2 loadout validation refuses a blocked skill with the plain text 'not supported yet'; the editor shows it greyed with that text
- [ ] #3 example and profile lists skip blocked skills silently, like the avoid lists
- [ ] #4 tests per rule on two classes (Sorceress, Paladin)
- [ ] #5 docs/loadout.md section 'Blocked skills': how a skill becomes blocked and unblocked
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
