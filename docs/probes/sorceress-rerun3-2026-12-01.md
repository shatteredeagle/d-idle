# Sorceress proof rerun 3, 2026-12-01 (card sorcnew3)

> status: RUN FINISHED 09:55 EST (rc 0, RED on skill asserts); results in section 4. Tags: V = read on the worker host or in the repo, U = unverified. Follows [sorceress-newbuild-2026-11-30.md](sorceress-newbuild-2026-11-30.md) (the comparison run, seed 12, bot `348b791b2`).

## 1. Plan

One run of the row `loadout.sorceress-example-fresh` (V `tools/provingground/scenarios/loadout.json`), seed 12, one slot, fresh EARNED clvl 1 Sorceress (`pre.hero_profile: banked`, no setup write). What changed since the comparison run (expectations, U until read):
- sorcmerc: free Rogue claim after Blood Raven; expect `merc: claiming the free rogue`, `claimed free rogue`, `claim verified`.
- sorcmana: knob `route.manaKitFit` (ships dark, V `docs/knobs.md`) is turned on for this run only through `D2SCEN_KNOBS=route.manaKitFit=1` (V `cmd/d2scenario/run.go` `envKnobs`, layered over the scenario's tuning; the shared live config is not touched).
- respec stack: inert for this build unless the fire Sorceress Normal row at clvl 26 applies (the run is not expected to reach it).
- Windows and bundle changes: irrelevant.

## 2. Command and arming (V at arm time)

- Bot commit (worktree, `cmd` and `internal` clean, equals origin/main at arm time): `ea9dd81d5`.
- Script `<lab dir>/sorcnew2/runseed.sh`: waits (60 s sleeps) until 23:00 EST 2026-12-01, logs the commit and dirty count to `seeds.log`, waits for load average below 12 (at most 60 min), then
  `D2SCEN_KNOBS=route.manaKitFit=1 PG_DIR=<lab dir>/sorcnew2/w-fresh PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab dir>/data D2D_AGENT=sorcnew3 nice -n 19 tools/provingground/run.sh -id loadout.sorceress-example-fresh -class Sorceress -seed 12 -parallel 1 -out <lab dir>/sorcnew2/fresh`.
- Started as `tools/agentrun.sh sorcnew3 --ttl 115200 -- <lab dir>/sorcnew2/runseed.sh` (registered; `tools/agentreap.sh --list` shows `sorcnew3`; stop with `tools/agentreap.sh sorcnew3`).
- Heavy runs tonight: this one only. Hidden instance (lab slot), never i0.

## 3. Checklist to grep after the run (output `<lab dir>/sorcnew2/fresh`, logs `seeds.log`, `fresh-12.log`)

1. Started and finished: `seeds.log`, `fresh/results.json` row status (BLOCKED is not judged).
2. Writes after start (must be 0): `d2cheat ledger --since-run loadout.sorceress-example-fresh_Sorceress_12` on the run's cheats file.
3. Merc claim lines in `*.bot.log`: `merc: claiming the free rogue`, `claimed free rogue`, `claim verified` (counts, minute).
4. `mana potions < 2` blocks (was 444).
5. Deaths (was 2: clvl 12 area 6, clvl 15 area 28).
6. clvl timeline: first minute line at clvl 13, 15, 16, 17, 18 (was 330 / 661 / 1008 / - / -).
7. Teleport lines: `nav teleport`, `skill=Teleport` (was 0).
8. Catacombs arrivals, level 37 entered or not (was 0, highest area 29); Barracks arrivals (was 47).
9. `points not spent` (was 0), final clvl and xp (was 16, 269068), wall s (was 11236).

## 4. Results

Run: started 06:16 EST (the waiter did not wait for 23:00), bot `41a2118be` (V `seeds.log`: dirty=0), finished 09:55 EST, rc 0, wall 13088 s, 1677 minute lines (budget 1800 virtual min). Seed 12, one seed (V = read from `fresh/*.bot.log` and `results.json`).

1. Finished: yes, status RED. Reason: no `Ice Bolt` kill line; also Ice Blast, Glacial Spike, Energy Shield and Teleport asserts 0 (the hero ended at clvl 17), and invariant `potion-not-drunk` 1 hit. Build line passed (levelerBuild=sorceress_normal30).
2. Writes after start: 0 (V, `no_writes` assert; the cheats file holds only the `runstart` line). `d2cheat ledger --since-run` itself exits "no run-start marker" for this file (it reads the default ledger), so the file and the assert are the evidence.
3. Merc claim: all three lines once, at 07:12 EST, clvl 14: `merc: claiming the free rogue`, `merc: claimed free rogue`, `merc: claim verified` (V). sorcmerc works in a run.
4. `mana potions < 2` blocks: 340 (was 444).
5. Deaths: 1 (minute 271, clvl 12, area 10); was 2.
6. First minute at clvl 13/15/16/17: 330 / 544 / 985 / 1595 (was 330 / 661 / 1008 / not reached). 18 not reached.
7. Teleport lines: 0 (was 0).
8. Catacombs (37): never entered (was never; highest area 34 now vs 29). Barracks (28): 44 minutes (was 47 arrivals, not the same measure). Minutes in areas 29 to 34: 13/16/1/1/5/4.
9. `points not spent`: 0 lines. Final clvl 17, xp 297545 (was 16, 269068), wall 13088 s (was 11236), potions drunk 1281, max life 212, max mana 65 at clvl 16.

Verdict: RED (same row as before: Ice Bolt, Ice Blast, Glacial Spike, Energy Shield, Teleport never reached). Improved: merc claim works, one level more, deeper areas visited, 1 death instead of 2. Not fixed: the clvl 16 stall (clvl 15 at 544, clvl 16 at 985, clvl 17 at 1595), no Teleport, no Catacombs.

## 5. Comparison

Runs (all seed 12, fresh Sorceress): old build `348b791b2` (comparison run, [sorceress-newbuild-2026-11-30.md](sorceress-newbuild-2026-11-30.md)); this run `41a2118be` with `route.manaKitFit=1`; energy trial (`sorceress-energy-trial-2026-12-01.md` on branch agent/sorcenergy, same bot, same knob, 24 Energy points at clvl 5 to 16, read before it ended).

| measure | old build | this run | energy trial |
|---|---|---|---|
| mana-potion blocks | 444 | 340 | 370 (at 1613 min) |
| deaths | 2 | 1 | 2 |
| clvl 16 / 17 at minute | 1008 / - | 985 / 1595 | 700 / 1221 |
| max mana at clvl 16 | not read | 65 | 109 |
| Teleport lines, Catacombs | 0, no | 0, no | 0, no |

Did `route.manaKitFit` help? Not shown. Blocks fell 444 to 340 (about 23 percent), but the bot commit also changed (`348b791b2` to `41a2118be`: merc claim, other main changes), there is one seed per arm, and no run of `41a2118be` with the knob off exists. So the fall may come from the knob, the merc (a mercenary kills and shares load), or noise. The energy trial is the only like-for-like pair (same commit, same knob): there the knob-on blocks were not lower with more mana (370 vs 340), so mana size does not drive the block count. To test the knob alone: same commit, `route.manaKitFit` 0 vs 1, seed 12 plus at least one more seed.
