---
id: TASK-1653
title: 'slotwhen: attack-slot conditions as data (boss, crowd, immune fallback)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T19:47:00Z'
updated_date: '2026-12-18T19:59:00Z'
labels:
  - bot
  - feature
  - lane-bot
  - merged-not-verified
milestone: m-6
dependencies: []
priority: high
ordinal: 739000
card: "slotwhen"
branch: agent/slotwhen2
ship: on
owns:
  - "internal/delivery/slot.go"
  - "internal/combat/rotation.go"
  - "internal/combat/fight.go"
  - "internal/combat/castfirst.go"
  - "internal/combat/affix.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "docs/combat.md"
  - "data/capabilities/capabilities.json"
  - "internal/delivery/delivery.go"
  - "internal/delivery/gen.go"
  - "internal/delivery/delivery_test.go"
  - "tools/capgen"
  - "internal/combat/skills.go"
  - "internal/combat/classdata/skills.json"
  - "internal/combat/rangescale_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. Static Field reach is data now: reach.rangeByLevel {base 4, mul 2, div 3} in capabilities.json, carried by capgen into classdata/skills.json and skillMeta; makeSpec holds no skill name. Build-specific data: slots rows on the six Sorceress profiles in classdata/profiles.json (Static Field opener and fallback, Frost Nova crowd 3 within 4); the condition words are generic (internal/delivery/slot.go) and a band entry may carry them for any class. Sorceress decisions pinned by golden digests; default Sorceress buys no new skill. [bclean-verify2 2026-12-20] Verified live: Static Field reach is data now and Sorceress earned play uses it: 6170 'Static Field' lines in andyrecert night 2026-12-18-L row RN6180 run level.fresh-andariel-sorc-b-recert-6180 (Sorceress seed 6180, tip 169d67da8, engine e882f88b, run_label Earned, writes_after_start 0, GREEN), GREEN, no regression."
evidence: "andyrecert night 2026-12-18-L row RN6180 run level.fresh-andariel-sorc-b-recert-6180 (Sorceress seed 6180, tip 169d67da8, engine e882f88b, run_label Earned, writes_after_start 0, GREEN): 6170 Static Field lines"
verified: "live"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Necromancer-first card: Necromancer needs boss-only curses/attacks (Iron Maiden, Corpse Explosion on crowds) as data. Review gap 6, audit rows 7 to 9, drafted Card B in docs/research/skill-usage-review-2026-12-04.md. Static Field point timing is NOT part of this card (see card sorcstatic, owner decision).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A band entry is a name or an object with when: targetIs boss or elite, crowdWithin n and radius, targetLifeAbovePct per difficulty, maxCastsPerTarget, onlyWhenBlocked (Kolbot slot idea: boss, trash, immune fallback)
- [x] #2 Sorceress profiles carry the Static Field opener, the immune fallback and the Frost Nova crowd cast as rows with today's numbers; knobs combat.staticCasts, staticFloor*, novaManaFloor keep working; the default Sorceress gets no new skills
- [x] #3 No skill name left in fight.go, castfirst.go, affix.go, makeSpec
- [x] #4 Golden test: same decisions as today on the cold Sorceress table; second test on a Necromancer or Paladin boss-only attack row; tests written to fail first
<!-- AC:END -->
