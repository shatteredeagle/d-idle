# Split snapshot, restore and automatic capture: live proof, 2026-12-03 (card splitrestore)

> status: current, ONE seed per row. Tags: V = read this run (bot log, results.json, cheats file, saved `.d2s` bytes, in the lab dir on the worker host), S = derived, U = not shown. Accelerated lockstep lab d2d `rebase-20261130-d7e6d776`, Proving Ground slots only (no live instance driven), nice 19. Follows [../splits.md](../splits.md).

## 1. Result
Capture, restore and resume work end to end (V). A fresh EARNED Paladin run was captured automatically at the Den and Blood Raven splits (lag 0), stopped at Blood Raven by the runner, and wrote a result. The Blood Raven snapshot was restored into a fresh slot with `pre.from_save` and played 240 more game minutes. One of the hand-copied earned snapshots was restored the same way and also works. Not reached: Smith (no earned Paladin gets there, section 6) and a restore of the Smith or Andariel split.

## 2. Setup (V)
- Source row `loadout.splitsrc-fresh` (copy of `loadout.paladin-andariel-board`, seed 13, fresh Paladin, label EARNED, no setup verb), run with `D2SCEN_STOP_AFTER_SPLIT=blood_raven` through `tools/agentrun.sh splitrestore -- <wrapper> ` that calls `tools/provingground/run.sh -dir <scratch> -id <row> -class Paladin -seed 13 -parallel 1`. Bot at branch agent/splitrestore (origin/main plus this card). Cold dir `D2_COLD_DIR` is not mounted on the worker host: the runner printed `root .../d2d-lab/splits-cold (fallback (cold dir not mounted))` and used the lab dir. Nothing in the repo.
- Resume rows `loadout.splitres-br` (key `loadout.splitsrc-fresh_paladin_13__blood_raven`, seed 21) and `loadout.splitres-hand` (key `earnedandy-seed13__blood_raven`, seed 22): `pre.from_save`, `PG_HERO_CORPUS` = the snapshot root, tap `search_for_cain` only, budget 240 virtual minutes.

## 3. Capture and early stop (V)
Runner log: `split capture ..._paladin_13__den: 5 file(s) (clvl 5, game minute 37, label EARNED)`, then `..._blood_raven (clvl 8, game minute 83, label EARNED)`, then the bot was stopped. The result file and `results.json` were written: BLOCKED "stopped by request after split blood_raven: not judged", `virtual_min` 77.5; `d2splits compare` read it (Den 37 min clvl 5, Blood Raven 83 min clvl 8, 816 kills, 0 deaths, gold 10428). Writes after start: 0. First attempt counted 2 writes: `debug quest 2 show` (ClaimRogue after Blood Raven) was classed as a write; it is a read. Fixed in `isWriteVerb` (test added), the run itself had no gameplay write (cheats file: the `runstart` line only).

Snapshot content equals the split line (V, bytes of the saved `.d2s`): Den: clvl 5, act 1 quest words `[0, 0x2001, 0, ..]`, 21 items; Blood Raven: clvl 8, words `[0, 0x2001, 0x2011, ..]`, 18 items. The hand copy of the earlier run taken "at" Den had clvl 6 (the doc said 5): hand copies lag, the d2d save verb does not.

## 4. Restore and resume (V)
| item | source snapshot (Blood Raven) | resumed hero, first state in the new slot |
|---|---|---|
| clvl | 8 | 8 (first `split` lines, `pre=true`) |
| quest words | 0x2001, 0x2011 | same (milestone lines den 0x2001, bloodraven 0x2011) |
| gold | 10428 (split line) | 10428 |
| items | 18 (`.d2s`) | `.d2s` of the staged copy: size 1179, 18 items, same hash as the manifest |
| position | town (the bot resumes in town) | `town trip` first, then the field |
| board | next quest Cain | `search_for_cain/scroll` refused as too_hard (clvl 8, recommended 11), the bot levelled, the board then ran scroll, read, stones, free_cain and report in order (taps log) |
| record | | `resumed_from loadout.splitsrc-fresh_Paladin_13/blood_raven`, `save_run corpus:..@6e3b85f6415c`, tag EARNED, GREEN, 240 virtual min, clvl 13 at the end, 0 deaths, writes after start 0 |
Hand-copied earned snapshot (`earnedandy-seed13__blood_raven`, imported with `d2splits snapshot`, lag 1): resumed at clvl 11, the same Cain chain ran at once, clvl 13 after 240 min, 0 deaths, writes 0, `resumed_from earnedandy-seed13/blood_raven`, GREEN. So hand copies are restorable once imported.
CHEATED inheritance (V, synthetic): the Blood Raven files were re-labelled CHEATED (`synth-cheated-label__blood_raven`, a label test, the hero is not cheated) and resumed 20 minutes: result tags `[CHEATED]`, `save_provenance CHEATED`, runner capture label CHEATED, `compare` prints "CHEATED (mechanics only)". Unit test for the label rule in `cmd/d2scenario/splitwatch_test.go`.
`d2splits restore -root <root> <key> lab <dir>` (new target word `lab`, runner-named `Pg*` heroes only) copied the hand-copied snapshot with matching hashes; it refuses i0, a runner-named hero on i1 to i5, and a target holding a real hero.

## 5. Compare tables (V from the bot logs; the held-out runs never wrote a results.json, so bare `.bot.log` arguments with `-label SETUP-EQUIPPED`)
`d2splits compare -label SETUP-EQUIPPED "held=<out>/loadout.pallheld-t18_Paladin_101.bot.log,...102...,...103..." "seed103-postfix=<navfix out>/loadout.navfix-t18_Paladin_103.bot.log"`; first four splits are `pre` (done in the clone), shown at minute 0.
| set | andariel seeds | min | clvl | kills | deaths | potions | gold |
|---|---|---|---|---|---|---|---|
| held 101, 102, 103 (median of those that reached it) | 2/3 | 21 | 20 | 202 | 0 | 10 | 294839 |
| 101 alone | 1/1 | 24 | 20 | 239 | 0 | 10 | 294578 |
| 102 alone | 1/1 | 18 | 20 | 165 | 0 | 10 | 295100 |
| 103 (pallheld, before the nav fix) | 0/1 | - | | | | | |
| 103 post-fix (navfix run) | 1/1 | 21 | 20 | 231 | 0 | 17 | 291539 |
Smith is `-` everywhere (never reached). Resumed runs for comparison: `d2splits compare br=<out-resbr>/results.json hand=<out-reshand>/results.json` prints the pre splits at minute 0 and `resumed from` for both.

## 6. Findings
1. The Cain hand-in fails in both resumed runs: `quest board: search_for_cain/report parked: hand-in failed 3 times: open Akara: town: npc holds a quest reward for the player: search_for_cain` (V). So no Cain split fired and the earned route stalls at Cain; this is why an earned run never reaches Smith. Owner: a bot/town card (not fixed here).
2. `d2scenario` classed `debug quest <q> show` as a write after start; fixed (this branch).
3. Hand copies lag the split (clvl 6 against the table's 5); automatic capture is exact (`saved=true`, lag 0).
4. Resumed runs rebuild the `pre` splits at minute 0; `compare` shows them as reached at minute 0, as for any earned-save run.

## 7. Not done
Smith and Andariel snapshots, a restore on a live (i1 to i5) instance, a second seed, the cold dir path (not mounted: fallback used). A killed run (no `exec-one` end) still leaves no `results.json`; its snapshots and bot log remain, and `compare` reads the log.
