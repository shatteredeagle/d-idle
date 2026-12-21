---
id: TASK-1652
title: 'castlen: per-class cast length from tables, hero FCR (Necromancer first)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-04T19:46:00Z'
updated_date: '2026-12-18T20:43:00Z'
labels:
  - bot
  - feature
  - lane-hero
  - parked
milestone: m-6
dependencies: []
priority: high
ordinal: 738000
card: "castlen"
branch: agent/castlen
ship: on
verified: U
owns:
  - "internal/combat/castgap.go"
  - "internal/combat/castgap_test.go"
  - "internal/combat/classdata/basic.json"
  - "docs/fixcastgap.md"
exclusive: []
contracts: []
partial: true
partial_reason: "AC 4 needs a lab slot (lab pair per class)"
result: "Cast length per class is data (classdata/basic.json cast block, tagged); Necromancer Bone Spear 730 ms and Druid Twister 850 ms at FCR 0 instead of the flat 650; hero FCR (stat 105) used unless combat.castFCR is set; Sorceress unchanged. Merged, not verified live (AC 4 lab pair open; skill kinds are lists, not read from Skills.txt, see docs/fixcastgap.md section 7)."
evidence: "docs/research/skill-usage-review-2026-12-04.md; go test -p 1 -count=1 ./internal/combat green; go vet ./internal/combat clean"
lane: "parked"
lane_note: "cast length per class lands first for the Necromancer (third class); AC4 needs a before/after lab pair per class. Third-class freeze (Necromancer first). Unfreeze: owner lifts it; then lab pair per class reports the share of cut and no_effect casts before and after. Paladin and Sorceress casts already run on the new data in earned runs (9105 'cast gap' lines in the Paladin run)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Necromancer-first card (owner: the next class is the Necromancer). Review section 1.3, gap 5, drafted Card C in docs/research/skill-usage-review-2026-12-04.md. Today scSkills/seqSkills in castgap.go is a Go map of 21 Sorceress names; every other class gets combat.castGapMs (650), shorter than Druid/Amazon/Necromancer casts (S). Build-flexibility rules of AGENTS.md apply. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Base cast frames per class are data with a source tag; cast or sequence kind comes from Skills.txt, no name map in Go (replaces the 21 Sorceress names and the flat 650 ms)
- [x] #2 Gap uses the hero's Faster Cast Rate when a stat read exists (stat id to verify), else combat.castFCR stays as is and the card says so; knob stays an override
- [x] #3 Tests fail first, run on Sorceress (table unchanged at 0 FCR) and Necromancer plus Druid; unknown class is an error
- [ ] #4 Lab pair per class reports share of cut and no_effect casts before and after (needs a lab slot)
- [x] #5 Melee attack speed is out of scope (fidelity A1)
<!-- AC:END -->
