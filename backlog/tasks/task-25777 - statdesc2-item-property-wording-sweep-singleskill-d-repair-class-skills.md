---
id: TASK-25777
title: 'statdesc2: item property wording sweep (singleskill, %d, repair, class skills)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T02:20:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - bot
  - bug
milestone: m-5
dependencies: []
priority: medium
ordinal: 25636000
card: "statdesc2"
branch: agent/statdesc2
lane: next
verified: U
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "internal/data"
exclusive: []
contracts: []
result: "StatLines no longer leaves a printf verb or doubled sign (All Resistances +3), words repair (11), class skills and tabs from charstats (the old code indexed the string table by class id: wrong class names), versus-type (22), reanimate (23), charges (24), single skill with its class (27, 28) and drops identical duplicate lines; real-install sweep test over every described stat (skips without the install). Not verified live; checked against the real string tables. By-time-of-day stats (17, 18) still show the fallback: no string for their tag."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner screenshots 2026-12-09: item_singleskill twice, All Resistances +%d +3, item_replenish_durability fallback.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 StatLines words every itemstatcost row with a description without a leftover printf verb, doubled sign or fallback (except by-time-of-day stats)
- [x] #2 The three reported lines read All Resistances +3, Repairs 1 durability in N seconds, +N to <Skill> (<Class> Only) once
<!-- AC:END -->
