# barbmana: Barbarian belt hp hp hp mp (TASK-76225)

SoloLeveling puts one mana column on the Barbarian belt from clvl 6 (`config/Builds/Barbarian.Start.js:108`, `hp hp hp mp`; row C2 of docs/probes/sololeveling-rowbyrow-barbarian-2026-12-21.md). V: read in the probe, which re-read the SL lines.

## What the code does (V: read at main, tests below)
- `internal/resource/potion.go` `colsForNeed(need, level)` is the one place a mana need becomes belt columns: need 1 gives `hp hp hp mp` below clvl 31, need 0 gives `hp hp hp hp`. `PlanFor` feeds it `ManaNeed(class)`, which reads `manaNeed` in `internal/d2/classtraits.json`. No class is named in Go, so no Go change was needed: the Barbarian row (`manaNeed 0`) is the only thing that keeps it off mana.
- Tests (`potion_test.go`) inject the need: need 1 gives hp hp hp mp, need 0 four healing columns, and `PlanFor` equals `colsForNeed(ManaNeed(c))` for all seven classes. `policy_test.go` Barbarian cases now follow `ManaNeed(Barbarian)` so they pass before and after the data patch.

## Data patch (bot lane, not applied here)
`internal/d2/classtraits.json`, key `Barbarian.manaNeed`: `0` -> `1`. Simulated locally and reverted: `internal/resource` and `internal/town/belt` pass; these bot-lane tests pin the old value and need updating in the same card: `internal/d2/classtraits_test.go` (`case c == Barbarian: want = 0`), `internal/bot/shrine_test.go` TestShrineWanted cases 3 and 4, `internal/bot/shrinestep_test.go` TestShrinePick "mana shrine not for a melee class" (manaNeed also gates the mana shrine). The first mana column starts at clvl 1, not 6 (U: the belt is nearly empty before clvl 6; the existing Paladin test pins need 1 at clvl 1).

## Not verified live
Earned Barbarian run: belt line shows one mana column and Double Swing is not stopped by mana (live check box).
