# Chicken line from SoloLeveling (card chickenpct, owner decision 2027-01-02 Q15)

> status: merged-pending, not verified live. Tags: V = read in the cited file this session, U = not checked.

## What SoloLeveling does (V, prior art `SoloLeveling` at e938a70, read itself)
- `Config.LifeChicken = me.playertype ? 60 : 10;` in every class file: Paladin `libs/config/Paladin.SoloLeveling.js:95`, Amazon `:95`, Assassin `:95`, Barbarian `:95`, Necromancer `:96`, Druid `:97`, Sorceress `:98`. `me.playertype` is the hardcore flag: softcore 10, hardcore 60. No class or difficulty split.
- Consumer: `libs/SoloLeveling/Tools/ToolsThread.js:698` leaves the game when `hp <= floor(hpmax * LifeChicken / 100)`.
- One script override: `libs/SoloLeveling/Scripts/ancients.js:82` sets 30 hardcore / 5 softcore while fighting the Ancients (not adopted: one boss script, our staged boss retreat is separate).

## What changed (rework, owner knob freeze: no new knob or override, net deletion)
- Global defaults in `internal/env/tuning_combat.go`: `combat.chickenPct` 25 -> 10, `combat.chickenHellPct` 30 -> 10 (the Hell knob range floor 20 -> 10 so the default is in range; SoloLeveling has no Hell split). `docs/knobs.md` rows updated by hand (knobdump test checks them).
- No per-class data: the first attempt (DrinkRule chickenPct/chickenHellPct plus 32 profile rows) was deleted. Every class and build resolves 10 through `ResolveDrink` and `Fighter.tune` from the knob.
- config_hash: a knob default is hashed, so `release/gates.json` config_hash will move; I did not bump it (cfgpin runs in the coordinator's prequeue).

## Layers that still carry their own chicken value and override the default (reported, not changed)
- `data/modevars/hardcore.json`: 45 / 50 (hardcore mode only).
- `internal/decide/policy_chores.json`: `combat.chickenPct` 35 (7 rows) and 20 to 22 (7 rows) per situation.
- `internal/boss/encounters.json` (chickenPct 10 at lines 20, 57) through `internal/boss/encmodes.go` (`ChickenPct` override per encounter mode).
- `internal/combat/bandhealth.json` (default row 0 = keeps the knob; `bandhealth.go` not wired).
- `data/doorbench/variants.json` (`chicken-high` 45 knob variant), `data/seeds/heldout.d/chickenprior.json`, `data/loadout/survival.json` (`leave` knob description), `internal/power/profiles.json` (`chickenPct` 0.3 is a fraction for the power model, a different field).
- Scenario knob maps: `tools/provingground/scenarios/{corpse,levelfresh}.json` (10), `act1more.json` (12).
- No class profile in `classdata/profiles.json` carries a chicken value.

## Value change per class
Normal/Nightmare 25 -> 10, Hell 30 -> 10, every class and build alike (owner's old note: 10).

## Proof
Offline: `go test -p 1 ./internal/combat` (`chickenpct_test.go`: Barbarian frenzy and Sorceress lightning both resolve 10/10 through the global default, unknown class errors; fixtures of the decision-order tests pin 25/30 through `tuneChicken25`; the sim and softleave tests moved to 9 percent life). measures: chicken line 10/10 for 2 of 2 builds tested. Live proof (earned run, fewer or more chicken exits and deaths at the lower line) needs the game and is not possible here: result is "merged, not verified live".
