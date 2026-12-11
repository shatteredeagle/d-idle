# decomp71: the per-skill cap when spending a skill point, game.exe vs d2d vs our bot (2026-12-10)

> status: current, 2026-12-10 (card decomp71, Sonnet, docs and tools/emu only: no game, no Go change, no fork change, nothing pushed or posted). Model traces: docs/research/decomp58c-duriel-hf-verify-2026-12-10.md (oracle starts at the real entry), verify-skmana.md.

Tags: **V run** game.exe's own code run under the emulator and compared byte for byte; **V read** disassembly read (capstone over the emulator's loaded image); **D** from the MPQ tables; **I** inferred; **U** unverified.

## 0. Verdict

**game.exe 1.14d enforces the cap, on the server, and the comparison is `clvl >= reqlevel + points held`.** A point goes into a skill only while the character level is at least the skill's reqlevel plus the points already in it, so the nth point (n counted from 1) needs `clvl >= reqlevel + n - 1`; one new point per level past reqlevel, the kolbot rule `points <= clvl - reqlevel + 1`.

- **d2d is right** (upstream main `rules::can_learn`, fork `rules.cpp:1513`): `clvl < class_skill.req_level + points` refuses. 0 mismatches of 2,169 cases against game.exe, 700 of them accepted (V run). **No deviation, no PR candidate.**
- **Our bot is wrong.** `internal/points/points_test.go:150`, `internal/points/legal.go:117`, `internal/skilltree/skilltree.go:155-166`, `internal/agency/validate.go:56-72` and `docs/points.md:34` say or implement "no cap" (`h.Level < s.ReqLevel`, no points term): 378 of the same 2,169 cases differ (V run). 12 of 71 shipped plan tables break the real rule (section 6).
- The prerequisite check ("every prerequisite skill needs at least 1 point") is in the same chain: `FUN_006447d0` holds both the cap test and the prerequisite test; `FUN_00644920` repeats the cap test and adds the four attribute requirements.

## 1. Questions answered

| # | Question | Answer | Tag |
|---|---|---|---|
| Q1 | Which game.exe code spends a skill point? | Client to server packet **0x3b** (3 bytes: `3b` + skill id word). Dispatcher `FUN_0054d750` (table at `0x6e0d18`, 8 bytes an entry, opcode byte < 0x67; entry 0x3b = `0x6e0ef0` -> `0x54bd90`) calls the handler `FUN_0054bd90` (ECX game, EDX player unit, packet, size; size must be 3). | V read |
| Q2 | Is there a pre-dispatch gate? | The opcode's case (`0x54d848` byte table, index 3) goes to the generic path `0x54d7a8`: `FUN_0057eec0` (unit alive: mode not 0 and not 0x11, not in unit state 0x36); when it returns 0 the packet is dropped silently. It reads nothing about levels or skills. | V read |
| Q3 | The decision | `FUN_00549490` (ESI skill id, EDI player): id outside the Skills table -> 2; `FUN_0056c700` (row class byte `+0xc` == unit class `+4`, unit type 0) false -> 3; `FUN_006447d0(unit, skill)` false -> 3; `FUN_00644920(unit, skill)` false -> 3; else 0. | V read |
| Q4 | The cap test, exact | `FUN_00644750(unit, skill)` returns `movsx word [row+0x174]` (Skills.txt reqlevel) `+ [skill record +0x28]` (base points held; 0 when the unit has no record). `FUN_00644920` at `0x644973`: `cmp eax, clvl; jg refuse` (clvl = stat 0xc by `FUN_00625480`). Refuse when `reqlevel + points > clvl`; **accept when `clvl >= reqlevel + points`: at equality the point is accepted**. `FUN_006447d0` runs the same compare at `0x644819` (`jg` refuse) and, for a skill with no first prerequisite (`+0x17e < 0`), again at `0x64482c` (`jle` accept). | V read, V run |
| Q5 | Server rejects or only the UI hides? | **The server rejects.** Handler return 3, stat 5 (unspent points) unchanged and the skill's base level unchanged in every refused case. The client does not rely on it: the skill panel `FUN_004ac200` calls `FUN_006447d0` (`0x4ac361`) and `FUN_00644920` (`0x4ac3b0`) and greys the icon on a false (the `-1` / `5` icon state at `0x4ac401`); same functions, same rule. | V run (server), V read (client) |
| Q6 | The maximum | After the decision: `FUN_006442a0(unit, rec, 0)` (base level, +0x28 clamped to `FUN_00611830`) `>=` `FUN_004aa8b0(skill)` (`word [row+0x12c]` maxlvl, 20 when <= 0) -> client message `0x1159`, handler returns 2. Reached from the same handler; no case at n = 20 was accepted. | V read, V run |
| Q7 | Cost of a point | `FUN_00570080`: 1 unless the row's `+0x170` (skpoints) is set (`FUN_00646ca0` calc); stat 5 must be >= the cost. No 1.14d Skills.txt row has a skpoints value (D, the loaded table, column 151 empty in all rows), so a point costs 1. | V read, D |
| Q8 | Prerequisites in the same function? | Yes: `FUN_006447d0` after its cap test checks `+0x17e`, `+0x180`, `+0x182` (reqskill1..3): each named skill must have base level `+0x28 > 0` (`FUN_006447b0` for the 2nd and 3rd; 0x644889 for the first). `FUN_00644920` is not involved. | V read, V run |

