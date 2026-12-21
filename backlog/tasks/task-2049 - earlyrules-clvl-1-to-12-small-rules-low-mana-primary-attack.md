---
id: TASK-2049
title: 'earlyrules: clvl 1 to 12 small rules (low mana primary attack, fire immune primary, potion trip on empty belt with gold)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - bot
  - research
  - lane-hero
  - parked
dependencies: []
priority: low
ordinal: 802049
card: "earlyrules"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/earlyrules
lane: parked
verified: U
owns:
  - "internal/combat/classdata/earlyrules.json"
  - "docs/research/earlyrules-2026-12-05.md"
exclusive: []
contracts: []
partial: true
partial_reason: "criterion 3 (two-class test) needs the Go reader, outside owns; data file is not wired yet"
result: "Offline, code read only (no live log): rules 1 and 2 PARTIAL, rule 3 exists; data-only earlyrules.json with defaults = today. Not verified live, not wired."
lane_note: "bclean-todo1 2026-12-20: parked (partial). earlyrules.json is data only with defaults equal to today, so wiring it changes nothing until a value moves, and the Koolo values deviate from the SL-aligned setup (owner 2026-12-17). Rule 1's base already exists (basic attack under resource.idleBasicClvl 12 with no mana potion, per the file's comment). Unpark if earned caster runs under clvl 12 show idling for mana or stalls on immune packs."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo's Sorceress uses the primary attack at mana under 15% below clvl 12 to 15 and against fire immune targets below clvl 12, and shops when no healing or no mana potion is in the belt with over 1000 gold (prior art doc 3.1 and 3.2). Done when: a read of our early game logs says which of these already happen and what is missing, and any missing rule is a profile field with today's behaviour as default.
Consumer: earlyrules itself (the data file it writes is read by the bot).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 List of rules with V for ours (log line) or U
- [x] #2 Missing rules as profile fields
- [ ] #3 Test with two classes
<!-- AC:END -->
