---
id: TASK-1142
title: 'clsfix: aura-off watches only toggled auras; thrown path rebuys a gone stack; amazon.level-1-30 runs with the bot gear policy'
status: Verify
assignee:
  - credit-runner
created_date: '2026-11-28T11:59:00Z'
labels:
  - bot
  - bug
  - lane-bot
  - parked
milestone: m-17
dependencies: []
priority: medium
ordinal: 540000
card: "clsfix"
evidence: "merge 765e0d2251 on origin/main changed files under the card owns (git diff --name-only 765e0d2251^1 765e0d2251); drift.py code D before; board-drift-1229d"
verified: offline
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
live_check: "lab: amazon.level-1-30 kills by a class skill and barbarian.level-1-30 logs 0 aura-off lines"
owns:
  - "internal/bot/"
  - "internal/town/"
  - "internal/data/"
  - "internal/skilltree/"
  - "tools/provingground/scenarios/amazon-assassin.json"
  - "tools/provingground/golden/"
exclusive: []
contracts: []
result: "merged, not verified live: open box needs a live or lab run (lab: amazon.level-1-30 kills by a class skill and barbarian.level-1-30 logs 0 aura-off lines); closed by board-drift-1229d after a git check of the merge. Earlier result: NOT verified live (offline tests only). TASK-1139: Sword, Axe and Mace Mastery carry aura=1 passive=1 in skills.txt (V extracted table), auraFacts now needs a toggled aura. TASK-1137 cause V from the lab log: gear.decisions=player drops the bow purchase and the start Javelin left slot 4 in the field; the thrown path now rebuys and wears a gone stack (bot gear policy only; build-specific part is the table ammo key), and amazon.level-1-30 sets resource.gearDecisions 1. Druid clvl 14: not fixed; lead: 6096 to 11188 action cancelled re-plan (character level changed) lines per class run. Board pass 2026-12-17: moved Done to Verify, merged with the live check still open: lab amazon.level-1-30 kills by a class skill and barbarian.level-1-30 logs 0 aura-off lines."
partial: true
partial_reason: "merged on origin/main (765e0d225 Merge agent/clsfix: clsfix: toggled-aura facts for); open box(es) not proven by the 2026-11-30 card sweep, check live or in a follow-up: #3 lab: amazon.level-1-30 kills by a class skill and barbarian.level-1-30"
merge_hash: "765e0d225"
lane: "parked"
lane_note: "Amazon thrown path and Barbarian aura-off checks are third-class work, frozen. Third-class freeze (owner 2026-12-14). Unfreeze: owner lifts it; then amazon.level-1-30 kills by a class skill and barbarian.level-1-30 logs 0 aura-off lines."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 aura-off: only a toggled aura (aura and not passive) is watched; test with a mastery-holding Barbarian and a Paladin
- [x] #2 thrown path: an empty weapon hand buys and wears the start stack under the bot gear policy; bow path and classes without an ammo path unchanged
- [ ] #3 lab: amazon.level-1-30 kills by a class skill and barbarian.level-1-30 logs 0 aura-off lines
<!-- AC:END -->
