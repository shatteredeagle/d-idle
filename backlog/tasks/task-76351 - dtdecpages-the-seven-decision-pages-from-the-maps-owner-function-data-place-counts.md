---
id: TASK-76351
title: 'dtdecpages: the seven decision pages from the maps (owner function, data place, counts)'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T21:45:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69578000
card: "dtdecpages"
epic: epic-decisiontree
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, owner decisions 2027-01-03"
branch: agent/dtdecpages
lane: next
verify_by:
  - "none"
verified: U
owns:
  - "docs/process/decisions/"
exclusive: []
contracts: []
result: "six pages (survival merges M1 and M3; M7 is character building) plus a README under docs/process/decisions/; docs only, not verified live (U)"
evidence: "git grep and sed recounts per page (command next to each count); nice -n 19 tools/preflight-local.sh"
updated_date: '2027-01-02 14:02'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/research review of 2027-01-02 (systemic decision-tree review, section refs below) and owner decisions 2027-01-03 (architecture owner with veto tagged arch-ok; knob count becomes a failing gate; one lane per decision; dark/by_design rows enable or delete by one date; trip rule from the 2026-12-17 rule by replay plus one arm group; staged ladder stays on; measured runs use the product configuration; vendor reserve on pack plus stash gold). Review section 5.3 (the role owns the seven decision pages) and Phase 0 step 5. Uses the existing contract format but lives outside docs/contracts so the contracts check is not widened. Input maps: ~/.cache/tick/decision-tree/M1..M7 (summarise, do not copy wholesale). Knob freeze stays in force: no new knob, override or threshold unless the same change deletes one; the result gives counts before and after. No shadow, no switch between old and new path: the owner function and the deletion of the old path merge together. Proposed only: no code in this card's creation.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 One page per decision (leave the field plus fight/flee/potion as survival, town trip, mercenary, gear and shopping, what to do next, character building) under docs/process/decisions/, each with: owner function, data place, path count, threshold sites, proof kind; counts from the maps M1..M7 tagged V or U
- [x] #2 Each page carries a Numbers table with the Phase 2 targets of review section 7 (for example leave emit sites 43 in 5 trees to at most 18 in 1; revive bars 9 to 1; trip implementations 13 to 1)
- [x] #3 Pages state the weekly re-count command per counter (Phase 4); docs only, no contract line with an owner source is changed
<!-- AC:END -->
