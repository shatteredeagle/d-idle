# Hire-list (Asheara) roll order: pack assessment, 2026-12-23

> status: current (card hirepack2, 2026-12-23, Sonnet; docs only: no build, no game, no emulator run, nothing pushed or posted). Verdict: **NO PACK as claimed**. The old pack (`docs/research/pr-hire-list-evidence-pack.md`) modelled d2d wrongly: it missed that d2d, like game.exe, rolls the list at the talk start. One cheap emulator check (plan below) decides whether any deviation is left; until it runs, nothing here may be cited as a deviation.
>
> Tags: V read (read in the file named, this card), S (another doc's statement, not re-read in game.exe), U unverified, J judgement. This card ran nothing, so no number here is V run; the V run numbers quoted from the old pack are its own.

## Files read

`docs/research/pr-hire-list-evidence-pack.md`, `tools/emu/hp_order.py`, `hp_compare.py`, `hp_run.sh` (this checkout), `docs/emu-image.md` ("Harness lesson: record and print the function return"), `docs/upstream/next-pack-pick-2026-12-23.md`, `docs/contracts/upstream-pr.md` (differential requirement), `docs/research/merc-hire-reader-2026-12-11.md` (callers of FUN_00576770). Upstream, read through the public API at main `4c5eb09c`: `components/game/world/commands.cpp`, `quests/shared.cpp`, `quests/act3.cpp`, `tick.cpp`, and the upstream notes `docs/research/re/town-npcs.md`, `quests-act1.md`. Saved emulator outputs of the old run on the worker host's scratch (`ord_game.txt`, `ord_d2d.txt`, 102,000 lines each; I looked at line counts and the `none` marker only).

## What the old pack claims (V read of the pack)

D1: game.exe rolls Asheara's list at her first Trade click (FUN_00578b30, 0x578bd9..0x578c04), d2d "at the hire open"; 51,000 of 102,000 emulator cases differ where a proxy-drawing vendor (Hratli, Ormus) is opened between Trade and Hire. Game side V run, d2d side "V read", and the d2d column is a model: game.exe functions called in the order the pack believed d2d uses (`hp_order.py` mode `d2d`).

## Finding 1: the d2d model is wrong (V read)

The pack's Q3 says d2d rolls the list only at `cmd::OpenHire` (commands.cpp:236) or in `kashya_merc`. d2d main also rolls it earlier:

- `World::tick` (`tick.cpp:836..840`): when a player is added to the NPC's talkers, `if (joined == Join::added && contains(kHireNpcs, npc.hc_idx)) hire_list(act());`, kHireNpcs = Kashya, 0xc6, Asheara, Qual-Kehk. The comment cites FUN_00572c10 -> FUN_00576770, "FUN_00576070 once, its +0x21".
- So in d2d, talking to Asheara rolls her list BEFORE any Trade or Hire click. The pack's table row "Trade click: d2d stock only; list at the Hire click" is not d2d's order. d2d's order for sequence A (talk, Trade Asheara, Trade Ormus, Hire) is: list, Asheara stock, Ormus stock.

## Finding 2: upstream says game.exe does the same, which would remove the deviation (S, U in game.exe)

`quests-act1.md` (line 1177) and `town-npcs.md` (line 253..262) state: a player joining an NPC's talkers, FUN_00572c10, calls FUN_00576770, which runs FUN_00576070 for the four hire classes while `[rec+0x21]` is clear. The old pack read FUN_00576770 only as "the hire menu" (it is reached from the C->S 0x38 request too, `merc-hire-reader-2026-12-11.md` line 23). If the join path calls it, the list is rolled at the talk start in game.exe, `[rec+0x21]` is then set, and the Trade-click roll at 0x578bd9 finds FUN_00576070 returning at once (0x57607a). Both programs then roll: list at talk start, then stock at Trade. Same order, no deviation. This is S from an upstream note; I did not read FUN_00572c10's call to FUN_00576770 in game.exe (U: no game.exe or disassembler on this box).

A Trade click needs an open talk, so the join always comes first in real play. The Trade-click roll the pack found (V read, V run for the function) is then a path that the real game does not reach with the flag clear. J.

## Finding 3: the harness has the omit-the-earlier-call defect (V read)

Same class as the pierce refutation (docs/emu-image.md lesson), in the opposite direction: `hp_order.py` mode `game` calls FUN_00578b30 directly with the record zeroed (`[rec+0x21] = 0`, set by `e.mu.mem_write(rec, bytes(0x80))`), so it never runs the talk join that, per Finding 2, sets the flag first. It also prints no return values: FUN_00578b30, FUN_00576070 and FUN_00576980 returns are dropped, so a "did not roll" case is indistinguishable from "rolled the same". The 51,000 diffs measure the harness's two call orders, not game.exe against d2d. The numbers themselves are not wrong as arithmetic (V run, pack), they answer a question nobody asks.

Smaller notes: the `none` control (0 of 25,500) and the Alkor control are equal in both modes; the saved outputs contain no `|| none` line (V read: grep count 0 in both files), so the lists were built. That Alkor's stock moves nothing is I (his lines are equal in both orders), not read.

## Finding 4: player impact (J)

Even if the order differed, the effect is which numbers the shared proxy stream gives to the next vendor or the list: same distribution, different draw, visible only in a map-seed-matched side by side of two vendors. No bot decision reads it (old pack B1). The upstream fidelity value is a seed-faithful stream; no maintainer request for it is known to this card (U).

## Verdict: no pack

Reasons: (1) the d2d side of the claim was a model and the model is wrong (Finding 1); (2) the game side's premise (list rolled only at the Trade click for Asheara) is contradicted by an upstream note that the talk join rolls it (Finding 2, unverified in game.exe); (3) the harness does not run the real call sequence and drops returns (Finding 3); (4) no player impact (Finding 4). The contract needs a differential before and after with mismatches > 0 against d2d's real code (`upstream-pr.md`); with the corrected model the expected count is 0, so there is nothing to fix.

Consequence for the queue: P12 should read "no deviation expected (d2d rolls at the talk join like game.exe, S); open check E1" and drop out of the ranking (row 2 of `next-pack-pick-2026-12-23.md`).

## Evidence plan, only to close the doubt (card to lane-lab, not run here)

E1 (emulator, one hour, decides): in `tools/emu`, a new `hp_join.py` (the hp prefix is taken; own file). Boot as `hp_order.py` does. For Asheara (class 0xfc) with the record zeroed and `[+0x23] = 1`:
1. Call FUN_00572c10 (the join, 0x572c10) with hooks for what it touches (the talker list, FUN_00535060, FUN_00543d10, the message sends; copy the hooks of `hrr_chain.py`, which already calls FUN_00576770). Print the return of FUN_00572c10, of FUN_00576770 and of FUN_00576070, and `[rec+0x21]` and the proxy seed after.
2. Then FUN_00578b30 as `game` mode does, print its return and the proxy seed before and after.
Pass criteria: if FUN_00572c10 sets `[+0x21]` and the proxy seed does not move at the Trade call's list step, Finding 2 is V run and the pack is dead (D1 withdrawn). If the join does NOT roll, D1 stands for game.exe, and the d2d side then differs the other way (d2d rolls at the join, game.exe at Trade): rerun `hp_order.py` with the corrected d2d model (list FIRST, then stock, then second vendor) and count.

E2 (only if E1 shows a deviation): the d2d-side run the old pack asked for, an Act 3 World test (`tests/game/test_game.cpp` builds only Act 1): `OpenTalk{Asheara}` via the tick path, `OpenTrade{Asheara}`, `OpenTrade{Ormus}`, `OpenHire`, printing the same line format; oracle = the corrected `game` lines. Fix would be a tick-side change, a different one-liner from the pack's draft. Then the usual pr_guard, 100,000 cases and the Opus verifier.

Drill (U until run, lab): `docs/forkdbg.md` verbs on the lab binary, `--seed N`, `debug act 3`: sequence A (talk to Asheara, Trade, Ormus Trade, Hire) and B (talk, Ormus Trade, Hire): d2d's list must be equal in A and B (it was rolled at the talk). game.exe is not drivable by this lane.

## Bot findings

None (the bot never reads the list; old pack B1).

## Matrix and shared-file text (proposed)

- `docs/research/pr-hire-list-evidence-pack.md`: add a banner "Q3 and D1 superseded by `docs/upstream/hirepack-assessment-2026-12-23.md`: d2d also rolls at the talk join (tick.cpp)".
- `docs/upstream/next-pack-pick-2026-12-23.md` ranked table row 2: replace with "P12: no deviation expected; assessment 2026-12-23".
- Missing glossary term: "talk join" (a player added to an NPC's talkers list, FUN_00572c10).
