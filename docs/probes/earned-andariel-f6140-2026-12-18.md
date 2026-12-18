# First earned Paladin Andariel kill on the SoloLeveling-aligned pin (ARM F, seed 6140)

Card: `evf6140`. Offline reading of run dirs under the andyrecert cache (`night-2026-12-18/F`, `A`, `day-2026-12-17-X`); nothing was started or written there. Previous single kill for comparison: `docs/probes/earned-andariel-treatment-2026-12-16.md` (Paladin 6102, 1953 vmin, different pin).

Tags: V = read in a named file, log line or command output; S = secondary (a brief, handoff or doc, not re-read in the run data); U = unverified.

## Headline
One Paladin (seed 6140, fresh, Normal) killed Andariel with label Earned and zero writes after the start, on the first attempt, on the pin that carries all SoloLeveling-alignment changes with defaults only. It is one run: it does not move gate G1 (8 of 10 per class).

## Setup (V unless noted)
- Pin `6c033f5d15fd4185805d07e98de208f3e1aa01b0` (`RUN.txt` tip; results.json `bot_commit` 6c033f5d1, bot sha256 13a59212...). Engine `e882f88b`, d2d sha256 a176430d.... Arm file `F/ARM.txt`: "main WITH all SL flips, defaults only", knobs none. No `D2SCEN_KNOBS` (ARM.txt "knobs none (defaults)"). NIGHT_CFG `9cb406b13948` (S: lane-lab handoff; the per-run config hash in results.json is `229519b5b3ca`, a different quantity, V).
- Row `level.fresh-andariel-b-recert`, class Paladin, seed 6140, tapskip default(2), started 2026-12-18T00:10:47Z (RUN.txt), rc 0, run branch `agent/nightF` (ledger).
- Run label: ledger `run_label "Earned"`, `setup "EARNED"`, results.json tags `["EARNED"]`. label_basis (results.json): gear_decisions true, gear_score true, seed_registered true, tree_clean true, on_main true, source git. `writes_after_start 0` (ledger) and assert `no_writes` ok, got "writes after start: 0". The `official.label` is empty by design ("not an official row"); seed_spent true, code_on_main true.
- Verdict GREEN: assert `boss_killed` ok; the run stopped on `boss_killed + 90 s`.
- Command lines: RUN.txt holds only the fields above (tip, engine, bin, row, class, seed, tapskip, start, rc); run.log starts with "d2dslot: got slot 4" and the split-capture lines (label EARNED). The agentrun/andyrecert command line itself is not in the run dir (U); the launcher is the lane-lab night launcher (S, handoff), arm F, agent `andyrecert-F`.

## The kill (V, `out/*.bot.log` unless noted)
- results.json: virtual_min 415.67, wall_sec 3442, budget_min 4000, speedup 7.25, load 27.7 to 26.2, clvl 17, area 1 (town) at the end, life 97%.
- Kill line (bot.log line 166506): `killtime monster=Andariel area=37 total=3.4 cast=2.8 wait=0.6 walk=0 state=clearing`, 2026-12-17 20:09:15 local. Area 37 is Catacombs Level 4. `boss view: unique` shows Andariel at 100% life repeatedly while the hero cleared adds around her, then the kill.
- Boss run line (166577): `boss=Andariel killed=true loot=12 elapsed=4m48s bossMaxLife=1024`, phases `stage, restock-visit, outer-clear, hold-ring, pull-hold, locate, attack, hazard:adds, attack, hazard:adds, attack, hazard:adds, attack, loot`. Notes: restock visit with 4 antidotes of 4 and 6 of 6 potions (life 65%), three ring-clear passes back to the stage point.
- Before the kill: `combat staged: retreat line crossed, back to the boss runner` at life 44% with 20 hostiles (166494), i.e. the retreat line fired once and the runner went back in.
- Loot (166576): "17 seen, picked 12, skipped 5 ... gold +268"; area summary 4 min, 33 kills, lifeLost 413.
- Quest: `quest board: accepted sisters_to_the_slaughter/andariel` at 20:08:33; after the kill `auto-finish sisters_to_the_slaughter/andariel: the quest reads done, the stale run was closed` (166583). The hero then made a town trip "merc dead, revive due (gold 27249, need 1130)" and shut down in town. Final quest-state word 3 reads 32846 (results.json), U for its decoding.
- Entry to Andariel: clvl 17, life 183/252, potions 16, gold 3075, tome 1, merc none (`road: entry area=37` line). The merc was dead at the kill (the boss line and town-trip reason), so the kill was not merc-carried (V for dead at the end; the merc state during the 4m48s fight is U).

