# Act 2 lab evidence audit (2026-12-20)

> status: finding (read-only audit, lens 3 of the Act 2 audit). No run, no game, no code. Tags: V read in a file or result today (path named), S secondary (a doc says so, source not re-read), U unverified or not found. Rule applied: AGENTS.md CRUTCH RULE and EARNED EVIDENCE. A cheated or setup-written hero is mechanics evidence only; only zero-write runs on a played hero count as earned.

## Bottom line

- V: No earned run has ever played Act 2. The furthest earned state is the act-hop (Andariel killed, Warriv "Go East", `Entered Lut Gholein`, split `act2_entry` saved): 3 runs (Paladin 3631, Sorceress 3620 and 3622, all 2026-12-12). Nothing earned has been recorded after that: no Radament, cube, amulet, staff, Summoner, tombs, Duriel, Tyrael, Jerhyn or Act 3 step.
- V: The only runs that played Act 2 quest steps are CHEATED-setup drills (mechanics only). They are GREEN for most steps on the Paladin and for many on the Sorceress, but none of that counts as proof that an earned hero gets there or survives it.
- V: The two earned continuation rows (`level.fresh-act2` 2800, `level.fresh-act2-nostaffx` 3800, M4, 2026-12-10) never reached Andariel (11 failed attempts, resource spiral), so they never saw Act 2.

## A. Earned runs (zero setup writes, `writes after start: 0`)

