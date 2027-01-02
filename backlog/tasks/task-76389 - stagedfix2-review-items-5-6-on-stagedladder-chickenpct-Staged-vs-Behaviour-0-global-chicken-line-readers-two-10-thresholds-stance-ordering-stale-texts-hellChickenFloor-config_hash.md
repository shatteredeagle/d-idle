---
id: TASK-76389
title: 'stagedfix2: review items 5-6 on stagedladder/chickenpct (Staged() vs Behaviour 0, global chicken line readers, two +10 thresholds, stance ordering, stale texts, hellChickenFloor, config_hash)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-02T01:03:00Z'
labels:
  - bot
  - bug
  - lane-hero
dependencies: []
priority: high
ordinal: 69606000
card: "stagedfix2"
serves: "evidence"
no_milestone: "review follow-up epic-decisiontree items 5-6"
branch: agent/stagedfix2
lane: next
epic: epic-decisiontree
verified: U
owns:
  - "internal/combat/fighter.go"
  - "internal/combat/fight.go"
  - "internal/combat/castguard.go"
  - "internal/combat/hard.go"
  - "internal/combat/hell.go"
  - "internal/combat/safety.go"
  - "internal/combat/stagedfix2_test.go"
  - "internal/decide/policy_chores.json"
  - "internal/env/tuning_combat.go"
  - "data/bandhealth.json"
  - "GLOSSARY.md"
  - "docs/stagedfix2.md"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review ~/.cache/tick/review-stagedladder-2027-01-03.md items 5-6. chickenpct TASK-76300 (agent/chickenpct 7dfc0ed4d1) is NOT merged yet: it moves combat.chickenPct/chickenHellPct 25/30 to 10 in tuning_combat.go; this branch should carry it (rebase or fold) together with the fixes. Knob freeze: no new knob, net deletion or zero, before/after counts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 D2-2 Staged() true while Behaviour 0 ignores the row line: make Staged() honor it or document; D2-3 fight.go:308, castguard.go:175, hard.go:101 still read the global chicken line: route through the staged tune or document
- [ ] #2 D6-4 the two +10 thresholds (reaction-sleep 35 to 20, Hell antidote 40 to 20) moved by chickenpct: pin with a test or a fixed value, no new knob
- [ ] #3 chickenpct D6-3: stance ordering in policy_chores.json retuned relative to the new default 10 or the layering documented; stale texts fixed (policy says, GLOSSARY.md:245, bandhealth.json 25/30); hell.go hellChickenFloor 25 vs safety.go 10 reconciled; config_hash bumped last (effcfg --app --check)
<!-- AC:END -->
