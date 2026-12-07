---
id: TASK-2464
title: 'levelfresh2: ttl for the fresh-to-clvl runs'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-06T06:10:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 2444000
card: "levelfresh2"
no_milestone: "follow-up of levelfresh"
branch: agent/levelfresh2
lane: next
verified: U
owns:
  - "tools/provingground/levelfresh.sh"
exclusive: []
contracts: []
result: "levelfresh.sh passes --ttl 28800 (env LEVELFRESH_TTL); not run live: the first live run (1900 Sorceress on) was cut by the 7200 s default at clvl 17 after 1296 game minutes."
evidence: "merged to origin/main in 7d20a9701 (agent/levelfresh2); tools/provingground/levelfresh.sh"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 levelfresh.sh passes --ttl 28800 (a 7200 s default cut the first run at clvl 17)
<!-- AC:END -->