| name / row | date | bot commit | class | seed | label | writes after start | how far | clvl | deaths | end |
|---|---|---|---|---|---|---|---|---|---|---|
| `level.fresh-act2` (M4, job 20261210-170614-28f983-81a7c9) | 12-10 | 362e2fcbc (V jobs.txt), engine shipped e882f88b | Paladin | 2800 | EARNED, cap 6000 vmin, no stop_on | 0 (S act2-earned-2026-12-07; no results.json found) | Act 1 only; Andariel never killed; 3 failed boss runs (S m4-act2-andariel-stall) | 14 early, 18 later | 4 (V stall doc) | Loop: `needs_gold_farm`, chicken at 4% life in her room; no final result found (U). Coordinator advised cancel |
| `level.fresh-act2-nostaffx` (M4, 20261210-170720-29f55b-687cd4) | 12-10 | 362e2fcbc | Paladin | 3800 | EARNED | 0 (S) | Act 1 only; 8 failed boss runs, lowest Andariel life 48% | 18 | 0 | Same loop; no final result found (U). Seed 3801 never started |
| `act2entry.paladin.from-earned-save` (M4 job 20261212-133709-224589-388249) | 12-12 | d7e6d7769 lab line, branch not on main | Paladin | 3631 | label of hero EARNED, run Unverified | 0 (S act2-entry doc) | Andariel killed, hand-in `act1_done/sail_east`, entered Lut Gholein, split `act2_entry` saved at game min 7 | 18 | 0 | Run stopped on purpose by `D2SCEN_STOP_AFTER_SPLIT` (BLOCKED harness_stop) |
| same row, seed 3633 (~/.cache/andyrecert/act2hop-2026-12-12/paladin) | 12-12 | n/a (MANIFEST not present) | Paladin | 3633 | EARNED, Unverified | 0 (V result json) | `before_andariel` load, Andariel killed at game min 7, `act2_entry` saved | 18 | 0 | BLOCKED, stopped by SIGTERM after the split (cause signal) |
| same, Sorceress 3620 (S act2-entry doc, M4 job 20261212-133805-225774-1f8c16) | 12-12 | d7e6d7769 | Sorceress | 3620 | EARNED, Unverified | 0 (S) | Farmed to clvl 19 (game min 397), Andariel killed, Go East, Lut Gholein, split saved | 19 | 0 | Stopped after split |
| same, Sorceress 3622 (V ~/.cache/andyrecert/act2hop-2026-12-12/sorceress/out/*3622.json) | 12-12 | n/a | Sorceress | 3622 | EARNED | 0 (V assert `no_writes` ok) | Andariel killed (Fire Bolt), `Entered Lut Gholein` 9 lines, area 40 at end | 19 | not read | GREEN at 720 vmin (game minute 225 at split) |
| 29 Andariel-only EARNED GREEN rows in `night-2026-12-18` and `night-2026-12-18-L` plus `night-2026-12-16.run1` (V results json: Paladin `level.fresh-andariel-b[-recert|-dmgfix]` seeds 3000-3005, 6102, 6120, 6140-6147, 6160-6165; Sorceress `level.fresh-andariel-sorc-b` 3006, 3007) | 12-16 to 12-18 | pins differ per arm (e.g. c7ac8b73, d37f3e38, 4a031b73, 58da71a7; V ARM.txt) | Paladin 27, Sorceress 2 | many | EARNED | 0 in all 29 (V) | Andariel kill only (rows have `stop_on` the kill); never Act 2 | 17 to 19 (S slecon-reconcile) | not tallied | Stopped at the kill by design. Paladin 6144 and 3005 are RED despite a kill (other assert) |

Not Act 2: the other ~70 results under ~/.cache/andyrecert (VOID 42, RED/no kill 26, BLOCKED 1) are Andariel-recert runs that did not kill. The live arms RK6186C RK6172C RK6174C RK6175C RN6178 RN6179 RN6180 are Sorceress `level.fresh-andariel-sorc-b-recert` arms (V names and ARM.txt only; RK6186C RUN.txt shows `rc 3`); I read nothing further and they are Andariel rows, so no Act 2 content.

## B. CHEATED-setup drills (SETUP verbs; mechanics only, never earned evidence)

All `writes after start: 0` (no_writes assert green) but the hero is set up, so Unverified or CHEATED, not usable for balance, survival or progress claims. Seed 11 unless noted. Source: docs/probes act2-* files named in the last column (S: not re-run today).

| step / row | class | date | result | note | source doc |
|---|---|---|---|---|---|
| assemble.stepexec (Staff) | Paladin | 11-27, 12-13 | GREEN 3/3, 2/3 | 12-13 rep3 BLOCKED by setup | act2-stepexec-drill, act2-integration |
| assemble.stepexec | Sorceress | 12-13 | GREEN 3/3 | | act2-maggot |
| duriel.stepexec (place staff, Duriel, Tyrael) | Paladin | 11-27 to 12-13 | BLOCKED 3/3 on stall x5 (11-27), then GREEN 3/3 (12-13 integration); Linux binary variants 2/3 | Tyrael door needs the fork patch (binary 29e0d578, V act2-tyrael-linux); kit has 6000 life: no balance evidence | act2-duriel, act2-integration, act2-tyrael-linux |
| duriel.stepexec | Sorceress | 12-13 | GREEN 3/3 | | act2-rerun |
| summoner.stepexec | Paladin | 12-13 | RED 0/3 then fixes, GREEN 3/3 | Arcane Sanctuary walk stall fixed | act2-summoner, act2-integration |
| summoner.stepexec | Sorceress | 12-13 | RED 0/3 (mana kit), GREEN 3/3 after fix | | act2-summoner, act2-rerun |
| cube, amulet | Paladin / Sorceress | 12-13 | GREEN / GREEN (Sorc cube BLOCKED once by setup, then GREEN) | | act2-integration, act2-rerun, act2-sorccube |
| radament.stepexec, cain.scroll, cain.read | Paladin 3/3, Sorceress 3/3 | 12-13/14 | GREEN | | act2-integration, act2-maggot |
| shaft.stepexec (Maggot Lair) | Paladin | 12-13/14 | GREEN 2/3 then 3/3 | one nav stall RED not reproduced | act2-integration, act2-rerun |
| shaft.stepexec | Sorceress | 12-14 | RED 0/3 (Maggot 62/63 bounce loop), fixed offline, GREEN 3/3 | | act2-rerun, act2-maggot |
| town, waypoints.oasis, merc.standin | both | 12-13/14 | GREEN (merc.standin Sorc RED on seed 3, row design) | | act2-integration, act2-maggot |
| labstat.sanctuary rows (gate line) | Sorceress | 12-14 | GREEN x3 | gate logic only | act2-rerun |
| Sancgate quest-word mapping | Sorceress | 12-13 | NOT verified live (BLOCKED 7 of 8) | | act2-integration |
| Necromancer Act 2 rows | Necromancer | n/a | no earned path, CHEATED only; none found run (U) | | act2-offline-results |

## C. What is proven earned, and what is not

Proven earned (V): a fresh Paladin or Sorceress reaches clvl 17 to 19, kills Andariel with zero writes, hands in Sisters to the Slaughter, takes Warriv to Lut Gholein and the split saves (6 runs of section A, plus 29 Andariel-only kills). Paladin Andariel recert is robust (Paladin kills 27 of 27 GREEN or RED-with-kill in `night-2026-12-18` rows named above, V result json count); Sorceress 2 kills at 2150 and 3172 vmin (V).

Never run earned (zero earned evidence, all Act 2 steps after the hop):
1. Lut Gholein vendor chores, Greiz merc hire (offline stand-in drill only).
2. Radament quest (chunk, kill, book).
3. Cain scroll/read, Horadric Cube (Halls of the Dead), Viper Temple amulet, Maggot Lair shaft, Staff assembly.
4. Act 2 waypoint chain, Canyon of the Magi approach.
5. Arcane Sanctuary and the Summoner (journal, `thanks_atma` record 12/13 words: S offline only).
6. Seven Tombs, placing the Staff, Duriel kill, Tyrael and Jerhyn hand-ins, `act2_done` word 0x0001.
7. Act 2 to Act 3 hop and every Act 3 to 5 step.
8. Necromancer, and any class except Paladin and Sorceress.
9. Survival: no earned hero has fought any Act 2 monster; the drill heroes had setup kits (Duriel 6000 life, 600 mana).
10. Earned clvl needs: the validation plan puts Paladin Act 2 floors at clvl 16 to 24 (Duriel life 220 first met 16 (S act2-offline-results)); the earned Paladin reaches Lut Gholein at clvl 18, so Radament to Summoner is the first unmeasured band.

Known open risks found in drills that an earned run has not tested (U): Tyrael door flakiness on the Linux engine, Arcane Sanctuary walk for non-Teleport classes, Sorceress Teleport mana in Sanctuary, Lut Gholein west-walk stall at (111..123,74..78), tomb scan "object class 152" stall, untouched waypoint 57 making the cube chunk fail (act2-rerun).

## D. What a clean earned Act 2 run needs

1. Start state: a fresh hero from the character screen (zero setup writes, `pre.hero_profile banked` only as in `level.fresh-act2`), or `pre.from_save` of the earned `*_act2_entry` split. Option b is cheaper (game min 7 for Paladin 3631 vs 456 vmin) but its snapshots are not in the corpus: `d2splits promote` refused them ("run records no writes_after_start") and no `pal-earned-act2-entry` or `sorc-earned-act2-entry` key was created (S act2-entry-2026-12-12; U whether the runner gap was fixed since, I did not check code). Without promotion the hero must be earned in the same run, adding about 450 vmin Paladin (about 35 wall min on the M4) or 1,950 to 3,170 vmin Sorceress.
2. Precondition: Andariel killed earned in the same run (Paladin rate today ~27 of 29 rows), `act1_done/sail_east` handed in (the tap list needs `sisters_to_the_slaughter,act1_done` on from-save rows; with only the first tap the board farms the Catacombs instead, V act2-entry), hero at clvl 18 or more.
3. Row: `level.fresh-act2` (Paladin 2800, `-sorc` 3804, `-nostaffx` pairs 3800 to 3803 and 3808 to 3811; registered in `data/seeds/heldout.d/act2earned.json`, `act2arm9.json`) or a new `act2.<class>.from-earned-save` without `stop_on` (needs a card; plan section 4.3 row 6). Asserts: `no_writes`, quest-word bits (U which bit per step).
4. Pin and hash: a clean tree on a commit already on origin/main (Earned label basis, docs/process/run-labels.md); engine must carry the Tyrael door patch: fork branch `didle/tyraeldoor-on-line20261209` build `d2d.tyraeldoor-line20261209-29e0d578-linuxbuild`, sha256 788d47d17015a3ebca3c46c8058e5b08513a81facff25eaf6332f05019cb3e6a (V act2-tyrael-linux), or the shipped e882f88b engine plus whatever patch merged since (U: which engine is `d2d.current` today; I did not check). Bot pin: the current origin/main (3a56f49d83 at audit time); recent arm pins in `~/.cache/andyrecert` vary per arm (e60b0d858, 58da71a73, c7ac8b73, d37f3e38, 4a031b73).
5. Record per run: `writes after start: 0` from `d2cheat ledger --since-run`, milestones (Lut Gholein, Radament, cube, amulet, shaft, staff, Summoner, Canyon, tomb, Duriel, Tyrael, Jerhyn, Act 3), clvl at each, deaths, and the log grep from act2-earned-2026-12-07. Cap virtual_min 6000, wall_min 600; the verdict is RED/censored by design, the bot log is the result.
6. Known blocker before it (V): the 12-10 Paladin earned runs looped at Andariel with gold at 22 to 26 and never reached the hop. That Andariel loop has been addressed on later pins (27 Paladin kills), so a new run should reach Act 2; the first unmeasured risk is the hero's clvl 16 to 18 against Radament/Sewers/Halls floors (floors in act2floors_test.go, S).
7. Capacity: Worker-host nights 23:00 to 07:00 EST, hidden instance, nice 19, `tools/capacity.sh --add 1`; M4 for long runs (`--bg --max 3600` per card rules). I did not start or check anything.

## E. Gaps in this audit (U)

- Final outcomes of M4 2800 and 3800 not found: no results.json, `act2run/jobs.txt` is empty, only `act2m4/jobs.txt` and the 12-10 status docs (S).
- Bot commit for `act2hop-2026-12-12` has no MANIFEST; the act2-entry doc names the engine commit d7e6d7769 only.
- act2-tyrael-rerun-2026-12-13.md (M4 Tyrael 3/3) is cited by act2-tyrael-linux but not present in docs/probes (U).
- Earlier docs (paladin-quests-long 12-02, act2-tests 12-12, act2-town-waypoints 12-13, act2-cube-amulet-triage) were not read in full; their runs are CHEATED drills by the pattern of the others (U).
- I did not read bot logs of the 29 Andariel-only runs for clvl, deaths or merc state; clvl 17 to 19 is from act2-entry and slecon docs (S).
