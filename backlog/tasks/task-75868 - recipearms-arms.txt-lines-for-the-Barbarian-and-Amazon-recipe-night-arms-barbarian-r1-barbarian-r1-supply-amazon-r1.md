---
id: TASK-75868
title: 'recipearms: arms.txt lines for the Barbarian and Amazon recipe-night arms (barbarian-r1, barbarian-r1-supply, amazon-r1)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T04:10:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69400000
card: "recipearms"
no_milestone: "lab cards of the first recipe night"
branch: agent/lab-cards-2026-12-26
lane: next
verified: U
owns:
  - "tools/provingground/arms.txt"
exclusive: []
contracts: []
result: "merged, not verified live: three arm lines in tools/provingground/arms.txt; recipecheck on the first recipe night file is ok (0 refusals), knobs3way.sh check ok (12 arms, 0 violations)"
evidence: "python3 -I tools/provingground/recipecheck.py check <night recipe> --arms tools/provingground/arms.txt: ok (0 refusal(s)); bash tools/provingground/knobs3way.sh check: 12 arm(s), 0 violation(s); python3 -I tools/provingground/recipecheck_test.py: 12 tests OK"
controls: "free: declaration lines only, nothing measured here; the dark knob town.classSupply is controlled by arm barbarian-r1 in the recipe"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by the recipecheck dry-run of the first recipe night: C-barb, D-barb-supply and C-amazon are REFUSED because the three arms are not declared in arms.txt. Without them the night's groups cannot start: the arms are what the pin runs, and recipecheck blocks any group whose arm is missing from arms.txt. Add the three lines, nothing else.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/provingground/arms.txt carries three lines: arm barbarian-r1 act2v.barbarian.r1.fresh bot.deathPauseResumeMin=30 declared=bot.deathPauseResumeMin; arm barbarian-r1-supply act2v.barbarian.r1.fresh town.classSupply=1,bot.deathPauseResumeMin=30 declared=town.classSupply,bot.deathPauseResumeMin; arm amazon-r1 act2v.amazon.r1.fresh bot.deathPauseResumeMin=30 declared=bot.deathPauseResumeMin
- [x] #2 recipecheck check on the first recipe night file (night 2026-12-26) no longer refuses for an undeclared arm; bash tools/provingground/knobs3way.sh check is ok
<!-- AC:END -->
