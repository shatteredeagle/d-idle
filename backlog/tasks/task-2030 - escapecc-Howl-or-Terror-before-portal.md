---
id: TASK-2030
title: >-
  escapecc: Howl or Terror before the town portal for the two classes that own
  them
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
updated_date: '2026-12-07T21:39:00Z'
labels:
  - bot
  - feature
milestone: m-21
dependencies: []
priority: medium
ordinal: 2030000
card: "escapecc"
branch: agent/kolbotlane2
lane: later
evidence: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md
verified: U
result: "escapeCC profile rows (Howl on the four Barbarian profiles, Terror on the five Necromancer ones) cast once at the nearest non-boss hostile before the portal of a crowd abandon (crowd.go); inert without the skill, mana or with a boss nearest; two-class tests pass. Offline only (U live)."
owns:
  - "internal/combat/escapecc.go"
  - "internal/combat/escapecc_test.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/crowd.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
SoloPlay casts Howl or Terror before its town trip unless a boss class is nearest (Workers/TownChicken.js:379-381); we cast nothing before leaving. Done when: a profile row for Barbarian and Necromancer exists and a Fake test casts it once before the portal and never on a boss.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fake test, two classes, boss and non boss nearest unit
- [x] #2 data in the class profile, not a skill id in Go
<!-- AC:END -->
