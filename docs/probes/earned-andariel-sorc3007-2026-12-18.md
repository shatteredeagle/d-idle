# First earned Sorceress Andariel kill (dmgunits control row, seed 3007)

Card: `evsorc3007`. Offline reading of one run dir in the lab night dirs (`night-2026-12-18-L/DMGSORC/level.fresh-andariel-sorc-b-3007/out/`: results.json, ledger.jsonl, bot.log read with `zstd -dc | grep` streaming, never extracted). Nothing was started or written there. Model doc: `docs/probes/earned-andariel-f6140-2026-12-18.md` (Paladin 6140).

Tags: V = read in a named file, log line or command output; S = secondary (brief or handoff); U = unverified.

## Headline
One Sorceress (seed 3007, fresh, Normal) killed Andariel with run label Earned and zero writes after the start, on the second boss-run attempt (the first ended on the hero's own retreat), at game minute 2150 after 7 deaths. It is the first earned Sorceress kill. It is one run, a control row of a treatment pair, on a seed that is not in the G1 register: it does not count toward gate G1.

## Setup (V unless noted)
- Pin `2e7fd71c38462bf147b2c46944d378d2bc0b3914` (RUN.txt tip; results.json bot_commit 2e7fd71c3, bot sha256 503321c2...). Engine line `e882f88b` (effcfg: tag didle-line-20261209, commit e882f88b...), d2d sha256 a176430d.... Run branch `agent/nightY` (ledger).
- Row `level.fresh-andariel-sorc-b`, class Sorceress, seed 3007, tapskip default(2), started 2026-12-18T19:58Z, rc 0. ARM file: "dmgunits Sorceress run ... knobs from the row only (no D2SCEN_KNOBS)", so knobs none, row defaults. Per-run config hash `51967d4805c4` (effcfg). NIGHT_CFG hash is not in the run dir (U; S: lane-lab report names it with the pin).
- Run label: ledger `run_label "Earned"`, `setup "EARNED"`, results.json tags `["EARNED"]`. label_basis (results.json): gear_decisions true, gear_score true, seed_registered true, tree_clean true, on_main true, source git. `writes_after_start 0` (ledger) and assert `no_writes` ok ("writes after start: 0"); the cheats file holds one line, the `runstart` marker. `official.label` is empty by design; seed_spent true, code_on_main true.
- Verdict GREEN: assert `boss_killed` ok, got "combat kill boss=true class=156 ... last_skill=Fire Ball monster=Andariel path=board ... xp=1036" (2 lines); the run stopped on `boss_killed + 90 s`.
- Host: load 5.4 at start, 25.9 at end; virtual_min 2150.49, wall_sec 10770, speedup 11.98, parallel 1.

## The kill (V, bot.log)
- Entry (road line, 17:57:09 local): `road: entry area=37 name=Catacombs Level 4 ... clvl=18 potions=8 mana=3 gold=2727 tome=1 life=121/121 merc=alive`.
- Attempt 1 (boss run line 17:57:18): `killed=false ... phases stage,pull-hold,locate,attack,hazard:adds,stage-retreat,attack,hazard:adds,attack,stage-retreat`, elapsed 1m28s, notes "retreat 1/3 at 38% life ... retreat 2/3 at 42% life", cause misfire/retreat (journal: "the hero's own safety exit ended the run"), then "town trip due". Life was 38 to 42 percent with 32 to 33 hostiles.
- Attempt 2 (17:57:23): `boss=Andariel killed=true loot=11 elapsed=27s bossMaxLife=1024`, phases `outer-clear,stage,pull-hold,locate,loot`, path board, class kill. So 2 Andariel boss runs, 1 kill; the kill came 4 seconds of wall clock after the retreat, with the hero at 100 percent life after the town trip (journal engage lines hp 100, skill Fire Ball, dist 3 to 6). Static Field was the opening skill of attempt 1.
- Merc at the kill: `merc: seen class=271 alive=true life=100 level=15` at 17:57:20 and again at :25, so the merc was alive and present (V for alive; its share of the damage is U). Before this: 5 `merc: died` and 5 `merc: revived price=1680` lines in the run (17:38 to 17:54, all in the Catacombs levels).
- Kit and state at the end (results.json state): clvl 18, 121 max life, area 1 (town), gold 2696, stash 167739, life 78 percent. Worn: bar (body armour, magic), skp, lbt, lgl, hla, mbl (all small normal or magic bases); belt 6 hp1 and 6 mp1 potions plus pack potions; stats str 48, dex 25, vit 42, ene 50; skill levels (the table `sololeveling_sorceress_leveling`) include a 6 in index 11 (U which skill; Fire Ball is the kill skill, V). `minute` line: potions 6 on the belt, potionsUsed 1143 over the run, 7 town portal scrolls.
- Quest: `quest board: auto-finish sisters_to_the_slaughter/andariel: the quest reads done, the stale run was closed` (17:57:23); quest word for sisters_to_the_slaughter reads 0x201a.
- Deaths: 7 character deaths (minute line `deaths 7`; 7 "character died" lines): 4 in area 4 (Moon Clan x2, Rakanishu, Berserker Moon Clan, early game at 15:11 to 15:30 local), 1 in area 36 (Ghoul), 2 in area 33 (Dark One x2, 3 s apart). The invariants block counts town-thrash 46, field-entry-no-kit 9, fight-stall 6, no-earn 1 (V as reported, not interpreted).
- Per-run table (V: grep counts; `runstats.py` printed nothing for this dir, so it is not used):

| run | pin | clvl | kills | deaths | merc died/revived | Andariel boss runs | note |
|---|---|---|---|---|---|---|---|
| sorc-b 3007 | 2e7fd71c3 | 18 | 18753 | 7 | 5 / 5 | 2 (1 retreat, 1 kill) | finished, GREEN |

## Pin contents (V: git merge-base --is-ancestor against 2e7fd71c3)
In the pin: portalfix (merge 7f071c43f), nopotion (7d036a1f7), corpsebook (741736027), replanboard (dad648a4c), softleave (0023b468c). NOT in the pin: corpseorder (merge 06411e834), deathholdfarm (merge bb9adbed0); guardone has no merge commit on main (U what it is; the brief says it is also absent). The pin does contain the SoloLeveling alignment pin 6c033f5d1 of the Paladin 6140 kill (V: ancestor check true), so this run has the same flips plus the later fixes listed, without the death-hold and corpse-order work.

## Seed register and G1 (V: data/seeds/heldout.d)
- 3007 is registered in `dmgunits.json` (key dmgunits, decided 2026-12-08, `registered_before_any_run` true, sorceress seeds 3006 to 3011), as the Sorceress control arm of a paired test (`level.fresh-andariel-sorc-b` against `-dmgfix`; metric portal refusals, deaths and game minutes to Andariel).
- It is not in `andyrecert.json` (G1: sorc-b-recert 6110 to 6119, spares 6130 and up). G1 counts only kills on its registered recert seeds with the `-recert` rows, so this kill adds 0 to the Sorceress G1 count (still 0 of 10). The label Earned is valid (seed_registered true), the seed is a different register.
- Whether a dmgunits control run on the shipping defaults may be counted as supporting evidence for G1 is an owner or coordinator call (U); the row differs from the recert row only by name and seed set (S: andyrecert claim text says the recert rows have "same setup, build and knobs as the -b controls").

## What this does not prove
- One kill, one seed, Normal Act 1. Wilson 95 percent interval for 1 of 1 is about 21 to 100 percent (formula only): no information about the rate.
- It is the control row of a treatment pair; the partner treatment (`-dmgfix` 3007) never started (S: lane-lab report), so there is no paired comparison and the damage-units claim is untested by this run.
- The first attempt ended on a retreat and the kill needed a second run after a town trip; with 7 deaths and 2150 game minutes it is a slow, marginal kill (compare 1 death, 415 minutes for Paladin 6140), though the aura-less Sorceress and the pin differ, so no ratio is claimed.
- Wall 10770 s at load up to 26 says nothing about real time speed. The merc was alive at the kill, its role is U.
- Normal only; no Nightmare or Hell claim.

## Next steps
1. Start the paired `-dmgfix` 3007 arm, or read the already-finished 3006 and 3008 controls, for the dmgunits metric.
2. Sorceress G1 seeds 6110 to 6119 on a pin that has corpseorder and deathholdfarm.
