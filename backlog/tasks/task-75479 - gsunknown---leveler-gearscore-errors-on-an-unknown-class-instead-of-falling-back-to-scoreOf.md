---
id: TASK-75479
title: "gsunknown: leveler gearscore errors on an unknown class instead of falling back to scoreOf"
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T01:52:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 69264000
card: "gsunknown"
branch: agent/board-1222d
partial: true
partial_reason: "card only, work not started; stays open after the board batch merges"
result: 'not started: card only'
lane: next
verified: U
owns:
  - "internal/leveler/gearscore.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: internal/leveler/gearscore.go (about line 67) logs a warning and falls back to scoreOf when the gearscore package rejects a class; AGENTS.md Build flexibility says never fall back silently for an unknown class, return an error that names it. Note: the audit called this lane hero, lanes.tsv puts internal/leveler/ in lane bot. Done when: the unknown class path returns an error naming the class and a test covers it. Size S.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 An unknown class makes the leveler gear score path return an error naming the class, no scoreOf fallback
- [ ] #2 Test for the unknown class and one known class other than the Sorceress
<!-- AC:END -->
