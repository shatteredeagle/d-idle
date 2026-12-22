Author: Claude (agent necrogate)

# Why the Necromancer row never kills Andariel (row `level.fresh-andariel-necro-b`, 2026-12-22)

> Evidence: the four arms SXNB2860..2863 of `~/.cache/andyrecert/night-2026-12-18-L` (pin cf5d8010d9, engine e882f88b, no knobs, label EARNED), read from their `bot.log`. Offline only. Tags: V = read in a log line or source line named here, U = reading not proven.

## Answer in one paragraph

The premise "zero boss runs" is wrong for this row (V): three of four arms DO walk to Andariel and run the boss script, many times; none kills her. The Fire Ball road floor is NOT the block here (V): every `road: entry` line for the Catacombs reads `verdict=open` at clvl 12 with life 171, and the `underground_passage` row (`internal/plandata/admission.json:9`, areas 10 and 5) is not on the Catacombs road at all; the Catacombs road row is `act1_cathedral_catacombs` (minLevel 11, kit healing 1, no life floor, same file). So the same floor fix would NOT unblock the Necromancer; TASK-75348 stays held and is untouched. What blocks the kill is damage plus an empty kit at the door (V numbers below); one arm (2861) never gets there because the board holds the quest on a supply gate.

## Per arm (V, counts from `"msg":"boss run"`, `zone entry` area 37 = Catacombs 4, `character died`)

| arm | Andariel boss runs | kills | lowest boss life seen | clvl at end | deaths | what stops it |
|---|---|---|---|---|---|---|
| 2860 | 2 (clvl 19, 20) | 0 | 71 percent | 20 | 14 | runs end "cancelled from outside: bot: town trip due"; 60 min earlier 8 deaths in Catacombs 1/3 and Cathedral at clvl 16-19 |
| 2861 | 0 | 0 | - | 18 | 4 | board `hold needs_gold_farm: not ready: 1 mana potions < 2 (caster)` (196 lines) and `healing potions < 4` (54); gold 23-50 at clvl 17-18; last Catacombs entry at game minute ~75 |
| 2862 | 22 (clvl 17-19) | 0 | not read | 19 | 23 | same shape as 2863 (read by counts only) |
| 2863 | 32 (clvl 13-18) | 0 | 81 percent | 18 | 32 | 11 runs "town trip due", 8 "safety town-portal", 3 died, 2 "no progress", 1 chicken |

## What each blocker is

1. Damage (V, 2860 and 2863): in a typical run the hero reaches the stage line (50 percent life) with Andariel at 71 to 100 percent (`boss decision` lines: `kind retreat`, `reason stage line 50%`, `bossLife` 71, 86, 89 in 2860; 81 to 100 in 2863). Zone entry at clvl 20 reads dmg 6-11, def 64, life 183. The hero attacks with Teeth (rank 12) and, from clvl 19, one or two Bone Spear points (planner shadow `plan=Bone Spear/1`, `agree=false`). Whether more skill ranks would change this is U.
2. Empty kit at the door (V): six of eighteen `boss decision` lines in 2863 read `potions 0, antidotes 0`; the boss row stages with `carryAntidotes` 4 (`internal/boss/encounters.json:125`, necromancer row; SoloLeveling drinks 8, `docs/probes/sololeveling-rowbyrow-necromancer-2026-12-21.md` B14).
3. The board gate meets while the kit is thin (V): `act gate met: the board may start the boss` and `act gate unmet: ... gate_potions: carry 0 healing potions of the 1 the boss wants` alternate 64 times in 2860; the gate asks for 1 potion (`internal/plandata/actgates.json`, slgate-none), so a run starts with one potion.
4. Emergency town trip cancels the run (V): `boss run cancelled from outside ... cause bot: town trip due` (`internal/bot/task.go:808`, cause `errTripDue` raised at `internal/bot/loop.go:1340`; routine trips already wait during a boss run, emergency trips do not, `loop.go:1373`). Each restart resets `trip 1/4` (2863 has `trip 1/4` 11 times).
5. Supply gate in 2861 (V): the quest board holds on a caster mana floor (`mana potions < 2 (caster)`) and `needs N more gold for healing`; the character is gold-starved (gold 23 to 50 at clvl 17 to 18), so the Catacombs step never starts. This is the supply problem TASK-75348 is waiting on, not the road floor.

Not the cause (V): road floors (all `verdict=open`), `too_weak` refusals (they appear, 16 in 2860, but only as `skipped (route, not a death)` bans after a crowd abandon: `internal/bot/loop.go:1072`, `staletarget.go:51`), merc (alive in the Andariel entries, merc died 14 times over the arm), summoner requirement (the SoloLeveling table has no army by design, A1 in the row-by-row doc).

## Smallest fix (card `necrogate`)

Data only, in the Necromancer boss row of `internal/boss/encounters.json:125`: raise `carryAntidotes` and `preAntidotes` toward the SoloLeveling 8 (B14) and `pullMinPotions` above the board gate of 1, so a run stages with a kit that survives more than one retreat. It does not claim a kill: the lowest boss life seen is 71 percent, so this only tests whether the kit is the limit. If the live arm still shows bossLife above 70 percent at stage-retreat, the next lever is damage (Bone Spear points earlier, row-by-row deviation 1 and 8), not the gate.

## Interface notes

- The Sorceress floor change TASK-75348 is not needed for the Necromancer and was not touched; `slgate-none` was not touched.
- `internal/bot/goal.go` not touched.
- Fire row doc `andygate-fire-row-2026-12-22.md` is not on origin/main yet; its method was applied from the brief.