## What this pin has that the old pin lacked
Change list (S: brief and lane handoffs; I did not re-diff the code): flips tomeFirst, kit gates relaxed (Andariel kit = 1 potion, no torso armour), revive merc after kit, junk-sale economy, beltTrigger; auraA aura fix; buildsel (start build reaches the allocator); brokehero2; ignorerace. The old-pin arm X ran SL as knobs only and its own ARM.txt lists the non-switchable gaps (tome-before-potions, Andariel kit gate, revive every visit, build selection) (V: `day-2026-12-17-X/ARM.txt`). Old-pin control A ran pin `c7ac8b73...` (V: `A/ARM.txt`).

Per-run evidence (V: `python3 -I ~/.cache/tick/runstats.py <run dir>`, read at 2026-12-18T01:13Z):

| run | pin | clvl | kills | deaths | aura min on / total | merc alive at zone entries | Andariel boss runs | note |
|---|---|---|---|---|---|---|---|---|
| F 6140 | 6c033f5 | 17 | 3646 | 1 | 411 / 414 | 74% of 296 | K1 (first) | finished, GREEN |
| F 6120 | 6c033f5 | 17 | 3860 | 6 | 436 / 437 | 83% of 306 | none yet | still running, game minute 440 (bot.log) |
| F 6141 | 6c033f5 | 17 | 3946 | 3 | 453 / 457 | 81% of 276 | none yet | still running, minute 458 |
| F 6142 | 6c033f5 | 17 | 3532 | 0 | 382 / 386 | 82% of 235 | none yet | still running, minute 387 |
| X 6123 | e60b0d8 | 17 | 18379 | 45 | 0 / 3716 | 26% of 2188 | 41 attempts, 0 kills (best Andariel life 75%) | stopped (rc 3) |
| X 6121 | e60b0d8 | 17 | 17430 | 68 | 0 / 3952 | 37% of 2052 | none reached | stopped (rc 3) |
| A 6122 | c7ac8b7 | 15 | 6432 | 11 | 0 / 967 | 18% of 628 | none | stopped by coordinator as VOID control reading |

Reading (V for the numbers, interpretation U): on the old pins the aura was never on (0 minutes, thousands of aura-off-in-inventory minutes); on the F pin it is on in 99 percent of minutes in all four Paladins. Merc alive at zone entry is 74 to 83 percent against 18 to 37 percent. Deaths are 0 to 6 at clvl 17 against 45 to 68 for the old long runs (those ran about 4000 game minutes, F runs 390 to 460, so deaths per hour are the fairer comparison, not computed here). Corpse retrieve in 6140: one death, retrieved (runstats `retrieve=True: 1`). Treatment-arm Paladin 6102 (earlier pin, 1953 vmin, 29 deaths) is the previous single kill (V: treatment doc table): this kill is about 4.7 times faster in game time with 1 death instead of 29.

## What this does not prove
- One kill, one seed, Normal Act 1, no repeat. The other three F Paladins had not reached Andariel at the time of reading (game minutes 387 to 458), so 1 of 1 finished F Paladins, not 1 of 4 judged. Wilson 95 percent interval for 1 of 1 is about 21 to 100 percent (formula only): no information about the rate.
- G1 needs 8 of 10 per class; this is 1 on the Paladin side and 0 on the Sorceress side (Sorceress F arms were stopped for a wrong build row, S handoff).
- It does not say which of the flips caused it: all changed together against a different pin, with no single-change arms. The aura and the merc being present are correlated with the kill, not isolated as causes.
- Wall time 3442 s is at a host load of about 27 (pace 7.2); it says nothing about real-time speed. The merc was dead at the end, so the merc's role in the fight is U.
- Normal only; no Nightmare or Hell claim. Not a statement about other seeds or the Sorceress build.

## Decision implied (owner order, 2026-12-17)
The owner's success test for the SL alignment was "Paladin kills Andariel Earned, writes after start 0" (V: `day-2026-12-17-X/ARM.txt`). It is met once. The aligned setup is already the main default, since the flips merged (S: handoff), so no switch is needed; keep it, and do not file a decisions line until replication reads (S: handoff plan, 2 or more kills). Proposed text for the coordinator, not written here: "The SoloLeveling-aligned setup (pin 6c033f5d1 and later) is the default for Paladin Andariel recert; first earned kill seed 6140."

## Next steps
1. Read F Paladins 6120, 6141, 6142 when they reach Andariel or the cap.
2. Replicate on PIN-G Paladin seeds 6143 to 6147 (S: handoff plan; 6143 default, 6144 with drink 75).
3. Drink-75 arm: `D2SCEN_KNOBS=combat.drinkLifePct=75` on two G Paladins versus defaults.
4. Sorceress arm on `sololeveling_sorceress_start` (the F Sorceress arms used the wrong row and were stopped).
5. A fresh Paladin seed batch (S: seeds-pal2 pending, 6160 to 6169) for the 8-of-10 count; kills only count on unspent registered seeds.
