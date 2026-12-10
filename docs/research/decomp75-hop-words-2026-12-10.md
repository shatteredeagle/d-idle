# decomp75: the Act 2 to 3, Act 3 to 4 and Act 4 to 5 hop words, per difficulty, game.exe against d2d against the bot (2026-12-10)

> status: current, 2026-12-10 (card decomp75, TASK-42100, Sonnet; docs and `tools/emu/d75_*` only: no game, no Go change, no fork change, nothing pushed or posted). Answers the three open questions of [hoprowfix-gate-check-2026-12-10.md](hoprowfix-gate-check-2026-12-10.md) (branch `agent/hopgate`). Method of [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md): every oracle starts at the real entry of the function whose behaviour is claimed. Earlier traces used: [decomp67](decomp67-act-hop-2026-12-10.md) (Warriv), [decomp62](decomp62-mephisto-portal-2026-12-10.md), [decomp72](decomp72-act5-verify-2026-12-10.md) and [decomp73](decomp73-act4-verify-2026-12-10.md).

Tags: **V run** = game.exe 1.14d's own code run natively in the emulator (scripts below), compared with the rule read from the disassembly; **V read** = disassembly read (`tools/emu/dc22_dis.py`); **S** = an existing proof; **I** inferred; **U** unverified. Nothing ran live. Quest words are the u16 words of a difficulty's 96-byte quest block (`word w` = bytes `2w..2w+1`); `bit n` is bit n of that word.

## Verdict