## 2. Evidence: the run

Oracle (`tools/emu/sk71_cap.py game`, V run): a real spawned unit (`FUN_00555230`, a Blood Moor game of difficulty 0) turned into a player (unit +0 = 0, +4 = the skill's class), its level (stat 0xc) set to L and unspent points (stat 5) to 5 with the stat setter `FUN_006272b0`, the skill's level set to n with `FUN_00647280` (the call game.exe's own `FUN_0056deb0` makes), prerequisite skills given 1 point or 0. Then **`FUN_0054bd90` runs from its entry** with a 3 byte `3b id` packet, size 3, ECX the game. Not run: the dispatcher `FUN_0054d750` (its gate, Q2, is a liveness test, V read) and the network.

| Skill (reqlevel, from skills.txt) | n | first clvl accepted | the cap says |
|---|---|---|---|
| Fire Bolt (1), Warmth (1, passive) | 0..19 | 1 + n | 1 + n |
| Teleport (18) | 0..19 | 18 + n | 18 + n |
| Meteor (24, needs Fire Ball + Fire Wall) | 0..19 | 24 + n with both prerequisites at 1; never without | 24 + n |
| Hydra (30, needs Enchant) | 0..19 | 30 + n with the prerequisite; never without | 30 + n |
| Frozen Orb (30, needs Blizzard; the brief said 24, it is 30) | 0..19 | 30 + n with the prerequisite | 30 + n |
| Cold Mastery (30, passive) | 0..19 | 30 + n | 30 + n |

140 (skill, n) pairs for n = 0..19: the lowest accepted level is exactly `reqlevel + n` in all 140, and the level one below is refused (the grid has L at req+n-2 .. req+n+2, 1, 98, 99); n = 20: refused at every level (max). 2,169 cases, 700 accepted. Examples: Hydra n = 3: clvl 32 refused, 33 accepted; Fire Bolt n = 1: clvl 1 refused, clvl 2 accepted. The callees alone (`sk71_cap.py fns`, same grid): `FUN_00644750` = reqlevel + n; `FUN_006447d0` and `FUN_00644920` are both false below it and both true at it; with no prerequisite point `FUN_006447d0` stays false at and above it while `FUN_00644920` turns true.

Return values of the handler: 0 accepted (stat 5 minus 1, base level plus 1), 3 refused silently, 2 at the maximum (with message 0x1159). The harness maps 2 and 3 to "refused" when comparing.

Reproduce (worker host; the emulator checkout of upstream `tools/emu`, the act1refresh scratch build, tables dir with skills.txt and monstats.txt):

```
tools/emu/sk71_run.sh OUTDIR      # game.txt fns.txt bot.txt cases.txt d2d.txt, then the counts below
# d2d: 2169 cases, accepted by game.exe 700, mismatches 0
# bot: 2169 cases, accepted by game.exe 700, mismatches 378      (the bot's rule, ported, as the mutation: the harness can fail)
```

d2d here is the real `rules::can_learn` on tables from `load_game_data` (`tools/emu/sk71_d2d.cpp`, built by `sk71_build.sh` against upstream main `32caac44` in the act1refresh scratch build), V run. The bot line is a Python port of `skilltree.CanAdd`, not the Go function (U that the port is faithful beyond the one `Level < ReqLevel` line, V read).

## 3. Deviation list (d2d vs game.exe)

None for the cap or the prerequisite test. The fork (`rules.cpp:1498`-`1515`) adds `in_game` (row flag bit 0xa, `+5` bit 2) and the four attribute requirements (`+0x176..+0x17c`, all 0 for class skills in 1.14d, D); both mirror `FUN_00644920` (V read, fork comment) and neither changes the cap.

| # | Rule | Tag | Differential |
|---|---|---|---|
| D1 | Unit liveness gate in `FUN_0057eec0` (mode 0 or 0x11, or unit state 0x36: packet dropped) has no d2d counterpart in `learn_skill` (`world/commands.cpp:623`, a verb from the control channel, no unit-state test) | V read for game.exe, U for d2d (not traced) | Possible: run `FUN_0057eec0` for a unit in modes 0..17 with and without stat 0x36 (the emulator needs a player-type unit; `sk71_cap.py` builds one) against what d2d's world does for `cmd skillpt` while the actor is dead. Low value: a dead character cannot press the button in a live client |

## 4. Bot findings (described, not changed)

| # | Where | What | Fix direction |
|---|---|---|---|
| B1 | `internal/skilltree/skilltree.go:165` (`if h.Level < s.ReqLevel`), comment 155-159 ("no cap by character level exists there") | The rule is `Level < ReqLevel + base points`; the comment says d2d's `can_learn` has the same "three tests"; it has a fourth term. The skill-tree page greys icons the game would grey and offers ones the game greys | add `+ h.Points[s.ID].Base`; update the comment; message "needs character level N" with N = reqlevel + points |
| B2 | `internal/agency/validate.go:56-72` (`a.Clvl < row.ReqLevel`) | same missing term in the Agency allocation check | same |
| B3 | `internal/points/legal.go:76-77, 117-118` (`SkillCap` comment "d2d and game.exe do not [enforce it], so only the table checker uses it") and `CheckSkill` (via B1) | wrong claim; `SkillCap(clvl, req) = clvl - req + 1` is the right bound (equals the accepted-first-level grid above) | comment only; the function stays |
| B4 | `internal/points/points_test.go:150-153` ("the game has no per-level cap: a second point in a level-18 skill at clvl 18 is legal") | the test asserts the opposite of game.exe: at clvl 18 the second Blessed Hammer point is refused (needs 19) | flip the assertion |
| B5 | `docs/points.md:34, 56` | "d2d and the decompiled check do NOT enforce it (V, same function: no such test)" is false for both (`rules.cpp` `clvl < req_level + points`); the lab check in line 56 is answered here (V run). The fork comment (`rules.cpp:1480-1487`) already says "one point a level past reqlevel" | rewrite the line; the retired knob `resource.skillCapPerLevel` is back as a rule |
| B6 | `internal/legit/budget.go:101` (`Open: s.ReqLevel <= in.Level`) | only the first point; for a skill with points held it says "open" at a level the game refuses | the preview that counts spendable points per skill needs `reqlevel + held` |
| B7 | live spend path (`CmdSkillPt` / clicks) | the bot treats `ok` from `cmd skillpt` as taken and reads the points back (`not_taken`), so a table that over-spends stalls silently at a refused point instead of failing; with the real rule the leveler would sit on unspent points until the level arrives | the lint below catches it before it ships |

## 5. The lint rule for the owner (B8 of the build lint, `cmd/buildlint` on agent/buildlint)

`internal/buildlint/lint.go` has B2 (first raise needs `Clvl >= reqlevel`) and B3 (prerequisite held), and no per-point rule. Add **B8 "per-level cap"**:

> Replay the rows in clvl order (stable, as `LintBuild` already does). For each skill entry of `p` points in a row of level `L`, with `held` points before it: the entry is legal only when `L >= reqlevel + held + p - 1`, that is `held_after <= L - reqlevel + 1`. Report once per skill at the first break: `"<skill> holds <held_after> at clvl <L>, the cap is <L - reqlevel + 1> (needs clvl <reqlevel + held_after - 1>)"`.

Semantics: the comparison is `>=` with the points held **before** the last point of the entry (the pth point is spent when `held + p - 1` are already in). It subsumes B2 (held = 0, p = 1: `L >= reqlevel`). Quest-paid points are spent at the row's level like any other, so they count (`Quest` rows are not exempt). Points deferred to a later level are legal in the game but a row says "spent at L"; a table that wants the points later moves the row. Hard points only (item +skills do not count: the check reads `+0x28`, V read). It already exists as a pure function: `points.TableViolations` (same formula, `SkillCap`), so B8 is a wire-up, not new logic; the allowlist skeleton entry key is the skill name.

## 6. How many shipped tables break it

`python3 tools/emu/sk71_tables.py` over `internal/plandata/build-*.json` (71 tables) with reqlevels from `data/capabilities/capabilities.json` (checked equal to skills.txt reqlevel for every skill in it, D): **12 of 71 tables, 16 (table, skill) first breaks**. By class: amazon 2 of 7, assassin 2 of 5, barbarian 1 of 8, druid 2 of 9, necromancer 1 of 12, paladin 3 of 13, sorceress 1 of 17.

| Table | First break |
|---|---|
| amazon_javelin_normal30 | clvl 6: Poison Javelin holds 5, cap 1 |
| amazon_multishot_endgame90 | clvl 8: Multiple Shot holds 4, cap 3 |
| assassin_fireblast_normal30 | clvl 15: Wake of Fire Sentry holds 5, cap 4 |
| assassin_sentry_endgame90 | clvl 15: Charged Bolt Sentry 5 vs 4; clvl 26: Lightning Sentry 5 vs 3 |
| barbarian_frenzy_guide | clvl 8: Double Swing 4 vs 3; clvl 26: Frenzy 4 vs 3 |
| druid_fire_guide | clvl 15: Eruption 5 vs 4 |
| druid_tornado_endgame90 | clvl 15: Cyclone Armor 5 vs 4 |
| necromancer_poison_nova_sme | clvl 6: Poison Dagger 2 vs 1; clvl 38: Poison Nova 10 vs 9 |
| paladin_hammerdin_endgame90 | clvl 18: Blessed Hammer holds 9, cap 1 |
| paladin_hammerdin_guide | clvl 18: Blessed Hammer 8 vs 1; Concentration 2 vs 1 |
| paladin_hammerdin_zeal_endgame90 | clvl 15: Zeal 5 vs 4 |
| sorceress_normal30_atk | clvl 20: Fire Ball 10 vs 9 |

Both default Assassin tables are in the list (the brief's "37 points": the first break is earlier, section above). These are plan rows, so a break means the bot's spend at that row is refused by the game (B7); whether the engine spends later than the row's level (U, not traced) decides if the character ends up short or only late. Real play must reorder the points: bank them in the prerequisite chain and add the rest as the levels come.

## 7. PR candidate

**None.** d2d equals game.exe on the cap, the maximum, the prerequisites and the class test (0 of 2,169, V run). Nothing to fix upstream; the fault is the bot's.

## 8. Drill recipe (lab, U items only; writing it is allowed, running a game is not)

Not needed for the rule (V run). To confirm the lab binary matches (U that the fork's `learn_skill` agrees on a live character, D1 above):

1. One hidden slot, a throwaway Sorceress (docs/forkdbg.md), lab binary (docs/d2d-fork.md). Set clvl 18 and 5 unspent points with the lab cheats (docs/forkcheats.md); mark the character in `docs/probes/test-characters.md` as CHEATED (a mechanics check, not evidence for balance).
2. `cmd skillpt 18` (Teleport: its index among the Sorceress skills in skills.txt order, column 3 of `sk71_cap.py cases`; Fire Bolt is 0). Then `dump stats`: points 4, Teleport level 1 (Telekinesis, index 7, needs its point first).
3. `cmd skillpt 18` again at clvl 18: expect NO change (needs 19); at clvl 19: points 3, level 2.
4. Same with Hydra (index 26) at clvl 30 and 31 (needs the Enchant point, index 16, first).
Expect the lab binary to match the table in section 2; a mismatch would be a fork deviation (none known).

## 9. Matrix cells (proposed text)

- docs/research/sorc-skill-matrix.md and the class matrices (amazon, assassin, barbarian, druid, necromancer, paladin), row "skill point spend / reqlevel": "Spend rule in game.exe: clvl >= reqlevel + points held, server-side (`FUN_0054bd90` -> `FUN_00549490` -> `FUN_006447d0` + `FUN_00644920`), prerequisites in `FUN_006447d0`; d2d equal (V run, decomp71, 0 of 2,169). Bot: skilltree/agency check lacks the points term (B1, B2)."
- The class audits (class-audit-assassin / -amazon 2026-12-10) item "table spends more points than the cap": change from "d2d rule only" to "game.exe rule (V run)"; the allowlist for B8 is the 16 breaks of section 6.
- docs/points.md line 34 and 56: rewrite as in B5.

## 10. Dead ends and limits

- The dispatcher itself (`FUN_0054d750`) was read, not run: its client record is a network structure the emulator has no builder for. The handler runs from its real entry with the same registers the dispatcher gives it (ECX game, EDX unit, packet, size); the one claim that depends on the dispatcher is Q2.
- The player is a spawned monster unit retyped to a player (type 0, class set): the stat list, the skill list (`+0xa8`) and the skill record layout are the real ones; the player-only tail of `FUN_00570080` (client update `FUN_00554010` / `FUN_00575900`) ran without fault in all 2,169 cases. A real player unit's extra fields are not exercised (I that none changes the decision: the decision functions read only stats 0xc and 0..3, the class byte and the skill record, V read).
- Only the Sorceress classes' rows and Teleport are in the grid; every class uses the same functions with no per-class branch in `FUN_00549490` / `FUN_00644920` (V read), and `sk71_cap.py` takes the class from the Skills row, so another class is a one-line change to `SK` (U that no other class differs, I from the read).
- The brief's example "Frozen Orb R24" is wrong in the data: Frozen Orb reqlevel is 30 (D).

## 11. Report items for the coordinator

- Glossary term missing: "skill cap per level" / "reqlevel plus points" (the rule of section 0).
- Shared-file lines are generated from the card; none written.
