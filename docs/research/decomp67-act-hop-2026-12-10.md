# Act 1 to Act 2 hop: Warriv's rows, the caravan, the arrival, game.exe against d2d and the bot (decomp67, 2026-12-10)

> status: research, offline (card decomp67, TASK-36700). Docs and `tools/emu/hp_*` only: no Go, no game run, no d2d slot, nothing pushed or posted. Model of the method: [verify-skmana.md](verify-skmana.md) and [decomp58c-duriel-hf-verify-2026-12-10.md](decomp58c-duriel-hf-verify-2026-12-10.md) (every oracle starts at the real entry of the code whose behaviour is claimed). Review input: the hop review on branch `agent/hopreview` (docs/probes/act-hop-review-2026-12-10.md), which read the bot side only.

Tags. **V run** = game.exe's own code run natively in the emulator (`tools/emu/hp_*.py`, upstream `emu.py`, lab game.exe 1.14d), the hooks listed per script. **V read** = read in the disassembly (upstream `disasm.py`) or in the d2d source. **D** = from the MPQ tables. **S** = an existing proof. **I** inferred. **U** unverified. Nothing here ran live.

## Verdict

The "Go East" row is not gated on the bot's `act1_done` (quest word 7). It is gated on **quest 6 (Sisters to the Slaughter) bit 0**, the reward-taken bit, as the client holds it. The kill writes 0x200a (bit 1 "reward due", bit 0 clear); Warriv's greeting (string 183), heard as his menu opens, turns that into 0x2009 and makes the server resend the quest array, so the **first** menu after the kill already shows `Talk / Go East / Cancel` (V run, with the one ordering step in section Q3 that is V read). Word 7 is set by the caravan itself when it lands. d2d implements the same rule (V read). No deviation d2d against game.exe on the hop's own rules is visible to a legal client; one server-side range box and one arrival-index difference exist (D2, D4). The bot's click works because `talk.hopRows` forces the travel row visible, but four comments and one table in the bot name the wrong word (B1 to B4). No PR candidate.

## Questions

### Q1. Which rows does Warriv's menu have, and when does "Go East" appear? (V run, game.exe client)

Script `tools/emu/hp_menu.py`. Real code, in the order of the real caller (the S->C 0x28 handler `FUN_004b6dd0`, then the menu open `FUN_004b66b0`): `FUN_0065c4d0` copies the 96 quest bytes into the client's quest object `DAT_007c0d43` (`004b6dea`), `FUN_004b2250` resets the dynamic menu rows (`004b6e7f`), then `FUN_004b19a0(table 0x7253e0, count [0x7253dc], npc class, quest object)` (`004b67ae`) patches the NPC menu table at `0x726c48`. Run natively: all four of them plus the bit test `FUN_0065c310` / `FUN_00410b30` and the table in the exe. Only the quest object is built by hand. Not hooked: anything.

- Table `0x7253e0` has 9 rows `{npc, quest, bit, needSet, fn}` (read from the exe, V run): Warriv 0x9b = {quest 6, bit 0, needSet 1, `4b65f0`}; Meshif 0xd2 = {quest 14, bit 0, set, `4b6620`}; the others (Kashya quest 2, Charsi 3.1, Akara 1, 0x1ff 0x23.1, 0x200 0x26.1, 0x203 0x24.0, 0x16f 0x1c.0) are not part of the hop.
- Base rows: Warriv A1 (class 155) has 1 entry + Cancel (string 0xd35 "talk"). The patch `4b65f0` writes entry count 3, `string[1]` = 0xd36, handler `4b5140`; Meshif A2 (210): 0xd38, `4b51a0`.
- Result over **all 65536 values** of quest word 6 (and of word 14 for Meshif), with the other 40 words at 0 or random (a seventh of the cases): the third row (count 3) is present for exactly the 32768 values with bit 0 set, absent for the other 32768, `mismatch 0`. No other bit and no other word matters. So the rows appear **only** after quest 6 bit 0, not before, whatever the states of Cain, Akara, Charsi, Kashya are (they are not read).
- Row texts (D, `string.tbl` from the MPQs): 0xd35 "talk", 0xd36 "go east", 0xd38 "sail east", 0xd37 "go west", 0xd39 "sail west", 0x102e "cancel". Order top to bottom: NPC name header (not selectable), Talk, Go East, Cancel (layout `FUN_004b4830` / `FUN_004b8410`, d2d `npc-menu.md`, V read). So Go East is line 2 of 3 (index 1); the click box is bottom anchored.
- Always-present travel rows (V run, table, no row needing a quest): Warriv A2 (175) `Talk / Go West`, Meshif A3 (264) `Talk / Sail West`.
- `FUN_004b2250` (the reset on every 0x28 with a unit) sets the count back to 2 but leaves `string[1]` and `handler[1]` of the patched row in place: harmless (count 2 draws entry 0 only), noted so nobody reads the stale string as a visible row (V run; the output prints the patched record).

