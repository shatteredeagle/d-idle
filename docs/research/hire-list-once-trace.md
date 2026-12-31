# Hire list built once per NPC (game.exe) vs rebuilt on open (d2d): trace

> status: finished 2026-12-31 (card hirelist2, TASK-76242, Sonnet; docs only, no game, no emulator run, nothing pushed). Verdict: **clean for the question asked** (the lists do not differ by rebuilding on open); one narrow doubt stays U (E1, the talk-join roll order in game.exe). No PR candidate.
>
> Tags: V read (read in a file named below, this card), S (an existing doc's statement, not re-read), I inferred, U unverified, J judgement. This card ran nothing: no number here is V run; the V run numbers come from the earlier packs and are marked S.

## Files read
`docs/upstream/hirepack-assessment-2026-12-23.md`, `docs/research/pr-hire-list-evidence-pack.md`, `docs/upstream/next-pack-pick-2026-12-23.md` (row 2), `docs/upstream/pack-inventory-2026-12-17.md` (row 4), listing of `tools/emu` (`hp_order.py`, `hp_recs.py`, `hrr_chain.py`; no `hp_join.py` exists). d2d main, read-only through the public API: `components/game/world/tick.cpp`, `quests/shared.cpp`, `commands.cpp`. No game.exe or disassembler is on this box (U for anything not quoted from an earlier doc).

## Q1. Does d2d rebuild the hire list on every open? NO (V read)
- `World::hire_list` (`quests/shared.cpp:508..514`): `entries = hire_lists[act]`; it re-rolls only `if none_of(entries, for_hire)`, with the comment "FUN_00577010 -> FUN_00576070". `cmd::OpenHire` (`commands.cpp:279..280`) calls it and so returns the kept list. The inventory row 4 wording "d2d rebuilds on every open" is wrong (V read; also S: the d2d test "Charsi's stock and Kashya's offers outlast their windows" in the earlier pack, there V run on an older build).

## Q2. Is game.exe's "once per NPC" the same? YES, as far as read (S)
- FUN_00576070 (0x576070) returns at once when `[rec+0x21] != 0` (0x57607a), else sets it and builds the entries (S, evidence pack Q1 / table; V read there). FUN_00577010 clears `[rec+0x21]` and calls FUN_00576070 only when no entry is offered and unhired (0x577087..0x5770c9, S). d2d's `none_of(entries, for_hire)` is the same test (I, by comparing the two descriptions).
- Granularity: game.exe keeps the flag per NPC record, d2d keeps the list per act (`hire_lists[act]`, `shared.cpp:509`). Each act has at most one hire NPC (Kashya, Greiz, Asheara, Qual-Kehk; none in Act 4), so the keys coincide (I, from the four classes in the pack; not checked against a second hire NPC in one act, there is none in the pack's table).

## Q3. When is it rolled? Same moment, one open point (V read d2d, S game.exe)
- d2d `tick.cpp:902..907`: when the player is added to the talkers of Kashya, 0xc6, Asheara or Qual-Kehk, `hire_list(act())` runs (V read). The comment cites FUN_00572c10 -> FUN_00576770 -> FUN_00576070.
- game.exe: the same call chain is stated by upstream notes (S via the 2026-12-23 assessment); the Trade-click roll at 0x578bd9..0x578c04 then finds `[rec+0x21]` set (S). Whether FUN_00572c10 really reaches FUN_00576770 on the join was never read in game.exe nor run (U). If it does not, game.exe rolls Asheara's list at her first Trade click, after her stock, and the order against another proxy-drawing vendor opened before Hire differs (the old pack's D1, 51,000 of 102,000 harness cases, S, but measured against a d2d model the assessment showed wrong).

## Deviations
| D | Rule game.exe / d2d | Tag | Differential |
|---|---|---|---|
| D1 | none found on "once vs every open": both keep the list until no offer is left | V read d2d, S game.exe | not needed |
| D2 (open) | Asheara roll moment: Trade click (if the join does not roll) vs talk join (d2d) | U | E1 below, buildable under `tools/emu` |

## E1: the one check that closes it (proposed, not run; lane-lab owns tools)
New emulator script (own prefix, not `hp_`): boot as `hp_order.py`; Asheara (class 0xfc) record zeroed with `[+0x23] = 1`; call FUN_00572c10 (0x572c10) with the hooks of `hrr_chain.py` (it already calls FUN_00576770); print the returns of FUN_00572c10, FUN_00576770, FUN_00576070, `[rec+0x21]` and the proxy seed `{s,666}` after. Then FUN_00578b30 as `hp_order.py` mode `game` does, printing its return and the seed before and after. Oracle: if the join sets `[+0x21]` and the seed does not move at the Trade call's list step, the join rolls and there is no deviation (clean confirmed, V run). If the join does not roll, rerun `hp_order.py` with the corrected d2d order (list at join, stock at Trade, second vendor) and count mismatches; only mismatches > 0 against d2d's real code, then 0 after a tick-side fix, with at least 100,000 cases, makes a PR candidate.

## Bot findings
B1: none. The bot never reads the hire list (old pack B1; merc hiring is not automated). Nothing changed.

## PR candidate
No. No d2d deviation is proven, and the only open one (D2) has no differential run; the earlier harness measured its own two call orders.

## Drill recipe (U until run; lab, not run here)
Lab binary, `docs/forkdbg.md` verbs, `--seed N`, `debug act 3`: sequence A (talk to Asheara, Trade, Ormus Trade, Hire) and B (talk, Ormus Trade, Hire); d2d's hire rows must be equal in A and B and across two Hire opens (rolled at the join, kept). game.exe is not drivable by this lane.

## Matrix and queue text (proposed)
- `pack-inventory-2026-12-17.md` row 4 and `docs/decomp-queue.md`: "P12 hire list once per NPC: d2d does not rebuild on open (shared.cpp:508, V read); no deviation; only E1 (join roll order in game.exe) open, U."
- Missing glossary terms: "talk join", "proxy stream".
