# Shared-judge regression check, 2026-12-06

Question: does the necrosolid tip (TASK-3077, tip b15a0a1e1: bossarena `boss_killed` also accepts the observer `killtime` line; `approachPointClear` turns the Andariel approach point around cave mouths) regress Paladin or Sorceress, and does the judge change flip a verdict?

Arms (bossarena, Andariel, level 18, gear auto, merc on, retreat on, belt hp1,hp1,mp1,mp1, from-town, budget 45, held-out seeds `data/seeds/heldout.d/necroctl.json`, M1, ARENA_PARALLEL=1): base = origin/main d3982f275 (branch agent/necroctl), tip = necroctl merged with necrosolid (agent/necroctl-tip, removed after the run). Paladin 6600-6611, Sorceress 6620-6631. Fetched results were kept under `~/.cache/necroctl/{pal,sorc}-{base,tip}`.

writes after start: 0 for all 48 runs (12 per arm, from the `d2scenario: writes after start` line of each run). Uncheated.

| arm | combat-kill line (old judge) | runner judge (killtime accepted) | deaths in budget |
|---|---|---|---|
| Paladin base | 11 of 12 | 12 of 12 (observer re-judge) | see runs |
| Paladin tip | 10 of 12 | 11 of 12 | 1 (6606) |
| Sorceress base | 12 of 12 | 12 of 12 | 1 |
| Sorceress tip | 10 of 12 | 12 of 12 | 0 |

Note on the old judge: base arms ran the old judge, whose GREEN count is 11 of 12 (Paladin) and 12 of 12 (Sorceress). The tip arms ran the new judge, so the "old judge" figure for tip is counted from the `combat kill` boss line (combatkill column of summ.py).

Flip list (verdict differs between old and killtime judge):
- Paladin base 6603: Andariel died in Zeal melee, killtime logged, no `combat kill` line: RED -> GREEN.
- Paladin tip: 6609 (combatkill 0, killtime 1) and 6606 is RED under both.
- Sorceress tip: 6626 and 6628 (combatkill 0, killtime 1): would be RED under the old judge, GREEN under the new one.
- The judge change only turns REDs into GREENs where the boss visibly died but no `combat kill` line was logged (kills by the merc, a melee kill path, or a missed line). Under it no GREEN turned RED. Caveat: "any killer" means a merc or party kill counts; killtime matches by name.

Regression read (n=12 per arm, so intervals are wide):
- Paladin base 12/12 vs tip 11/12 (killtime judge): difference -1 seed. Seed 6606 on the tip died in Catacombs Level 2 to a Dark One ("route guard closed (3 healing potions < 6)") before Andariel and never started the fight; the base run on 6606 got a kill after 6 attempts. This is a route death, not the judge and not obviously the approach-point change; one seed cannot separate it from run-to-run variance (the two Paladin arms differ in attempts per seed). A Fisher exact test on 12/12 vs 11/12 gives p = 1.0; a 95 percent interval for the pass-rate difference is roughly -25 to +8 points, which cannot exclude a modest regression.
- Sorceress base 12/12 vs tip 12/12: no change, interval roughly -20 to +20 points on a 12-seed arm.
- No A/A arm was run, so the A/A spread is unmeasured; the base arms alone show 1 of 12 flipping on the judge alone.

Verdict: no detectable regression for either class at n=12; the judge change flips only RED to GREEN and never the other way; the one Paladin tip miss (6606) is a pre-Andariel Catacombs death worth a look if it recurs. A larger Paladin sample (or a replay of 6606 on base) would be needed to rule out a small regression.
