# Chicken line from SoloLeveling (card chickenpct, owner decision 2027-01-02 Q15)

> status: merged-pending, not verified live. Tags: V = read in the cited file this session, U = not checked.

## What SoloLeveling does (V, prior art `SoloLeveling` at e938a70, read itself)
- `Config.LifeChicken = me.playertype ? 60 : 10;` in every class file: Paladin `libs/config/Paladin.SoloLeveling.js:95`, Amazon `:95`, Assassin `:95`, Barbarian `:95`, Necromancer `:96`, Druid `:97`, Sorceress `:98`. `me.playertype` is the hardcore flag: softcore 10, hardcore 60. No class or difficulty split.
- Consumer: `libs/SoloLeveling/Tools/ToolsThread.js:698` leaves the game when `hp <= floor(hpmax * LifeChicken / 100)`.
- One script override: `libs/SoloLeveling/Scripts/ancients.js:82` sets 30 hardcore / 5 softcore while fighting the Ancients (not adopted: one boss script, our staged boss retreat is separate).

## What changed
- `DrinkRule` (`internal/combat/drinkrule.go`) gained `chickenPct` and `chickenHellPct`; zero keeps the knob, range 0..60, a source tag is required (same as the other fields).
- All 32 profile drink rows in `internal/combat/classdata/profiles.json` carry `chickenPct 10, chickenHellPct 10` with the class file and line in `source`. No Go class literal. `ResolveDrink` (the Runner, invariants) and `Fighter.tune` both read the row through `apply`, so one data source.
- Knob defaults unchanged (`combat.chickenPct` 25, `combat.chickenHellPct` 30): they stay the fallback for a hand-built profile without the field; an unknown class or build still errors (`LookupProfile`). Neither the knob defaults nor plandata moved, so config_hash should not move (U: cfgpin is run by the checks below; a bump would ride along).

## Value change per class (softcore, every class and build)
Normal/Nightmare 25 -> 10, Hell 30 -> 10 (SoloLeveling has no Hell split; the Hell value follows it). Sorceress, Paladin, Amazon, Necromancer, Barbarian, Druid, Assassin alike. Owner's old note said 10: the same number.

## Not changed
- Hardcore: `data/modevars/hardcore.json` keeps chickenPct 45 / hell 50 (S, inferred). SoloLeveling says 60; the knob range tops out at 45/50, so adopting 60 needs a range change. Left for a later card.
- Hard-coded mode deltas in `safety.go` (softcore reflex: ready potion, else portal, else fight on, leave only with neither) are untouched, so at 10 the reflex simply fires 15 points of life later. Portal-early 40 and the crowd lines still act above the chicken line.

## Proof
Offline: `go test -p 1 ./internal/combat` (`chickenpct_test.go`: Barbarian frenzy, Sorceress lightning, Paladin hammerdin each resolve 10/10 from data, every profile carries it, unknown class errors, a row without the field keeps the knob; existing sim tests moved to 9 percent life). measures: chicken line 10/10 in 32 of 32 profiles. Live proof (earned run, fewer or more chicken exits and deaths at the lower line) needs the game and is not possible here: result is "merged, not verified live".
