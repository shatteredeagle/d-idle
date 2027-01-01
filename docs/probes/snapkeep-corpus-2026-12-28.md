# Snapkeep: what the hero corpus holds after the G1 nights, 2026-12-28

Card snapkeep2 (TASK-76092), evidence for AC 2 of TASK-75898 ("after one night the hero corpus holds an Earned save for every class and milestone an arm reached; test covers a stopped (not judged) arm refused as Earned"). Read-only analysis. Tags: V = read or run in this session, S = secondary (a doc), U = unverified.

## 1. The corpus, class by milestone

Source (V): `ls` of the hero corpus on the worker host (256 entries; 7 `doorbench-*` and 1 `pal-canary-clvl20` are not Earned saves and are left out). Cells count entries named `<cls3>-earned-<milestone>[-<seed>]`. Every Earned entry has the same shape: a `set.json` whose `provenance` is `lab-played` and whose `source` reads "promoted from splits snapshot ..." (V: read on `ass-earned-den-129388`).

| class (prefix) | den | cain | blood-raven | countess | smith | before-andariel | andariel | act2-entry | clvl |
|---|---|---|---|---|---|---|---|---|---|
| Sorceress (sor, sorc) | 10 | 8 | 10 | 9 | 1 | 8+1 | 0 | 1 | 2 (clvl20, clvl21) |
| Paladin (pal) | 14 | 11 | 14 | 4 | 0 | 3 | 2 | 1 | 0 |
| Barbarian (bar) | 4 | 4 | 4 | 4 | 0 | 7 | 0 | 0 | 0 |
| Amazon (ama) | 3 | 3 | 3 | 1 | 0 | 1 | 0 | 0 | 0 |
| Assassin (ass) | 10 | 9 | 10 | 10 | 0 | 5 | 0 | 0 | 0 |
| Druid (dru) | 10 | 10 | 9 | 3 | 1 | 0 | 0 | 0 | 0 |
| Necromancer (nec) | 8 | 8 | 8 | 6 | 0 | 8 | 0 | 0 | 0 |

The `sorc-` entries (before-andariel 2730, act2-entry, clvl20, clvl21; one dated 2026-12-03) predate snapkeep and are hand-promoted, as are `pal-earned-act2-entry`, `pal-earned-andariel-*` and some seed 6xxx or 2xxx entries (S: snapkeep result line names 6807 as lost; U: how each old entry was made).

## 2. What the arms reached, and what the corpus holds

Arm dates (V): the snapkeep wrapper change is commit `0bd15f5a51` (2026-12-26 10:11); every G1 arm below ran after it. Each arm's `RUN.txt` carries `snapkeep: snaps kept in ...` and `snapkeep: promoted <run>__<milestone> as <key>` lines (V: read for all seven arm dirs: Sorceress, Paladin, Barbarian, Amazon, Assassin, Druid, Necromancer). So the keep-and-promote path ran live, on a real night, for every class.

| class | G1 reading (S: docs/probes) | reached | corpus holds | gap |
|---|---|---|---|---|
| Assassin | g1-assassin: 8 of 10 kills, 10 GREEN Earned | Andariel kill (V: doc) | den 10, cain 9, BR 10, countess 10, before-andariel 5 | no `andariel` save (no such slot, see below); 5 of 10 seeds have before-andariel; cain 9 of 10 |
| Druid | g1-druid: 8 of 10 kills, 9 GREEN, 1 RED | Andariel kill | den 10, cain 10, BR 9, countess 3, smith 1 | NO before-andariel save at all though 8 arms killed Andariel; countess only 3 of 9 judged |
| Necromancer | g1-necro: 8 of 8 judged GREEN, 8 kills | Andariel kill | den 8, cain 8, BR 8, countess 6, before-andariel 8 | countess 6 of 8; no andariel |
| Paladin | g1-paladin: 8 of 10 kills, 8 GREEN | Andariel kill | den 14, cain 11, BR 14, countess 4, before-andariel 3 (+ 2 older andariel) | countess 4 and before-andariel 3 of 8 judged; the two old `andariel` entries are from an earlier night |
| Sorceress | no g1-sorc doc in docs/probes (U: reading) | arms ran, 9 of 10 seeds promoted | den 10, cain 8, BR 10, countess 9, before-andariel 8 (+1 old) | the arm dir shows 129349 without promote lines (V) |
| Barbarian | no g1 doc (U) | arms 129359 to 129362 promoted; 129358 and 129363 to 129365 no promote lines (V: RUN.txt) | den/cain/BR/countess 4 each, before-andariel 4 (+3 old) | 4 of 8 arms left nothing |
| Amazon | no g1 doc (S: amazon-pace docs) | seeds 129378 to 129383 | den 3, cain 3, BR 3, countess 1, before-andariel 1 | RUN.txt shows 129378 and 129380 "promote ... refused (see promote.log)" (V); 129382 has no snapkeep lines; the refusal reason is U (promote.log not read) |

Class with no saves: none. Milestone reached but no save, for a class: Druid before-andariel (zero), and `andariel` (the kill itself) for every G1 class. The `andariel` gap is by design in the current promote step (V: the wrapper promotes the splits milestones den, cain, blood-raven, countess, smith, before-andariel, at most five per hero; the kill is not a splits snapshot, S: card result "up to five (one per milestone)"). Whether a post-kill save is wanted is a decision for the card owner (U).

## 3. The test

Command (V, run in this worktree, rc 0, 55 `ok`, 0 `FAIL`, last line `all ok`): `bash tools/provingground/andyrecert_drain_test.sh`. It needs no game and no worker-host tool; it starts fake run commands only.

Cases that cover the AC (V, test lines 92-137):
- `ok   run without results.json: snaps kept, nothing promoted` is the stopped (unjudged) arm: no results.json, the fake promote command is never called and RUN.txt says "run not judged".
- `ok   run killed (rc 5, results.json present): not judged, nothing promoted`.
- `ok   capped run, ledger writes 2: not promoted` and `capped run, no ledger: not promoted` (deliberate stop with writes or no ledger).
- `ok   capped run, ledger writes 0 and Earned: promoted` and `judged run: promote called per milestone with -root, -ledger and the corpus key pattern` are the positive cases; `a refused promote is logged, the run result stays rc 0` covers the refusal.

## 4. Verdict on AC 2

PARTLY MET (V).
- Met: one night after the change, the corpus holds Earned, lab-played, promoted saves from every one of the seven classes, for den, cain, blood-raven, countess and (for six of seven) before-andariel; the stopped-arm-refused-as-Earned test exists and passes.
- Not met, "every class and milestone an arm reached": Druid has no before-andariel save although its arms killed Andariel; countess and before-andariel counts are well below the number of arms that passed them for Paladin, Assassin, Druid and Necromancer (so a milestone was reached with no save kept, cause U); Amazon has two refused promotes whose reason was not read (U); no class has a post-kill `andariel` save.
- Next step for a card (not done here): read `promote.log` for the Amazon refusals, find why before-andariel and countess saves go missing on arms that reached them (a splits snapshot not taken versus a promote refused), and decide whether the Andariel kill needs a milestone of its own.
