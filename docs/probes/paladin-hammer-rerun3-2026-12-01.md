# Paladin Hammerdin proof from a fresh hero, 2026-12-01 (TASK-1453, card paladinhammer3)

Author: Claude (agent paladinhammer3). > status: NOT RUN, blocked on a missing scenario row. Follows [paladin-hammer-rerun2-2026-11-30.md](paladin-hammer-rerun2-2026-11-30.md). Tags: V = verified, U = unverified.

## Finding (V, read of tools/provingground/scenarios/loadout.json and cmd/d2scenario/run.go)
- A fresh Paladin row exists: `loadout.paladin-example-fresh` (seeds 11, 12, 13, zero setup writes). It sets no `trigger.build`, so it plays the class default `paladin_normal30_v2` and never selects `paladin_hammerdin_guide`.
- The only row that selects the Hammerdin table is `loadout.paladin-hammerdin-clone`, which stages the clvl 20 clone `pal-canary-clvl20` (seed 11 only). That is the run that went RED in rerun 2.
- The leveler build comes only from the scenario row (`trigger.build` is written as `levelerBuild` into the bot config by the runner, `cmd/d2scenario/run.go`); `d2scenario run` has no flag or env to override it (V: no such flag in `cmds.go`).

So a fresh Hammerdin run needs a new row (a copy of `loadout.paladin-example-fresh` with `trigger.build: paladin_hammerdin_guide`, seed 12, the build line and Blessed Hammer assertions of the clone row). That is scenario plan data in `tools/provingground/scenarios/loadout.json` plus the regenerated golden `setup-banked.tsv`, outside this card's `owns:`. Per the brief nothing was invented and no run was started (no Orion load, no writes, nothing to reap).

## Next
Card for the row (owner of loadout.json), then run with the recipe of `~/d2d-lab/sorcnew2/runseed-now.sh`: `PG_DIR=... PG_D2D_BIN=<lab d2d> PG_DATA=... D2D_AGENT=<agent> nice -n 19 tools/provingground/run.sh -id loadout.paladin-hammerdin-fresh -class Paladin -seed 12 -parallel 1 -out <dir>`, via `tools/agentrun.sh <agent> --ttl SECS`. Budget guess U: about 1,200 virtual minutes like the example-fresh row.

## Run results
None (not run): clvl timeline, Blessed Hammer casts, deaths, stalls, writes after start: n/a.
