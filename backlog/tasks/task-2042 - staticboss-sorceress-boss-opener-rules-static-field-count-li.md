---
id: TASK-2042
title: >-
  staticboss: Sorceress boss opener rules (Static Field count, life stop, range,
  step back lane) as profile fields
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-07T21:46:00Z'
labels:
  - bot
  - research
dependencies: []
priority: medium
ordinal: 802042
card: "staticboss"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/sorcopener
verified: U
result: "Opener parameters (casts, stop life percent per difficulty, range) are data rows in classdata/staticboss.json (class, build, boss; absent = today knobs), tests incl. unknown class error and a Paladin row not touching the Sorceress. Arena A/B on the M4 (writes after start 0): kills arm A / arm B clvl 14 5 of 7 / 6 of 8, clvl 16 6 of 8 / 7 of 8, clvl 18 7 of 7 / 7 of 8, clvl 12 arm A 0 of 7; no difference shown, her life after the opener stays near half (Andariel lightning resist 50 halves the field). Not run: arm B clvl 12, A/A cell, 3 void reruns (Mac lab full). Ships with no rows (off). Gate row stays 18. Step-back lane not adopted. Verified live: arena only, CHEATED setup, direction evidence."
owns:
  - "internal/combat/classdata/staticboss.json"
  - "internal/combat/staticboss.go"
  - "internal/combat/staticboss_test.go"
  - "internal/combat/fight.go"
  - "docs/probes/sorc-static-opener-2026-12-05.md"
  - "docs/research/staticboss-ab-2026-12-05.md"
  - "data/seeds/heldout.json"
exclusive: []
contracts: []
evidence: "merged to origin/main in 929886289 (agent/sorcopener); internal/combat/staticboss_test.go; docs/research/staticboss-ab-2026-12-05.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo opens Andariel, Duriel and Mephisto with Static Field (8 casts in Normal, stop at 40% boss life in Normal and Nightmare, 70% in Hell, range 4) and steps back along three fixed tiles; its Sorceress takes Andariel at clvl 12 to 13, our gate is 18 (prior art doc 3.2 and 4). Done when: an arena A/B (default and Fire Ball Sorceress, held-out seeds) compares combat.staticCasts 4 against 8 and the stop line 40 against the current floors, and the data file holds the winner as profile fields; no class check in Go.
Consumer: staticboss itself (the data file it writes is read by the bot).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Arena A/B record with writes after start 0 and CHEATED tags where the kit is set up
- [x] #2 staticboss.json fields with today's value as default
- [x] #3 Second build or class passes the same test; an unknown class returns an error naming it
<!-- AC:END -->
