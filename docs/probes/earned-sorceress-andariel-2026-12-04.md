# Earned Sorceress to Andariel (card earnedsorc, 2026-12-04)

> status: INFORMATIONAL, runs STOPPED BY THE OWNER (2026-12-04, slots needed for staged-tier chains; unkitted earned runs are never quality gates). No verdict, not a gate. Tags: V = read from lab logs on the worker host (lab dirs `sorcheld/out-clone` and `earnedsorc/out`), S = derived, U = not shown. Follows [andariel-heldout-sorceress-2026-12-03.md](andariel-heldout-sorceress-2026-12-03.md) section 2.

## 1. Seed 7 evidence (exploratory, read-only verification)
Run `loadout.sorcheld-clone`, seed 7, fresh Sorceress, default energy build, `pre.hero_profile banked`, goal `reach:21`, knobs `quests.board 1` and `resource.pointsDecisions 1`, board taps `den_of_evil,sisters_burial_grounds` (no boss tap). Bot commit 7773941c9.
- EARNED (V): the cheats file holds the `runstart` marker, then only two `debug quest 2 show` lines at the very end (a show verb in the command journal, logged as accepted verbs after the start; it displays quest state, it does not set it; the stop time 21:56 matches the wall cap). No gear tier, no clone, no stat or item verb. First minute line: clvl 1, xp 264, worn weapon only. Worn set at the end: weapon plus one more item, no torso. The runner status is BLOCKED (cut by the wall cap, not judged), tag EARNED.
- Which path (V): not a board boss run. `boss run` appears 0 times in the log. The leveler goal was `reach_level`; its planner line `Catacombs 4: Andariel (boss.andarielMinLevel, default 17 without a merc, 15 with; humans kill her at clvl 14 to 18)` ran `clear:37` repeatedly from clvl 14 (18:33 EST). The act gate (`gate_torso`, `gate_level` 21) held the board back the whole run, as it would for any torso-less hero.
- The kill (V, line 445750, 20:09:00 EST): `combat kill monster=Andariel class=156 boss=true xp=1036 last_skill=Charged Bolt`, state `clearing`, area 37, hero clvl 18, 2 deaths in total (none close to the kill), potions used 1383 so far, game minute 1408 (minute-line count), 13202 kills. In the same second `memory quest words` shows `sisters_to_the_slaughter=0x201a` (it was 0x0018 since 18:33; 0x2000 is the done bit). The earlier `0x0008` to `0x0018` is the quest being entered at clvl 14.
- Real Andariel (V): class 156 is Andariel, `boss=true`, xp 1036, quest word to done in the same second. S: consistent with the later board answer `Sisters to the Slaughter has no ready chunk (already done)` in the 101-103 runs that started from the clone.
- Caveat (V): the first clone run used the `act1` leveling rule that clears Catacombs 4 once the hero is clvl >= 17 (planner level 18 here), and the kill happened with the hero at 52 percent life under potions (reflex drinks in the preceding second), so it was close. Seed 7 is one seed, exploratory.

## 2. Seeds 401-403 (pre-registered in `data/seeds/heldout.json` key `sorceress_earned`, commit 570b64e35, before any run) - PARTIAL, INFORMATIONAL
Row `loadout.earnedsorc` (copy of the Paladin board row in a scratch dir, fresh Sorceress, default build, `reach:30`, `quests.board 1`, taps `den_of_evil,sisters_burial_grounds`, `boss.retreat` default 0 = off), lab d2d `rebase-20261130-d7e6d776`, `-parallel 3`, nice 19, bot at origin/main 7 hours old at start. Label EARNED, `writes after start`: the cheats file of each seed holds only the `runstart` line (V). Started 08:00 EST, stopped by the owner at about 12:40 EST (about 4.7 h wall of the 8 h cap), no Andariel kill.

| seed | game min | clvl | deaths | potions used | Andariel seen | `boss run` lines | quest word |
|---|---|---|---|---|---|---|---|
| 401 | 1175 | 18 | 0 | 1274 | 0 | 0 | 0x0018 (entered, not done) |
| 402 | 1150 | 18 | 0 | 1014 | 0 | 3 | 0x0018 |
| 403 | 1230 | 18 | 1 | 1270 | 0 | 0 | 0x0018 |
(Game minute = count of `minute` log lines; V. Pace about 4.5 game minutes per wall minute with 3 runs in parallel.)
- Splits captured while live: den of evil (clvl 5, game min 59) and Blood Raven (clvl 9, game min 119 on 402), label EARNED, under the lab splits-cold fallback; `d2splits compare` not run (runs stopped before results).
- All three planned `clear:37` (Catacombs 4, "Andariel ... humans kill her at clvl 14 to 18") many times (118/140/158 planner lines) and entered it (quest word 0x0008 to 0x0018 on each), but at clvl 18 after about 1100 game minutes none logged a monster `Andariel` in sight. In seed 7 the kill came at clvl 18 at game minute 1408 after the same planning pattern, so the three runs were stopped on the way, not shown to fail.
- Act gate (V, last `act gate unmet` line): `gate_torso: have no body armour on` in all three, plus `gate_level` 3 / 2 / 3 levels short of 21 / 20 (402 had a merc) and flapping `gate_potions` (5 of 6). As for seed 7 and the earned Paladin, the board would never start Andariel; only the leveler's plain clear can kill her.
- Not obtained: kill, clvl at kill, kill path per seed. Pass rule not tested; `heldout.json` status stays `stopped`.

## 3. Findings
1. Seed 7's kill is real and earned (section 1) but exploratory and by the leveler, not the board; the three held-out seeds are in the same state as seed 7 was at game minute about 1100 (clvl 18, Catacombs 4 planned), no contradicting evidence.
2. Earned Sorceress has no board path to Andariel as long as `gate_torso` holds (no earned body armour); unchanged from the Paladin finding.
3. To finish, the three seeds could be resumed from a fresh start only (no save of the live runs was kept); needs about 5 wall hours at 3 parallel.