### Q2. What does the server do with the click? (V run, the 0x38 path)

Script `tools/emu/hp_caravan.py gate` and `range`. Entry: the real dispatcher `FUN_0054d750` with a 13-byte 0x38 packet `{0x38, kind u32, npc id u32, arg u32}` (the client's `4b5140` sends kind 0, the NPC guid and 0x28), so the dispatcher's busy gate `FUN_0057eec0`, the handler `FUN_0054bca0` and `FUN_00579d60` run natively. Native also: the unit lookup `FUN_00552f60`, the class test in the monstats row (byte `+0xd`), the range test `FUN_00548f80` / `FUN_00548ef0`, `FUN_00543520` (the player's quest object for `game+0x6d` = difficulty), the bit tests. Hooked, recorded (the consequences, not the claim): act of a unit (same act), `FUN_0054b830` (the move), `FUN_005467e0` (the act bookkeeping), `FUN_00660e00` / `FUN_00547f50` / `FUN_00660ec0` (the waypoint bit), the player-data lookup `FUN_006221a0`.

Results (V run, 65536 values of the gating word, kinds 0 and 4):

| NPC | class | needs | on success (recorded) |
|---|---|---|---|
| Warriv A1 | 155 (0x9b) | quest 6 bit 0, no other word; kinds 0 and 4 run (kinds 1, 2, 3 branch elsewhere, V read) | move to level 40 (0x28) spawn index 0; act bookkeeping (dest 40, from 1); waypoint of level 40 |
| Meshif A2 | 210 (0xd2) | quest 14 bit 0, kind 0 only | move to level 75 (0x4b) index 0; bookkeeping (75, from 40); waypoint |
| Warriv A2 | 175 (0xaf) | nothing | move to level 1, spawn index 5 |
| Meshif A3 | 264 (0x108) | nothing, kind 0 only | move to level 40, spawn index 5 |

- Other words never matter (2000 random 41-word sets: travel iff quest 6 bit 0, 0 mismatches).
- **Difficulty gate** (V run, 9 cases): the quest object read is the one of the current difficulty (`FUN_00543520`: `pcdata + 0x10 + 4 * game[0x6d]`); Andariel's reward taken in Normal does not open the caravan in Nightmare, and the reverse. So every difficulty needs its own Andariel kill and its own Warriv greeting. The difficulty itself is not entered through this packet (V read: no difficulty test in `FUN_00579d60`).
- **Range box** (V run): with Warriv at (dx, dy) subtiles from the hero the packet travels iff `|dx| <= 50` and `|dy| <= 50` (0x32, `FUN_00548ef0` against the two u16 coordinates), refused outside, same act required. Refused means no reply and no travel.
- The packet refuses nothing about the open dialog: no "is the menu open" test (V read of `0054bca0`/`00579d60`, same finding as q31check for 0x31).

### Q3. How does the bit get set, and in what order? (V run for `said`, V read for the order)

Script `tools/emu/hp_said.py`, entry `FUN_00595c60(rec, event)` (the quest record's talk handler, the one the 0x31 fan-out `FUN_005438e0` calls at slot `+0xcc`; event: game `+0`, player `+0xc`, class u16 `+0x14`, string u16 `+0x18`). Native: the branch tests and the bit reads and writes on a real 96-byte quest object. Hooked (recorded): voice and event helpers, and `FUN_005455b0` (the client update).

- Class 155, string 183 (Warriv's A1Q6SuccessfulWarriv): acts only when bit 1 is set (16384 + 16384 of the 32768 values with it): clears bit 1, sets bit 0 (`0x200a -> 0x2009`, `0x0002 -> 0x0001`, V run), and **calls `FUN_005455b0`** (`00595dc0`), the sender of S->C 0x28 with unit type 6 (the callers push type 6; the client's `FUN_004b6dd0` copies the 96 bytes into `DAT_007c0d43` without touching the menu). With bit 13 set it also runs the voice/record helpers; without bit 1 nothing changes and no update is sent. Result law over all 65536 values: `after = bit1 ? (w & ~2) | 1 : w`, update iff bit 1, `mismatch 0`.
- Strings 171, 177 and other NPCs (148, 150) with 183: nothing changes (V run).
- Order of the first click after the kill (V read, the client half not run): server NPC interact path `00572c..00572d86`: sends 0x27 (the NPC's quest lines, kind 0 = greeting), then 0x28 with the flags as they are (0x200a, bit 0 clear). The client's quest-line start `004b6f96..004b6fb4` shows the greeting and sends C->S 0x31 with the message **at once** (before the speech ends; so an Esc or click that cuts the speech does not lose it). The server runs `said` above and resends the array (bit 0 set). When the speech ends, `FUN_004b6a30` (`004b6bf4`) opens the menu through `FUN_004b66b0`, which patches the rows from the refreshed array. So the first menu after the kill has Go East (I: this needs the loopback 0x28 to arrive before the speech is skipped, which holds for any real speech; a skip within a frame is U).
- A hero that was **not** in Andariel's level at her death has bit 14 (cleared by someone else) and bit 1 clear (V read of the record `FUN_005963e0` in the fork's `act1-end.md`, d2d `AndyQuest`): string 183 is then never offered (block selection needs bit 1), bit 0 never rises and the row never appears in that difficulty (I from the same code; U live). The bot's hero fights in the lair, so this is an edge: a hero in town at the kill (potion run, merc kill).

### Q4. What the boat does (V read for the move, V run for the gate)

`FUN_00579d60` Warriv A1 branch (`0057a650`): quest 6 bit 0 (tested, V run), `FUN_0054b830(game, player, 0x28, 0)` (level 40, tile index 0), `FUN_005467e0(npc, 0x28, 1)` (bookkeeping), then `FUN_00660e00(0x28)` / `FUN_00547f50` / `FUN_00660ec0` light the Lut Gholein waypoint (every trip, not only the first; V run records `wp`).

- `FUN_005467e0`, Warriv case (`00546985`, V read): if quest 7 bit 0 is clear: sets quest 7 bits 0 and 13, sends the quest update (`005455b0`), and the movie packet 0x61 {2} (act 2 start) once per game (guarded by player data `+0x4c`); then, if quest 6 has bits 13 and 0, finds the Andariel record in the game's list and calls `FUN_00597310` (the Rogues bring Cain, if he is still caged). So **word 7 is the "arrived in Act 2" word, set by the hop**, never by the kill (V read; consistent with d2d's `commands.cpp` comment and the probe in `docs/d2d-probes.md`, S).
- Arrival spot: the move asks `FUN_0061b060` for spawn index 0 in level 40. Index 0 means "any of the DS1 spawn entries 0..4, picked by the level seed" (`town-start.md` in the fork, V read); d2d takes the first one (`find_spawn_spots`). Whether Lut Gholein's DS1 has more than one group-0 entry is U (Act 1's towns have exactly one, V by the fork's test).
- Same trip back: Warriv A2 -> level 1 spawn index 5 (any of 5..9); Meshif A3 -> level 40 spawn index **5**, not 0 (V run, table above).
- Jerhyn's act 2 greeting (quest 8, bot word `act2_intro`): **not** triggered by the arrival or by entering the palace or any area. It is the greeting of the NPC Jerhyn (class 201): `FUN_005986b0` offers string 253 to a player whose quest 8 bit 0 is clear, and `FUN_00598640` (V read, `00598651`..`00598671`) on hearing it sets quest 8 bit 0 (`FUN_0065c360`) and the game flag 13 (`FUN_00544720`). So it fires when the hero opens Jerhyn's menu (the greeting plays as the menu opens, same path as Warriv's), and Jerhyn carries the "!" alert until then (d2d `ActTwoOpening`, S). The talk menu itself is `Talk / Cancel` (V run table: class 201 has one entry).
- Nothing on this path reads Cain, Akara, Charsi or Kashya states.

### Q5. What does d2d do? (V read, the fork checkout, not run)

- Client rows: `apps/d2d/town/draw.cpp:61-77` passes `character.header.quest_flag(difficulty, kMeshif ? 14 : 6, 0)` as `east`; `ui.cpp:63-64` replaces the entries with `{0xd35, 0xd36}` / `{0xd35, 0xd38}`; the click is `NpcMenuState::kCaravan` -> `cmd::Caravan` (`update.cpp:702`). Same bit and the same quests as the V run above, for the active difficulty.
- Server: `components/game/world/commands.cpp:173-221`: Warriv A1 needs `AndyQuest::kQuest` bit 0; Meshif needs quest 14 bit 0; Warriv A2 and Meshif A3 have no gate; the Act 2 intro bits 7.0/7.13 are set `if (!bit(7, 0))` with `movie = 2`, the waypoint is set on every trip. This reproduces the table in Q2 and `FUN_005467e0` as read.
- `AndyQuest::said` (`quests.hpp:370-377`) is the same law as the V run in Q3 (bit 1 required; bit 1 off, bit 0 on).

### Q6. What the bot assumes (V read, file:line)

- Rows by label then index: `quest.PickPath` -> `RowIndex` (`internal/quest/dialog.go:187-199`): index and count of the labelled row among the rows visible for the quest state; the click is bottom anchored (`townDialog.Choose` -> `town.PickLine`). The text on screen is never read.
- The table: `dialog.go:100` Warriv `Talk / Go East (when act1_done Done) / Cancel`; `dialog.go:109` Meshif `Talk / Sail East (when act2_done Done) / Cancel`. Row order and labels match the V run (Q1). The condition word is wrong (B1) but never used: `talk.hopRows` (`internal/talk/talk.go:115-118`, forced at `:158-165`) returns Done for the hop's own pick, so the table always shows 3 lines for the hop, which is what the game shows after the greeting (V run Q1 + Q3 order).
- The hop ready test: `internal/task/act1.go:339-347`: the step needs Andariel Cleared or Done; Done is `w.Act >= 2` (memory), never the dialogue. `internal/quest/hops.go:36-41`: `Pre` `sisters_to_the_slaughter` Done (word 6, the right word).
- Greeting handling: `town.OpenForTest` waits out or skips the first-contact greeting (`internal/town/skip.go`, `npc.go:312-330`).

## Deviations d2d against game.exe

| # | Rule, game.exe | Rule, d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | Rows from quest 6 / 14 bit 0 of the client array; patch at count 3, strings 0xd36 / 0xd38 | same (draw.cpp `quest_flag(.., 6 or 14, 0)`, ui.cpp) | game V run (65536 values x 2 quests), d2d V read | game side exists (`hp_menu.py`); d2d side is a one-function call `open_npc_menu(.., east, ..)` with a Scene, buildable as a fork test (not run: box load). No deviation expected. |
| D2 | 0x38 refused outside a 50 subtile box (|dx| and |dy| <= 50) around the NPC, same act, unit must exist | no distance test in the Caravan arm (V read `commands.cpp:173-221`) | game V run (hooked act), d2d V read | game side exists (`hp_caravan.py range`); d2d side: a `World::apply(Caravan)` test with the NPC moved. No effect for a legal client (the click needs the open menu next to the NPC); not a PR. |
| D3 | A kind u32 other than 1, 2, 3 reaches Warriv A1/A2 (kind 4 travels; Meshif A2 and A3 need kind 0) | d2d's own kind byte, one `kCaravan` | game V run | Not a deviation a client can reach; listed so nobody uses kind as a gate. |
| D4 | Meshif A3 -> Lut Gholein asks spawn index 5 (group 5..9, picked by seed); Warriv A2 -> camp index 5 | Warriv A2 uses `spawn_at[5]` (commands.cpp:209) ; Meshif A3 uses `lut->start` (group 0 spot, line 197) | game V run (index), d2d V read | Buildable: generate level 40 with `drlg.py`/`diff_drlg.py`, read the spawn list (`level +0x2c`, count `+0x1d8`) and compare entries 0..4 against 5..9; or run `FUN_0061b060` for index 0 and 5. If Lut's DS1 has no index 5..9 entry, `FUN_0061b060` falls back (U). |
| D5 | Movie 0x61 {2} only if player data `+0x4c != 1` (once per game) | `movie = 2` whenever quest 7 bit 0 was clear | game V read, d2d V read | Needs `FUN_005467e0` run with a quest list; the movie is cosmetic. U. |

No PR candidate: D1 has no deviation, D2 to D5 have no differential run on the d2d side and no effect the bot can see.

## Bot findings (described, not changed)

- **B1.** `internal/quest/dialog.go:100` and `:109` give the travel rows the conditions `act1_done` / `act2_done` Done. The game's condition is **quest 6 / quest 14 bit 0** (V run, Q1): bot words `sisters_to_the_slaughter` (word 6) and `seven_tombs` (word 14) bit 0, i.e. the reward taken (0x2009 / 0x2001), not the kill word 0x200a. The two "act complete" words (7 and 15) are set when the boat lands (V read `FUN_005467e0`: 7.0 and 7.13; Meshif: quest 15 bits 0 and 13), so they can never be true before the hop. Harmless today only because of B2.
- **B2.** `internal/talk/talk.go:115-118,158-165` forces Done for the hop pick: the 3-line layout is right after the greeting (V run Q1, Q3). Not right when the greeting never gave bit 0 (hero absent at the kill, bit 14; or the 0x28 refresh not yet in): then the menu has 2 lines, and "line 2 of 3" bottom anchored is **Talk**, so the click opens Talk instead of travelling (I). The existing handling (a clean talk that did not sail counts as a failed try, `MaxFails`, then the group is blocked with the reason) covers it, so nothing is clicked wrongly more than once.
- **B3.** Comments and docs call word 7 "the word the Go East row gates on" or "able to go to Act 2": `cmd/d2bot/milestone.go:11`, `internal/saves/progress.go:46` ("Act I complete" is true but it rises at arrival), `docs/quest.md:51` ("Expect Talk / Go East / Cancel only after word 7 is set"), and `docs/contracts/act1-campaign.md:46` (OPEN QUESTION word 6 or 7). Answer: the row waits for word 6 bit 0; word 7 is written by the hop (V read + the d2d probe, S). The `act2` milestone log line (`milestone.go:67` prints both words at the kill) will read word 7 = 0 at the kill and 0x2001 after the hop; do not use it as a pre-hop gate.
- **B4.** `internal/task/act1.go:339` comment `"go east" (U option name)`: the string is 0xd36 "go east" (D). `docs/d2d-probes.md:35` says "talking sets bits 0x2009; go east lands in Lut Gholein": confirmed by V run Q3 (the greeting, not a "Talk" click, sets bit 0).
- **B5.** The Meshif path: `hops.go:53` / `dialog.go:109` use Sail East gated on `act2_done`; the game's gate is quest 14 bit 0 (Seven Tombs reward taken). The Jerhyn step before it (`act2.go:421`) is an addition of ours; the game does not require Jerhyn for the boat (quest 14 bit 0 only, V run). It is harmless and kept for the quest chain.
- **B6.** A hero that cannot get bit 0 (B2 second case) is not recoverable by retrying in this difficulty (I): worth a diagnostic line (`quest 6 word` at the Warriv talk) in the earned runs.

## Drill recipe for the fork verbs (lab only, not run here)

Verb spellings below follow the lab docs from memory; check them there before use. Lab binary and verbs: `docs/forkdbg.md` (`debug quest set|bit|list`, `menu`, `cmd interact`, `save`), `docs/forkcheats.md`, `docs/d2d-fork.md`. Throwaway character, tagged in `docs/probes/test-characters.md`.

1. **U: first menu after the kill has Go East.** `debug quest set 6 0x200a`, then `cmd interact` Warriv and wait the greeting out; `menu` must list `talk / go east / cancel`; `debug quest list` shows 6 = 0x2009. Repeat after `debug quest set 6 0x200a`, go to another level and back to town: same.
2. **U: bit 14 hero.** `debug quest set 6 0x4000` (bit 14 only, as a hero absent at the kill) and open Warriv: expect `talk / cancel` and word 6 unchanged. Compare with the live game's behaviour only in an earned run.
3. **U: range box.** `cmd caravan` (or the verb that sends the Caravan command) with the hero 51 subtiles away; d2d is expected to travel (D2), game.exe not.
4. **U: Meshif A3 return spot (D4).** `debug act 3` sets the flags; from Kurast Docks take Meshif's "sail west" (`menu` row 0xd39), print the arrival with `dump player` and the level's `debug presets`; compare with the spawn list of level 40.
5. **Earned runs** (hop review, branch `agent/hopreview`): while the bot talks to Warriv log `quest 6 word` at the menu open and the click line count; the pass criterion is word 6 = 0x2009 before the click and `Entered Lut Gholein` after; then word 7 = 0x2001.

## Matrix and doc cell updates (proposed text)

- `docs/contracts/act1-campaign.md:46` OPEN QUESTION word 6 or word 7 -> "Answered (V run, decomp67): the Go East row and the caravan gate on quest word 6 bit 0 (reward taken, 0x2009); the kill writes 0x200a; word 7 is written when the caravan lands. Source: docs/research/decomp67-act-hop-2026-12-10.md."
- `docs/quest.md:51`: replace "Expect Talk / Go East / Cancel only after word 7 is set" with "only after word 6 bit 0 is set (the Warriv greeting sets it from 0x200a)".
- `docs/probes/quest-drill-matrix-2026-11-23.md` row `drill.act1.sail` note 71: add "(b) is V run in decomp67: the row waits for word 6 bit 0, word 7 rises at the landing."
- `cmd/d2bot/milestone.go:11`, `internal/saves/progress.go:46` comments (B3), owned by their code cards.
- No Sorceress skill matrix cell is affected.

## Run log

- `tools/emu/hp_menu.py`: `quest 6 npc 155: patched in 32768 of 65536 values`, `quest 14 npc 210: patched in 32768 of 65536`, patched records `(3, 3382, 0x4b5140)` and `(3, 3384, 0x4b51a0)`, `mismatch 0` (26 s).
- `tools/emu/hp_caravan.py gate` (3 min 25 s): table in Q2; `Warriv, other words random ... mismatches 0`; `difficulty ... (9 cases): ok`. `range`: the box in Q2.
- `tools/emu/hp_said.py`: Q3 law, `mismatches 0` (52 s).
- Run with `PYTHONPATH=<upstream tools/emu> python hp_*.py` (needs `D2_EMU_DIR` set by the emu setup env file).

## Verifier needs (if this ever becomes a PR basis)

Nothing here is a PR candidate. A later verifier of D2 or D4 must re-run `hp_caravan.py range` unhooked for the act test (hooked here: `FUN_00620bb0`, `FUN_0061a1b0`, `FUN_006427f0`) and write the d2d side (a Caravan test with a far NPC; a level 40 spawn list dump). It should not reuse the hooks above for the claim.

## Glossary proposals (for the report, not edited)

"Reward taken" (quest bit 0) against "reward due" (bit 1) against "act word" (the word at an act's first index, set at arrival).
