# Sorceress proof rerun 3, 2026-12-01 (card sorcnew3)

> status: ARMED, NOT RUN (results below are empty on purpose). Tags: V = read on the worker host or in the repo, U = unverified. Follows [sorceress-newbuild-2026-11-30.md](sorceress-newbuild-2026-11-30.md) (the comparison run, seed 12, bot `348b791b2`).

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

Not filled (run not started).
