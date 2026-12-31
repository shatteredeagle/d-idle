# Ammo cost of Multiple Shot and Strafe (card ammomulti, TASK-76255)

> status: current (2026-12-31). Closes the open U D2 of [decomp-row26-trace.md](decomp-row26-trace.md). Docs only; no game, no emulator run (an oracle is planned below, not built).

## Verdict: FINDING (one d2d deviation, no PR candidate yet)

1. Multiple Shot spends ONE ammo point per USE, not per arrow (V read; I for "per use" as run, no emulator differential yet). The N arrows come out of its do function, which never touches the quiver.
2. Strafe spends ONE ammo point per USE too, taken in its start function after the target count is stored; its do function shoots the queued arrows with no spend (V read).
3. d2d spends once per use for Multiple Shot (matches), but spends NOTHING for Strafe and does not refuse a Strafe at 0 ammo (V read of d2d). That is deviation D1.
4. No PR candidate: the proof bar (a differential of at least 100k cases or exhaustive, before > 0, after 0) is not met; the oracle is a plan below.

## Q1 Multiple Shot (skill 12, srvstfunc 4, srvdofunc 8, decquant 1; D, Skills.txt of the patched stack)

- The do wrapper FUN_0056f7f0 first runs the per-skill do function through the table at 0x7322b0 (call at 0x56f968). The table entry for do 8 is 0x5db410 (V read, from the PE image).
- FUN_005db410 (Multiple Shot's do): creates the arrows itself with FUN_0059fa30 (the missile spawn) in three counted loops (0x5db5ec, 0x5db623, 0x5db65c): the two outer groups and the middle group, N in total, stepped along the line to the target. It calls neither FUN_0056ecb0 nor FUN_0056c3f0, so it spends nothing (V read; the only calls in the function are listed in the scratch disassembly: 56d2c0, 646ca0, 6488c0, 648900, 56d370, 56d3b0, 623c60, 681ef0, 59fa30).
- Back in the wrapper: when the unit is a player or monster (flag [ebp-0x14] = 1, set at 0x56f858) and the skill's flag byte tests against mask [0x6ce268] (decquant, 0x56fa84), FUN_0056c3f0 runs ONCE (0x56fa8e), then the missile-count callback FUN_00646ca0. There is no loop around it: the spend is outside the arrow loops (V read).
- The wrapper's own default missile branch (FUN_0056ecb0 at 0x56fa29, FUN_0056ee90 at 0x56fa15) is called with the spend-ammo argument pushed as 0 (0x56f9fd), so the decquant call at 0x56fa8e is the only spender for the generic rows (V read).
- Result: N arrows (calc1: 2 at L1, 11 at L10, 21 at L20, capped 24, S skamazon-trace.md Q3) cost 1 ammo point per use. Fire Arrow and the other decquant rows also cost 1 per use (one missile each, so per use = per missile for them).
- Gate not read: the wrapper only reaches 0x56fa51 when its argument [ebp+0x10] is non-zero (0x56fa47); what sets it is U (I: the "pay now" flag the action frame passes, as in sk-mana-trace.md).

## Q2 Strafe (skill 26, srvstfunc 8, srvdofunc 12, decquant empty = 0; D)

- Start function FUN_005dacd0 (V read): first FUN_0056c4e0 (the ammo check of row26 Q2); an answer of 0 runs FUN_00580310 / FUN_00580380 and the start returns 0 (0x5dad11..0x5dad37), so Strafe is refused at 0 ammo like every bow skill. It then counts the monsters within aurarange, clamps to calc3..calc1, stores the count and the first target (FUN_00644560 / FUN_005445a0 / FUN_006445e0), and its LAST act is FUN_0056c3f0 (0x5dae1d): one ammo point.
- Do function 12 FUN_005dba40 (V read, 186 instructions): spawns one arrow per call with FUN_0059fa30 (0x5dbbd2) and picks the next target (FUN_0056bd10); its calls contain no FUN_0056c3f0 and no FUN_0056ecb0. The decquant column is empty for Strafe, so the wrapper's spend does not apply either (D).
- Result: Strafe costs 1 ammo point per use whatever the number of arrows (up to calc1, 10 at L10..L20), taken at the start, and needs 1 point before it starts (V read).
- FUN_005daa40 (0x5daaa8) is a different function: a stat-0x2d chance test with an RNG roll then FUN_0056c3f0; not Strafe's (meaning U, not traced: it is not in the Strafe or Multiple Shot path).

## Q3 d2d (psi29a/d2decomped main, read only)

- `Fight::needs_ammo` (components/game/fight/missiles.cpp:182-188): true for the plain attack with a shooting weapon, `skill.decquant`, Throw / Left Hand Throw, or `srvstfunc == kCheckAmmo` (start 4).
- `Fight::fire(skill, now_ms)` (fight.hpp:1109-1110): `if (needs_ammo(skill)) spend_ammo();` once, then fires the fan: Multiple Shot spends 1 per use. Matches game.exe (V read both sides).
- Strafe: decquant 0 and start 8 (kStrafe), so `needs_ammo` is false; the cast path (missiles.cpp:810-816) sets `strafe_left` and calls `strafe_shot` (missiles.cpp:701-716), which calls `launch` and never `spend_ammo`. The start check at missiles.cpp:460 (`needs_ammo(*skill_row) && ammo_index() < 0` refuses) is also skipped, so d2d lets a bow Amazon Strafe with an empty or no quiver (V read).
- Prior work: `gh pr list --repo psi29a/d2decomped --state all --search ammo` (read only) finds #581 (replenish / out of ammo), #899, #127, #161, #232, #1400, #1436 (open: ammo pick and a caster's light). None mentions Strafe or the per-use spend of a multi-arrow skill (the titles; the diffs were not opened: U).

## Deviations

- D1. Strafe: game.exe takes 1 ammo point at the start (FUN_005dacd0, 0x5dae1d) and refuses to start at 0 ammo (0x5dad11); d2d takes none and does not refuse. Tag V read both sides. Differential: none exists; buildable (below).
- D0 (match, for the record). Multiple Shot: 1 per use both sides (V read).

## Oracle plan (not built; no tools/ file written under this card)

A `sk_ammo` cell in the SKMANA style: a type-0 unit with slot 4 a bow, slot 5 a quiver `aqv` of quantity N (N = 1, 2, 10, 350); hook the stat getters/setters (FUN_00625480, FUN_00627260), the inventory finders and the missile spawn FUN_0059fa30 (count calls); run (a) the wrapper FUN_0056f7f0 with the Multiple Shot row and 2..24 arrows (expect spawns = calc1, quantity after = N - 1), (b) FUN_005dacd0 then FUN_005dba40 repeatedly with the Strafe row (expect quantity N - 1 after the start, none per arrow; N = 0: start returns 0). d2d side: the real `Fight::fire` / `start` driven through a test mode that prints quantity and arrows per case, same columns. Cases: N 0..3, 350 x level 1..20 x target counts 0..10 (exhaustive, small). Expected before: Strafe mismatches > 0 (d2d leaves N unchanged); after a fix (`needs_ammo` true for kStrafe start, spend at the start) 0.

## Bot effect (Amazon)

- B1. The bot has no per-cast arrow model. `gear.LowAmmo` (internal/gear/ammo.go:55-72) restocks at 40 percent of the stack (140 of 350 arrows, 100 of 250 bolts), with the live figure "about 0.7 arrow per kill" from the plain-attack bow (V live, comment at ammo.go:50-53); chores default `restock_below_pct` 20 and `quiver_min` 250 / `quiver_max` 350 (internal/plandata/chores-defaults.json:9, 12; AmmoBelowPct 20 for the town trip).
- B2. Per this trace the cost of a Multiple Shot or Strafe cast is 1 point, the same as a plain shot, so a bot that assumes one arrow per cast is right for game.exe: no empty-quiver stall comes from the multi-arrow skills. Restock thresholds (140 or 20 percent = 70 arrows) leave 70 to 140 casts of margin (I, arithmetic). Against d2d the bot can only over-restock: Strafe is free there, so a d2d soak with Strafe understates ammo use (D1).
- B3. At 0 ammo game.exe refuses Attack and every bow skill including Strafe (V read, Q2 above); d2d refuses all but Strafe. A bot that falls back to Strafe on an empty quiver would work on d2d only (combat table: internal/combat/rules.go:263 lists Multiple Shot, Strafe, Fend as Physical choices). Do not rely on it.
- B4. Mixed hand/pack reload: unchanged from decomp-row26-trace.md B1..B5.

## Matrix cells (proposed text, docs/research/sorc-skill-matrix.md has no Amazon rows)

Amazon matrix rows to add: "Multiple Shot: N arrows, 1 ammo per use (do 8 spends none; wrapper decquant once), d2d same (V read)"; "Strafe: 1 ammo per use at the start, refused at 0 ammo; d2d spends none, no refuse (D1, V read)".

## Drill recipe (lab, for the fork verbs; not run)

Per docs/forkdbg.md and docs/forkcheats.md: in the lab binary give a bow Amazon a quiver of 10, cast Multiple Shot once (read stat 0x46 of the quiver: 9 expected), Strafe once with 5 monsters in range (9 expected on game.exe, 10 on d2d), then a quiver of 0: Strafe must refuse (game.exe) / fires (d2d).

## Limits and tags

V read: the disassembly of FUN_0056f7f0, 0x5db410, 0x5dacd0, 0x5dba40, 0x5daa40, 0x56ee90 from the patched stack's game.exe image; V read: d2d main (tarball, GET only). D: Skills.txt rows (decquant, srvstfunc, srvdofunc) from the patched stack. No V run: nothing here was run under the emulator. Files read: decomp-row26-trace.md, skamazon-trace.md, internal/gear/ammo.go, internal/plandata/chores-defaults.json, internal/combat/rules.go; tools/emu/sk_ammo.py does not exist (the row26 trace only plans it).
