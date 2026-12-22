---
id: TASK-75001
title: 'auraA: Paladin never had an aura on d2d (aura gated on a hotkey)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T23:41:00Z'
updated_date: '2026-12-18T01:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
milestone: m-6
dependencies: []
priority: medium
ordinal: 68988000
card: "auraA"
result: "merged, not verified live. Root cause: keepAura/wantAura required a hotkey (or the aura already selected) and on d2d the pseudo keys of Rig.BindSkills miss skills the allocator learns mid-game (auto-alloc never rebinds), so Might (clvl 2) was never reachable and keepAura returned silently every tick. Fix: d2d needs no key, the apply is the right-skill popup. | Closed Done 2026-12-20 (bclean-verify8): verified in an earned run, earned run F 6140: bot.log 56 'combat aura up' lines; probe doc: aura on in 99 percent of minutes in all four Paladins, 0 minutes on the old pins"
evidence: "recert 6123 bot.log: 3,716 minute lines aura:0, planner shadow aura=Might 3,714x, 0 lines aura up/did not come up; go test -p 1 ./internal/combat; test fails without the fix | See docs/probes/earned-andariel-f6140-2026-12-18.md; run dir andyrecert night-2026-12-18/F/level.fresh-andariel-b-recert-6140 (bot.log read read-only). One run, mechanics exercised, not an A/B of this change alone."
branch: agent/auraA
lane: next
verified: "live"
owns:
  - "internal/combat/aura.go"
  - "internal/combat/aurad2d_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 wantAura picks an aura with no key on d2d (Paladin Might, Hammerdin Concentration); a no-aura class still gets none
<!-- AC:END -->