1. **Meshif's "Sail East" (quest 14 bit 0) is set by Meshif's own greeting, line 450, and only when bit 4 is already set; bit 4 comes from Jerhyn's greeting line 442, which needs bit 3, which Tyrael's line 302 in Duriel's Lair sets.** Tyrael never sets bit 0, Jerhyn never sets bit 0. So the hop is a three-NPC chain, in that order, each step one menu open (the greeting plays as the menu opens); the bot's Act 2 order (Tyrael, Jerhyn, Meshif) is right and its bit masks match (V run, Q1 to Q3). Meshif's greeting is the equivalent of Warriv's string 183: it clears bit 4, sets bit 0 and resends the quest array (S->C 0x28), so the first Meshif menu after Jerhyn's reward already shows "Sail East".
2. **Act 4 to 5 is a click on object 566, made by Tyrael's greeting (line 20000), not a menu row, for a hero who has not been to Harrogath in that difficulty.** The greeting plays when Tyrael's menu opens while word 26 (Terror's End) has bit 0 set (Diablo killed) and bit 9 clear, in an expansion game; hearing it makes the portal once and sets bit 9 (V run, Q5, Q6). The menu row "Travel to Harrogath" exists only for a hero with **word 28 bit 0** (set by the first entry through 566, in that difficulty) in an expansion game (V run client, Q7); the server accepts the travel packet for Tyrael on **word 26 bit 0** only (V run, Q8). The portal is not made at Diablo's death.
3. **Act 3 to 4 is confirmed**: the red portal is made with its room, mode 0; the first kill opens it (mode 1, then mode 2 after 30 frames); it never closes; a later game for a hero with word 22 bit 0 (or 11, or word 23 bit 0) in that difficulty starts it open (V run, re-run this session, Q9, Q10).
4. **Difficulty**: every one of these tests reads the quest block of the game's current difficulty (`[pdata + 0x10 + 4 * difficulty]`); the bot's `Status(0, ...)` at `cmd/d2bot/task.go:160` always reads Normal (V run, Q11). Exact offsets in the table of section 3.
5. **No d2d deviation proven, no PR candidate.** The Tyrael greeting selector and the portal creation in d2d's `TerrorQuest` match game.exe (V read d2d against V run). The Tyrael travel row and the Tyrael travel server rule are not in the d2d checkout read (U).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | Which line sets quest 14 bit 0? | Meshif (class 210 = 0xd2) line 450 (0x1c2), only when bit 4 is set: `after = bit 4 ? (w & ~0x10) \| 1 : w`, 65536 of 65536 words agree. Bit 13 and the other bits are kept: `0x2010 -> 0x2001`, `0x0010 -> 0x0001`. No other (class, line) of the eight tried touches bit 0: Jerhyn 430 changes nothing, Jerhyn 442 changes 32768 words and sets bit 0 in none, Tyrael 302 changes 10240 words (with its callbacks run natively) and sets bit 0 in none, Meshif 302, Tyrael 450, Greiz 450 and Warriv 450 change nothing | `FUN_0059cb20` (record slot +0xcc), the Meshif arm at `0x59cd53..0x59ce2c` (`cmp ax, 0xd2`, `cmp cx, 0x1c2`, `65c310(quest 14, bit 4)`, `65c360(bit 0)`, `65c3a0(bit 4)`) | V run (`d75_q14.py`), V read |
| Q2 | Does Meshif's line also resend the array? | Yes: `0x5455b0` (the S->C 0x28 quest array update) after the write, plus the log/state helpers when bit 13 is set (`0x544720`, `0x544350`, `0x544300`); with bit 13 clear only the resend and the voice list. So the client row appears at once, as for Warriv (decomp67 Q3) | `0x59ce11` | V run (calls recorded) |
| Q3 | Where do bits 13, 3 and 4 come from? | Tyrael (class 251 = 0xfb) line 302 (0x12e), once, with the town portal made (`FUN_0056d130` true): the record then runs three player callbacks on every player nearby (`FUN_0059c860`, `FUN_0059c9a0`, `FUN_0059c9f0`). In the Lair (level 0x49) a player without bits 13, 3, 4 gets bits **13 and 3** and Act III is opened (`FUN_0059c810` then `FUN_00538680`); a player who is not in the Lair and has none of bits 0, 3, 4 gets bit **14** instead. Jerhyn (class 201 = 0xc9) line 442 (0x1ba) with bit 3 set: clears bit 3, sets **bit 4** (bit 13 kept: `0x2008 -> 0x2010`). The chain from `0x0020` (bit 5, Duriel died by him) in the run: Tyrael -> `0x2028` (bits 13, 3, 5), Jerhyn -> `0x2030` (bit 3 off, bit 4 on), Meshif -> `0x2021` (bit 4 off, bit 0 on). **Tyrael and Jerhyn never set bit 0** | `FUN_0059cb20` Tyrael arm (`0x59cb5b..0x59cc2f`), `FUN_0059c860/c9a0/c9f0`, `FUN_0059c810`; Jerhyn arm `0x59cc40..0x59cd51` | V run (callbacks native), V read |
| Q4 | Are the three lines offered as the greeting (heard without a click)? | Yes, each as block flag 1 of the record's speech table (`0x73b288`, 0xc4 bytes per block, rows `{class, line u16, flag}`): Meshif block 5 = line 450 flag 1 for any word with **bit 4** set (any record state); Jerhyn block 3 = line 442 flag 1 for any word with bit 3 set; Tyrael block 2 = line 302 flag 1 (with the record's Tyrael-talk byte `data+0x18 == 2`, which Duriel's death sets). A flag 2 copy (Meshif block 3, line 450 with bit 3 only; Jerhyn block 4, 442 with bit 4) is a topic, not a greeting | `FUN_0059c3c0` (slot +0xa0) run from its entry over 16 bit combinations x 8 states | V run (`d75_sel14.py`) |
| Q5 | When does Tyrael's menu play line 20000, the line that makes portal 566? | In an expansion game, **while word 26 bit 0 is set and bit 9 is clear**: block 4 (`{0x16f, 20000, greeting}`, Cain 20001). With bit 0 and bit 9 set it sends block 5 (the same line, flag 2); with bit 0 set and bit 8 clear it sends block 5 as well (so bits 0 only: blocks 4 then 5; bit 0 + 9: block 5; bit 0 + 8: block 4; bit 0 + 8 + 9: nothing). With bit 0 clear in an expansion game it sends nothing for 20000. 4000 random words agree with "block 4 iff bit 0 and not bit 9" | `FUN_005b4790` (record 0x17 slot +0xa0), table `0x73dbb8` | V run (`d75_block.py`) |
| Q6 | What does hearing 20000 do, and when is the portal made? | `FUN_005b4670` (slot +0xcc), message 0x4e20: expansion flag set -> word 26 bit 9 set and, if the record's `+0x45` is 0, the portal 566 is made 5 subtiles east of Tyrael (`FUN_005b45e0`, decomp73 Q7, V run). So: **at Tyrael's menu open after the kill, not at Diablo's death and not by a row pick.** The "talk closes" callback `FUN_005b4f90` would make it too when `+0x44` is set, but nothing in the record's code (`0x5b2f00..0x5b6300`, grep for stores) writes `+0x44` except the creation's own `+0x44 = 0` at `0x5b4651`, so that path is dead code (V read). A second menu open makes no second portal (`+0x45`). If the hero leaves before entering and word 28 bit 0 is clear, `FUN_005b5030` clears bit 9 at the next join; objects are not saved: the new game has no portal and the greeting plays again (decomp73 Q12, V run) | `FUN_005b4670`, `FUN_005b45e0`, `FUN_005b4f90`, `FUN_005b5030` | V run (decomp73), V read (+0x44) |
| Q7 | When does Tyrael's menu show the row "Travel to Harrogath"? | The client patches Tyrael's row (record `0x726c48 + 39 * 21`, count 3, string 0x58d2, handler `0x4b5200`) iff the expansion flag `[0x7a04f4]` is set and the client's **word 28 bit 0** is set; word 26 never gates it. 2 x 65536 values of word 28 and of word 26: 0 mismatches. The handler sends C->S 0x38 {kind 0, NPC id, arg 0x6d = 109}. So before the first trip through 566 in a difficulty (word 28 bit 0 clear) the menu is Talk / Cancel, with no row | `FUN_004b19a0` over table `0x7253e0` row `{0x16f, 28, 0, 1, 0x4b6680}`, `FUN_004b6680`, `FUN_004b5200` | V run (`d75_row.py client`), V read |
| Q8 | What does the server do with that 0x38 for Tyrael? | Through the real dispatcher `FUN_0054d750` -> `FUN_00579d60`: class 0x16f with an expansion game **and word 26 bit 0** travels (move to level 109 tile 0, act bookkeeping 109 from 103, waypoint bit 7). Word 28 is not read; bit 0 of word 26 clear or no expansion flag: nothing. 4 x 65536 words | `FUN_0054d750`, `FUN_00579d60` | V run (`d75_row.py server`) |
| Q9 | Act 3 to 4: what spawns the red portal? | The object 342 is made with Durance of Hate 3 in mode 0 (closed). The first kill of Mephisto by a hero without word 22 bit 0 sets bits 0, 11, 13, opens Act IV (`FUN_00538680`), puts the portal in mode 1 and queues the event that makes mode 2 30 frames later (the only selectable mode); a repeat kill changes no word and still opens it. Entering needs word 22 (0x16) bit 13 or bit 0 of the operator in the game's difficulty and sends him to level 103. Re-run this session: 29 lines of `d62_mephisto_death.py` ok | `FUN_005bc8b0`, `FUN_005bcbf0`, `FUN_00584750` | V run (decomp62, re-run) |
| Q10 | Does a restarted hero find the portal? | Yes: `FUN_005bcc80` (record join slot) sets the record to "Mephisto dead" for a player whose word 0x16 has bit 0 or bit 11, or word 0x17 bit 0, **in the game's difficulty**; the portal's init then makes mode 2, so it is open when Durance 3 is generated. A hero with Normal bit 0 only has a closed portal in Nightmare until he kills Mephisto there. Re-run of `quest_joins.py 0x14`: `p 0x16.0 / 0x16.11 / 0x17.0 -> g+ 0x16.13, d0x14+0xc = 0x2` | `FUN_005bcc80`, `FUN_005bcbf0` | V run (re-run) |
| Q11 | Which quest block do these tests read? | The current difficulty's: `pdata + 0x10 + 4 * [game + 0x6d]` is a pointer to a quest object whose first dword points at the 96-byte block, one block per difficulty (server `FUN_00543520`, `FUN_00579d60`; the client reads `byte [0x7a060c]` as the difficulty getter `FUN_0044dcd0`). A kill or greeting in Normal changes the Normal block only: decomp67 (9 cases), decomp62 (Nightmare first kill with Normal bit 0 set still credits). Save and memory offsets in section 3 | as listed | V run, V read |

## 2. What the bot must do (per hop)

| Hop | Gate in game.exe (current difficulty) | What the bot does today | Fix |
|---|---|---|---|
| A1 to A2 (Warriv) | word 6 bit 0 (decomp67) | main: `internal/talk/talk.go:115-118` maps "go east" to `act1_done`; `agent/hoprowfix` maps it to `sisters_to_the_slaughter` | merge hoprowfix; difficulty fix F1 |
| A2 to A3 (Meshif) | word 14 bit 0, set by Meshif's greeting after Jerhyn's (Q1 to Q4) | main: `act2_done`; hoprowfix: `seven_tombs` (correct); chain order and masks right (`internal/quest/act2.go:184-185`, `data/questspec/act2.json` `talk_tyrael` / `talk_jerhyn` / `talk_meshif`: 0x2000 or 0x0010 / 0x0010 / 0x0001) | merge hoprowfix; F1. Note: Meshif's greeting **clears bit 4**, so after it `jerhynPost` (0x0010) reads unmet while bit 0 is set; the spec's `quest_state(duriel,done)` alternative covers it |
| A3 to A4 (red portal) | click object 342 in mode 2, word 22 bit 13 or 0 | `internal/quest/hops.go:57-63` (`Pre guardian Done`, `KUseObject`); `internal/task/act3.go:247-261` readiness from the kill | wait for mode 2 (30 frames after the kill), no kill needed for a hero with word 22 bit 0 (decomp62 B2, B3, unchanged) |
| A4 to A5 (Tyrael) | Tyrael's menu opened after word 26 bit 0 (the greeting makes portal 566), then a click on 566 from an Act IV level; once word 28 bit 0 is set a row exists and works (server needs word 26 bit 0) | `internal/quest/hops.go:64-71` and `internal/quest/dialog.go:114` pick a row "Travel to Harrogath" gated on `terrors_end` (the saves table puts that name on word 27, the Hellforge) | F3: Tyrael talk (open the menu, wait for the greeting, no pick), then click object 566 (`quest.ObjHarrogath`); keep the row pick only when `act4_done` (word 28) is Done |

## 3. Exact words and offsets per difficulty

Memory (live, per difficulty `d` = 0 Normal, 1 Nightmare, 2 Hell): block `d` = `*(*(pdata + 0x10 + 4 d))`, word `w` at byte `2w` (bot: `internal/d2/questmem.go:24,119-135`, already per difficulty). Save file (bot: `internal/cheat/d2s/d2s.go:34`, `edit.go:131`): word `w` of difficulty `d` at file offset `0x14f + 10 + 96 d + 2 w` = `0x159 + 96 d + 2 w`.

| Word | Meaning for the hops | Block byte | Normal | Nightmare | Hell |
|---|---|---|---|---|---|
| 6 | Sisters to the Slaughter: bit 0 = Warriv's "Go East" row | +12 | 0x165 | 0x1c5 | 0x225 |
| 14 | The Seven Tombs: bit 0 = Meshif's "Sail East" row; bits 13/3 Tyrael, 4 Jerhyn | +28 | 0x175 | 0x1d5 | 0x235 |
| 22 | The Guardian: bit 0 or 13 = red portal entry; bit 0/11 = portal open at join | +44 | 0x185 | 0x1e5 | 0x245 |
| 26 | Terror's End (Diablo): bit 0 = killed (the Tyrael greeting and the server travel gate), 9 = greeting heard, 13 = credit | +52 | 0x18d | 0x1ed | 0x24d |
| 28 | Act IV end / Act V intro: bit 0 (and 13) set by the first click on 566; bit 0 = Tyrael's menu row | +56 | 0x191 | 0x1f1 | 0x251 |

(The bot's table `internal/saves/progress.go:68-69` has Hellforge on 26 and Terror's End on 27; decomp73 B1 shows the game's order is the reverse. The offsets above are the game's.)

## 4. Differentials and deviations (d2d against game.exe)

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | Tyrael's greeting selector (LoD): game.exe `FUN_005b4790` (table above) and d2d's `TerrorQuest::talk` (`components/rules/quests_act4.hpp`, fork checkout, bit 0 and not bit 9 -> block 4, bit 8 clear -> block 5) agree on the 6 bit sets: bits 0 / 0+8 / 0+9 / 0+8+9 give (4, 5) / 4 / 5 / none on both sides. d2d also leaves `+0x44` (`portal_due`) unwritten, as game.exe does | V run (game), V read d2d | no deviation |
| D2 | Meshif / Jerhyn / Tyrael lines of quest 14: d2d's checked-headless note (fork `docs/research/re/quests-act2.md`: Tyrael -> 3 / 3 bits 3, 13; Jerhyn -> bit 4; Meshif -> done bits 0, 2, 5, 13) agrees with the V run chain `0x0020 -> 0x2028 -> 0x2030 -> 0x2021`. The game keeps bit 5 and bit 13 and clears bits 3 and 4 on the way; d2d's note lists bit 2 as set at done, which this oracle has no input for (bit 2 comes from the Lair entry mark, not from these lines) | S (fork note), V run (game) | none built; to build: drive `SevenTombsQuest::said` over the 65536 words of the three lines against `d75_q14.py`'s table |
| D3 | Tyrael travel (client row on word 28 bit 0 + server travel on word 26 bit 0, no Act IV level test) | V run (game) | the fork checkout read has no Tyrael row in `apps/d2d/ui.cpp:63-64` (Warriv and Meshif only) and no Tyrael branch in `world/travel.cpp`; whether current upstream has one is U. Build: `d75_row.py client/server` as the oracle against d2d's `cmd::Caravan` handler for NPC 367 |

No deviation is proven with a harness that shows mismatches, so **no PR candidate**.

## 5. Bot findings (described, not changed)

- **F1 (bot only, Group 1 for 0.1.8): `cmd/d2bot/task.go:160` reads Normal in every difficulty.** `status` ends `.Status(0, quest_)`. In Nightmare and Hell the Normal word is already Done, so the row condition is Done at once, no wait and no retry; with the real difficulty's bit still clear the menu has 2 lines and the bottom-anchored click lands on Talk (Q7, Q11, hoprowfix-gate-check G1). Fix: give `saveQuestReader` a `diff func() int` field and use `Status(r.diff(), quest_)`; set it in `newTaskDeps` (`cmd/d2bot/task.go:262-285`) from the live snapshot: `func() int { if s, err := e.Snapshot(); err == nil && s.Player != nil { return int(s.Player.Difficulty) }; return 0 }` (`d2.Player.Difficulty`, `internal/d2/player.go:93`; the game's own getter is the byte at RVA 0x3a060c, V read `FUN_0044dcd0`). The 0-hard-codes at `cmd/d2bot/task.go:129`, `internal/questmem/questmem.go:166,175` and `internal/cheat/save_progress.go:52,79,110` only log or build index tables, no gating. Test: a fake reader with Normal word 0x2001 and Nightmare word 0x200a, `Status(1, ...)` must read Started.
- **F2 (bot only, Group 1): Meshif's row gate.** On main `internal/talk/talk.go:115-118` maps Meshif to `act2_done`; `agent/hoprowfix` maps it to `seven_tombs` (word 14, correct, Q1). Merge hoprowfix, with F1. No change to the Tyrael, Jerhyn, Meshif order.
- **F3 (bot only, Group 1 if hash-stable, else Group 2): the A4 to A5 hop is a click.** `internal/quest/hops.go:64-71` and `internal/quest/dialog.go:114` pick "Travel to Harrogath" gated on `terrors_end`; `internal/task/act4.go:154-165` is a single `StepTalk`. Q5 to Q8: Tyrael's menu open after the kill makes the portal (no pick), the click enters; the row exists only with word 28 bit 0. Change: the node is talk (no pick) then `StepInteract` on 566, as `internal/task/act3.go:258` does for the red portal; wait for the portal object (it appears 5 subtiles east of Tyrael once the greeting plays; allow a second menu open if the speech was cut: the line is sent at speech start, decomp67 Q3 I); ready on word 26 bit 0 (not the in-memory `w.Killed[BossDiablo]` alone). This is decomp72 B1 and decomp73 B2 with the added fact that the greeting, not a row, makes the portal.
- **F4 (bot only, Group 1): word names.** `internal/saves/progress.go:68-69` has Hellforge on 26 and Terror's End on 27; the game has them swapped (decomp73 B1). Until fixed, `hops.go:65` and `dialog.go:114` read the Hellforge word for the Diablo gate. After the swap the Tyrael dialog row should read `act4_done` (word 28 bit 0, Q7), not `terrors_end`.
- **F5 (note): Meshif's greeting clears bit 4** (Q1); a restart between the greeting and the sail reads Jerhyn's post bit unmet but bit 0 set (Meshif's row present). The spec's `quest_state(done)` alternative handles it; no change.
- **F6 (note, A3 to A4): `internal/task/act3.go:247-261` and `internal/quest/hops.go:57-63` as decomp62 B2, B3** (portal open at join for a hero with the bit in that difficulty; click only in mode 2): unchanged by this trace; a Nightmare hero with Normal credit needs the Nightmare kill first.

Group 1 (hash-stable, Go only): F1, F2, F4 (and F3 if the bot's table swap lands with it). All four are bot-only; none changes game.exe, d2d or the lab binary.

## 6. Drill recipe (fork verbs, docs/forkdbg.md; running a game is not allowed here)

| U | Run in the lab (Act 4/2, `debug quest bit`, a throwaway hero) | Expect |
|---|---|---|
| Q1 | Act 2 town, set quest 14 to bits 13+3 (`0x2008`), open Jerhyn, then Meshif; read the quest array after each | Jerhyn: `0x2010`; Meshif: `0x2001`, row "Sail East" on that menu |
| Q1 variant | set quest 14 to `0x2008`, open Meshif without Jerhyn | no row (bit 4 clear) |
| Q5, Q6 | Act 4, word 26 = bit 0 (0x0001), expansion game; open Tyrael's menu, list objects | object 566 5 subtiles east of Tyrael; word 26 bit 9 set; a second open makes none |
| Q6 variant | save and exit after the talk, rejoin | no 566, bit 9 clear, greeting plays again (decomp73 Q12) |
| Q7 | word 28 = 0, open Tyrael: no row; then word 28 bit 0, reopen | row appears, click travels to 109 |
| Q8 | word 28 bit 0 set, word 26 bit 0 clear: click the row | nothing (server needs word 26 bit 0) |
| Q11 | repeat Q1 and Q5 in Nightmare with Normal words set and Nightmare words clear | no row / no greeting in Nightmare |
| line 20000 client | does the client play or send a message id it has no sound for? (0x31 at speech start with 20000) | portal still made; U |

## 7. Matrix cell updates (proposed text)

- `docs/act2.md` (hop): "Meshif's Sail East: word 14 bit 0, set by Meshif's greeting (line 450) when bit 4 is set; bit 4 by Jerhyn's greeting (442) when bit 3 is set; bits 13 and 3 by Tyrael's 302 in the Lair; the greeting clears bit 4 (V run decomp75)".
- `docs/act4.md` and `docs/act5.md:16` (hop): "Tyrael's menu open after word 26 bit 0 plays 20000 and makes portal 566 once; the click enters; the menu row exists only with word 28 bit 0 in the same difficulty; server travel needs word 26 bit 0 (V run decomp75, decomp73)".
- `docs/saves.md` quest word table: add the per-difficulty file offsets of section 3.
- `docs/research/hoprowfix-gate-check-2026-12-10.md` G2 and G3: closed by Q1 and Q5 to Q8 here.

## 8. Dead ends and not run

- The client's reaction to message 20000 (speech file, text) was not read; only the server and menu-open rules ran (U).
- `FUN_0059c860`'s level test (`FUN_0061a1b0 == 0x49`) and the portal helper `FUN_0056d130` are hooked, not claimed; the Tyrael result rests on the three callbacks run natively with the level hook set to 0x49.
- The `+0x44` store search covered `0x5b2f00..0x5b6300` only; a store from outside the record's code is not excluded (I).
- The fork checkout read is an older branch; whether current upstream d2d has a Tyrael travel row is U (D3).

## 9. Scripts (tools/emu, run with `tools/emu/d75_run.sh SCRIPT [args]`, nice 19, lab emulator image)

| Script | Entry | Run time |
|---|---|---|
| `d75_q14.py` | `FUN_0059cb20` over 65536 words x 8 (class, line) pairs, callbacks native | about 70 s |
| `d75_sel14.py` | `FUN_0059c3c0` block selector, 16 bit sets x 8 states x 3 NPCs | 1 s |
| `d75_block.py` | `FUN_005b4790`, Tyrael blocks, 4000 random words | 1 s |
| `d75_row.py client` / `server` | `FUN_004b19a0` row patch; `FUN_0054d750` 0x38 for class 0x16f | 36 s / 65 s |
| (re-run) `d62_mephisto_death.py`, `quest_joins.py 0x14` | decomp62 entries | 26 s |

## Shared-file lines for the merger

BACKLOG: decomp75: hop words for A2->3 (Meshif line 450 sets quest 14 bit 0, chain Tyrael-Jerhyn-Meshif), A3->4 (red portal confirmed) and A4->5 (Tyrael greeting makes portal 566, click enters; row needs word 28 bit 0), per-difficulty offsets, bot fixes F1 to F4 (docs/research/decomp75-hop-words-2026-12-10.md)
INDEX: docs/research/decomp75-hop-words-2026-12-10.md | Hop quest words per difficulty: Meshif, Tyrael portal 566, red portal (decomp75)
CHANGELOG: decomp75: trace of the Act 2/3/4 hop words (which NPC line sets which bit, per-difficulty offsets); bot-only fixes listed, nothing changed
