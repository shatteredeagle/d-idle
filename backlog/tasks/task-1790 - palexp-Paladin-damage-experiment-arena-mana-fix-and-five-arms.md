---
id: TASK-1790
title: 'palexp: Paladin damage experiment (arena mana fix, five arms on seeds 620-627)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-04T19:45:00Z'
updated_date: '2026-12-04T19:45:00Z'
labels:
  - bot
  - probe
  - lane-bot
dependencies: []
priority: medium
ordinal: 736000
card: "palexp"
no_milestone: "owner go 2026-12-04 (popup: fix the arena mana first, then run all arms)"
branch: agent/palexp
lane: next
verified: live
owns:
  - "docs/probes/paladin-damage-experiment-2026-12-04.md"
  - "cmd/d2scenario/bossarena.go"
  - "cmd/d2scenario/bossarena_test.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/smokegame.go"
  - "cmd/d2scenario/herostage_test.go"
  - "internal/scenario/hero/tables.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/sorcready_test.go"
  - "internal/plandata/build-paladin_v2_sac.json"
  - "internal/plandata/build-paladin_v2_pts.json"
  - "internal/plandata/build-paladin_v2_sacpts.json"
  - "internal/plandata/build-catalog.json"
  - "data/seeds/heldout.json"
  - "tools/probes/palexp_metrics.py"
  - "cmd/d2bot/hotkeydrift_test.go"
  - "internal/bot/manamatrix_test.go"
evidence: "48 arena cells on the Mac lab (M4), seeds 620-627 x arms A, A/A, B, C, D, E, runner judged, no_writes held in all 48; mana readback 34/34 at clvl 14 in the ledger and bot logs; tools/probes/palexp_metrics.py"
result: "ROUND 3 (2026-12-05, plain main + fixes, 40 cells, no_writes held): Andariel alone at clvl 14 (clear_spare, CHEATED) 4 of 8 kills (A/A identical, one sample); sweep with the crowd from town: clvl 16 1 of 8, 18 7 of 8, 20 8 of 8 (gear auto: T10 at 16, T18 at 18 and 20, a confound); no level named as 8 of 10 (interval 63-100 percent at 20). ROUND 2 (arena life fixed too, plain main, seeds 640-647, clvl 14): kills of 8 A 0, A/A 0, C 0, no staging 0; thesis that a built clvl 14 Paladin kills Andariel not supported; max life 175 to 201 and mana 34 live. ROUND 1: Arena mana fix: max mana 15 to 34 at clvl 14 (ManaPerLevel from charstats, ledgered SETUP, test, live readback); Zeal share of attacks on Andariel 45 to 88-100 percent. Kills of 8 (Paladin clvl 14, T10, merc, seeds 620-627): A 0, A/A 0, B Sacrifice first 0, C Holy Fire at 6+ 1, D points moved 0, E=B+C 0; no arm beats the noise, no palfix prepared. Opt-in data only (palsac profile, three tables, bossarena -knob). Verified live on the Mac lab on the tree of this branch plus agent/bossbehaviour e3bc98c17 (stairs-room staging), not rerun on plain main (CHEATED arena setup, direction only); life per level still missing in the arena (U)."
controls: "one factor per arm; same binary and seeds; A/A estimates the noise; seeds 620-627 registered as boss_behaviour_3 before any run; judge: the runner (boss_killed assert), writes after start 0"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Paladin clvl 14 gets 0 to 1 of 8 kills against Andariel in every behaviour arm; the audit (docs/research/paladin-skill-usage-audit-2026-12-04.md) found max mana 15 in the arena, Sacrifice on the avoid list and aura flapping. Done when: the arena mana is fixed, five arms are measured on seeds 620-627 and the table of kills of 8 per arm is in the probe doc.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Arena mana fix: the arena hero has the max mana its level implies (test, live readback 34 of 34 at clvl 14)
- [x] #2 Five arms on seeds 620-627, kills of 8 per arm, writes after start 0
<!-- AC:END -->
