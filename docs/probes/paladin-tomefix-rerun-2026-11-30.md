# Paladin clone rerun after the tome id fix, 2026-11-30 (card paladintomefix, TASK-1359)

Author: Claude (agent paladintomefix). > status: current. Follows [paladin-late-proof-2026-11-29.md](paladin-late-proof-2026-11-29.md) section 7. Tags: V = read in the bot logs / run ledger of `d2d-lab/paladintomefix/out1` on the worker host; U = unverified.

## Run (V)
Main build with agent/tomeid (`160579566`, `f15f20757`), lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild`, row `loadout.paladin-example-clone` (hero set `pal-canary-clvl20`, played-clone, EARNED), `-parallel 3`, seeds 11 to 13, lockstep, nice 10 then 19. Started 08:41 EST. STOPPED by me at about 09:35 EST at 607 to 734 virtual minutes of 1,400 (coordinator asked to cut worker-host load); no result JSON, so NOT a verdict.

| seed | virtual min | clvl | XP (start 577,366) | deaths | writes after start |
|---|---|---|---|---|---|
| 11 | 734 | 21 | 785,771 | 0 | 0 (ledger: only the `runstart` line) |
| 12 | 607 | 20 | 613,066 | 8 | 0 |
| 13 | 702 | 22 | 864,412 | 0 | 0 |

## Tome checks (V)
- `inv-tp-dump`: `player_id 1`, tome `addr 0x2` (seed 13 first dump), `counted=7`. Counts then fall as scrolls are used (5, 4, 3, 2) and stay above 0 in 1,119 of 1,121 (seed 11), 694 of 694 (12), 609 of 609 (13) dumps.
- Two seed 11 dumps (09:21:20, area 1 and a verdict dump) show `addr=0x1` (= the player id), `counted=0`, `hastp=false`: a short collision window, not fixed by the id change (U cause; one occurrence per 1,121 dumps, recovered).
- Route guard: 0 lines `blocked ... (no town portal)` in all seeds. The only blocks are `blocked monastery/tower (N healing potions < N)`. Town trips `[heal no town portal scroll]` on seeds 11 and 13 early are a different, real reason.
- Farm picker `guards` reasons: `route=N healing potions < 4; forgotten=...`, `early5/early10=...underground_passage road`, and `stalepack=23..36`. `cleared` lists are reset later (`cleared:[]` at clvl 22): cleared fields are re-farmed.
- clvl passes 20: seed 11 at 21, seed 13 at 22 (about 200 virtual min for 21, 650 for 22). Seed 12 stayed at 20 with 8 deaths.
- Blessed Hammer (plan clvl 21): no cast in any seed (`last_skill` is Zeal 6,247 times, Attack once, in seed 13 at clvl 22); U why (learn or band rule). So no `proven.json` row.

## Verdict
The tome fix removes the clvl 20 stall in 2 of 3 seeds (V). Not proven: Blessed Hammer, Concentration (clvl 23: not reached). Next: rerun on a quiet worker host to the full 1,400 minutes, and check why Blessed Hammer is not cast at clvl 21 to 22.
