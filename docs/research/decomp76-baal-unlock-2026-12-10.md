# decomp76: Baal's death, the unlock and the hop to the next difficulty, game.exe vs d2d vs bot (2026-12-10)

> status: current, 2026-12-10 (card decomp76, Sonnet; docs and tools/emu only: no game, no Go change, no fork change, nothing pushed or posted). Method of [decomp58c](decomp58c-duriel-hf-verify-2026-12-10.md): each oracle starts at the real entry of the function whose behaviour is claimed, with the calls before it: here `FUN_00543a30` (the monster-died event) -> the record slot -> the per-player walk -> the callbacks, and the record's own init `FUN_0058e500` builds the slot table. Follows [decomp70](decomp70-act5-2026-12-10.md) Q14/Q15 and [decomp72](decomp72-act5-verify-2026-12-10.md).

Tags: **V run** game.exe's own code under the emulator on the worker host (game.exe 1.14d, sha256 6310...adaaf) and compared with a rule read from the disassembly beforehand; **V read** disassembly read (`tools/emu/dc22_dis.py`); **V read d2d** d2d source of the upstream checkout 8a3cb678; **D** MPQ table; **I** inferred; **U** unverified.

## 0. Verdicts

1. **What Baal's kill writes (V run, 264 cases, 0 mismatches).** Quest word 0x28 (quest table word 40, Eve of Destruction) bits 13 and 0 (0x2001), and the save header's progression byte = max(old, 5 x difficulty + 5) on an expansion character (4 x difficulty + 5 classic). Both are written by `FUN_0058dd30`, called from the Baal record's death slot `FUN_0058df20`, and the game is saved (`FUN_0052e2a0`) after them, in the same call.
2. **Only players IN level 132 (the Chamber)** with neither bit 0 nor bit 1 of word 0x28 get that; everyone else without bit 0 gets bit 14. The party (any member with bit 13, in an Act 5 level, no bit 0/1) gets the same through `FUN_0058dc60` (V run, 63 cases). A hero who fights Baal from the Throne (131) or the town gets bit 14 and **no unlock**.
3. **The next difficulty is the progression byte, nothing else.** Character select (`FUN_00439840` -> `FUN_00439780`) shows the difficulty box when the progression is >= 5 (expansion; >= 4 classic) and enables Hell only from >= 10 (>= 8 classic): V run for the Hell rule (64 cases), V read for the ask. d2d has the same box (`asks_difficulty`, V read d2d).
4. **The G7 synthetic save is PARTIAL (section 4).** Detection by bit 0 is faithful; the word value (0x8001 vs the game's 0x2001), the progression byte (0 vs 5 x (d + 1)) and the active-difficulty bytes are not what the game writes.
5. **The bot cannot hop (new, V read d2d and bot).** `okDifficulty` refuses Nightmare and Hell, and the char-select start sends only `Return`; for a hero with progression >= 5 (right after the Baal kill, and every Nightmare or Hell hero) `Return` opens the difficulty box instead of entering, and no key is sent to pick one: every restart of such a hero waits in `WaitInGame` until its timeout. Fixes in section 3 (B1, B2).
6. **No PR candidate** (section 5).

## 1. Questions

| Q | Question | Answer | Where | Tag |
|---|---|---|---|---|
| Q1 | How does Baal's death reach the quest code? | `FUN_00543a30` walks the dying unit's quest record list and calls each record's slot `+0xc0`. Eve record = id 0x24 (word index `[rec+0xe0]` = 0x28 in the run; the record init `FUN_0058e500` writes `+0xc0 = FUN_0058df20`, `+0xd4 = FUN_0058e430` (join), `+0xd8 = FUN_0058e3f0` (leave), state `+0xc = 0`; the bind to monster class 0x220 = 544 is the bind switch, V read d2d `mon_bin[kBaal]`). The oracle runs init and the dispatcher natively | `0x543a30`, `0x58e500..0x58e57b`, `0x58df20` | V run, V read |
| Q2 | What does `FUN_0058df20` do, in order? | Record not open (`[rec+9]` = 0): nothing (no state change, no save; 36 of the 264 cases). Else log 4 to every client (`FUN_00544300`); with a killer: `bVar` = killer's word 0x28 bit 0 **clear before the shares**; `+0x88` (count) = 0; the per-player walk `FUN_005537d0` runs four callbacks in this order: `0x58dea0` (Chamber share), `0x58dd90` (party share, only for players with bit 13), `0x58dde0` (bit 14 for those without bit 0), `0x58de30` (S->C 0x5d {0x24, 2} to players with bit 13); then **if bVar** one gold pile per counted player (`+0x88`) at Baal: range 1500 + 6000 x diff .. min(3000 + 6000 x diff, 0xffff), `FUN_004bc500` on the quest seed `FUN_005438b0`, dropped by `FUN_0055b030`; then **the save `FUN_0052e2a0` (whenever there is a killer, bVar or not)**; then record state 5 (`[rec+0xc]`); then missile 625 (650 frames, Tyrael after it: V read d2d, decomp70 Q14) | `0x58df20..0x58e116` | V run (order of the recorded calls; ranges 1500..3000, 7500..9000, 13500..15000), V read |
| Q3 | Who gets bits 13 and 0? | `FUN_0058dea0`: bit 0 of 0x28 not set, the player has a room, the room's level is **0x84 = 132**, and bit 0 and bit 1 both clear -> `FUN_0058dd30`. No killer test, no clvl test (Baal has no credit level), not the Throne (131), not Harrogath. The rest without bit 0 (including a hero with bit 1 in the Chamber) gets bit 14 (`0x58dde0`). Killer already holding bit 0: nothing for the killer, no gold, but the save still runs | `0x58dea0`, `0x58dde0` | V run (264 cases over difficulty 0..2, expansion and classic status, progression 0..20, killer level 132 / 131 / 109, bit 0 or bit 1 already held, record open or shut, two or three extra players in 132 / 131 / 1) |
| Q4 | What does `FUN_0058dd30` write? | Word 0x28 bits 13 then 0 (`FUN_0065c360`); `FUN_00538680(char info, 5)` with the game's difficulty byte `[game+0x6d]` as the stacked argument; then `+0x88 += 1` on record 0x24's data. The char info is `[player data + 0x9c]` (`FUN_005531c0`); `FUN_00538680` treats its word at `+0xa` as: low byte = the d2s status byte (header 0x24, 0x20 = expansion), high byte & 0x1f = the progression (header 0x25); factor = 5 if the 0x20 bit is set else 4; new = factor x difficulty + arg; **stores new only if new >= current** (so a re-kill or an older difficulty never lowers it); the top three bits of the byte 0x25 are kept. Results: Normal 5, Nightmare 10, Hell 15 (expansion); e.g. progression 4 -> 5, 5 -> 5, 10 in Normal stays 10, 20 stays 20 | `0x58dd30`, `0x538680`, `0x5531c0` | V run |
| Q5 | The party share | `FUN_0058dd90` (for a player with bit 13) asks `FUN_00554630` for a party id; not 0xffff -> `FUN_00540510` walks the party with `FUN_0058dc60`: a member without bit 0 and bit 1, whose level (via `FUN_00620bb0` -> `FUN_0061a1b0` -> act table `FUN_006427f0`) is act index 4 (**any Act 5 level**: 109, 118, 120, 131, 132 all count; Act 4 level 102 and town 1 do not) gets bits 0 and 13 and the same progression write (`0x180` line, edx 5) | `0x58dd90`, `0x58dc60` | V run (63 cases, 0 mismatches), V read |
| Q6 | Is the word saved as 0x2001? | Memory: 0x2001 right after the kill. On disk U: `FUN_0052e2a0` (the save) was hooked, not run, so the bytes of the d2s quest block are not shown; the quest buffer is the 96-byte block of the d2s (docs/saves.md word 40 at block offset 0x50), so the saved word is expected to equal the memory word (I). Later bits (viewing the log ORs 0x1000, 0x3001; a later join sets bit 10 below) are not part of the kill | `0x52e2a0` | I, U |
| Q7 | What does re-entering a game do to the Eve word? (join slot `FUN_0058e430` and leave slot `FUN_0058e3f0`, run natively, 3 difficulties x 9 words x 3 progressions) | Join: if bit 0 **or bit 15** is set (and for bit 0 or 15 only), set bit 10 and the progression = max(progression, 5 x (d + 1)); words 0x0002, 0x0008, 0x2000, 0x4000 change nothing in the bits (0x0008 puts the record in state 3). Leave: sets bit 10 when bit 0 is set. So the saved word after a restart is 0x2401 (not 0x2001), and **a save with bit 0 or 15 set but progression 0 is repaired by the first game entered** (the synthetic fixture of G7 is such a save) | `0x58e430`, `0x58e3f0` | V run (`decomp76-join.txt`, no mismatch rule, reported) |
| Q8 | What does character select do with the progression? | Ask for a difficulty only when progression & 0x1f >= 5 (expansion) / >= 4 (classic), in single player or hosting (`FUN_00439840` at `0x439a7f..0x439a9f`); the box (`FUN_00439780`, ECX = progression, EDX = 0x20 for expansion) shows Normal and Nightmare and **enables Hell only when progression >= 10 (LoD) / >= 8 (classic)**. The char list title tier (`0x447d5e`) is 1, 2, 3 at 5, 10, 15 (LoD) / 4, 8, 12 (classic). Below 5 the game starts Normal with no box | `0x439840`, `0x439780`, `0x447d5e` | V run (Hell rule, 64 cases, 0 mismatches: `decomp76-diffbox.txt`), V read (the ask, the tiers) |
| Q9 | Where does the new game start, and what must the hero do to leave Act 5? | The unlock is complete at the kill (Q2: saved after the writes). Nothing else is needed: no Tyrael talk, no portal 565, no menu in Act 5. Leaving is Save and Exit, then OK at character select, then the box, then a click or key of the difficulty (d2d: keys R, N, H). The pick sets the chosen difficulty byte 0xA8..0xAA bit 7 and keeps that difficulty's act byte; a never-played Nightmare starts at its act byte 0 = Act 1 (I; d2d code `main.cpp:1319`, V read d2d). Tyrael (0x209, missile 625 end) and the "last portal" object 565 (OperateFn 72: with bit 13 to Harrogath, a save, cinematic 7) are optional, decomp70 Q14 | `0x58e920`, `main.cpp:1306..1321` | V read d2d, I |
| Q10 | Which byte gates the box in the d2s header? | Header byte 0x25 (progression, low 5 bits; bits 5..7 preserved, never read), with 0x24 bit 5 selecting the factor. The three bytes 0xA8..0xAA are the per-difficulty act and "last played" bit 7, not an unlock flag | `0x538680`, `0x4379e0` | V read, V run (writer) |

## 2. Deviations d2d vs game.exe

| D | Rule on both sides | Tag | Differential |
|---|---|---|---|
| D1 | Chamber test. game.exe: each player's **own** level is 132 (`FUN_0058dea0`). d2d (`world_quests_act5.cpp` around the Baal block): `in_chamber = level->id == kChamber` of the **kill**, applied to every player. Equal alone; with a second player on the Throne (131) at Baal's death game.exe gives bit 14, d2d would give 13 and 0 | V run (game), V read d2d | Yes, cheap on the game side (done: `kill.txt` "other ... 131" rows). d2d side needs the world harness (not built); the bot plays alone, so no effect on it |
| D2 | Difficulty used by the progression write. game.exe: the game's difficulty `[game+0x6d]`. d2d `open_act`: `header.active_difficulty()` (the 0x80 bit of bytes 0xA8..0xAA). Equal in single player | V run (game), V read d2d | The game side is run; d2d side not built |
| D3 | The gold: game.exe calls `FUN_004bc500(seed, 1500 + 6000 d, min(3000 + 6000 d, 0xffff))` (arguments run); d2d `store_range(diff x 6000 + 1500, min(diff x 6000 + 3000, 0xffff))` and its comment says "1500..2999". Whether the upper bound of `FUN_004bc500` is inclusive or exclusive was not run (hooked) | V run (args), U (bound) | Yes: run `FUN_004bc500` natively on the same seed against d2d's `store_range`; not done |
| D4 | The ask and the Hell rule at character select: same thresholds (5 / 10, classic 4 / 8) in both | V run (game), V read d2d (`frontend.hpp:90..93`, `main.cpp:1306..1310`) | Done for Hell (`d76_diffbox.py`); the ask threshold is V read only |

Nothing here is a deviation that changes the single-player bot's game.

## 3. Bot findings (described, not changed)

| B | Today | Rule | Minimal fix (bot only) |
|---|---|---|---|
| B1 | `internal/d2denv/proc.go:426` `okDifficulty` returns `ErrUnsupported` for anything but Normal; `internal/d2dinput/lifecycle.go:77..78` refuses `Spec.Difficulty != 0` ("no flag"). The hop `ensureDifficulty -> Cycler.NewGame(ctx, "nightmare")` (`internal/bot/goal.go:1275..1315`) therefore fails the first try and sets the ban (`diffBan`) | Q8, Q9: d2d has a box, so the hop is a keypress, not a start flag | Drop the refusal; carry the wanted difficulty to `Start` (B2) |
| B2 | `internal/d2dinput/lifecycle.go:174..180`: for an existing save the start sends `Return` and `WaitInGame` waits for `screen=ingame`. For a hero with progression >= 5 (**right after the Baal kill, and every Nightmare or Hell hero**) `Return` opens the difficulty box (V read d2d `main.cpp:1306..1310`; game.exe the same, Q8) and the character does not enter. Every `LeaveGame` with `Reenter` (`internal/d2denv/proc.go:489`, `EnterGame(ctx, "")`) after the kill, a chicken, or a crash hangs until the timeout | Q8, Q9 | After `Return`, when the save's progression byte (`saves.Progress.Progression`) is >= 5, send the key of the wanted difficulty (R, N, H = normal, nightmare, hell; Hell only when progression >= 10) once the box is up (poll `state` for the screen or send after a short wait); the wanted one is the hero's current difficulty for a restart (the 0xA8..0xAA "last played" bit) and the target for a hop. Unit-test with the fake controller on two builds (Sorceress, Paladin) and difficulties 0, 1 |
| B3 | `internal/saves/progress.go:226` `int(p.Progression) >= 5*d` reads the whole byte and has no classic factor (4) | Q10: the game uses `byte & 0x1f`; factor 4 classic. The bot plays LoD only, so classic is unreachable; the mask matters only if bits 5..7 are ever set (never seen) | `int(p.Progression & 0x1f)`; keep 5 (LoD only) with a comment |
| B4 | `internal/saves/progress.go:227..229` also marks the next difficulty `Unlocked` when the previous Eve word is Done, **not a game rule** (the game asks only from the progression byte). With the fixture of G7 (word set, progression 0) the bot says "unlocked" while character select shows no box until one game is entered (Q7 repairs it at the first join) | Q7, Q8 | Keep as a hint but let the hop wait for `Progression >= 5 (d + 1)` read from the save after a Save and Exit; the same Normal entry that repairs it costs one game |
| B5 | After the kill the hero stands in the Chamber; the campaign step ends at `StepKill` (`internal/task/act5.go:247..258`, `killed` from the kill event, not from the quest word); `ensureDifficulty` needs `InTown` (`internal/bot/goal.go:1292`) and walks to town through `Town.ToTown`. Whether a Town Portal or any exit from level 132 works was not traced (U); there is no Tyrael or portal-565 step and none is needed (Q9) | Q9 | Add a fast path: after `Killed` at 132, wait for the save (the game saves in the kill call), then Save and Exit and enter with the Nightmare pick; do not rely on the town walk. Drill U1 below |
| B6 | The quest layer reads the Eve word as Done through bit 0 or bit 15 (`internal/quest/state.go` `Interpret`; `internal/quest/baaldone.go:12`). Bit 0 is what the game writes (0x2001), so the live path (T2, memory) and the save path (T1) both work. The comment still says "U ... never checked against a character that killed Baal" | Q2, Q3, Q4 | Update the comment: bit 0 and bit 13 at the kill, V run decomp76; bit 15 is only a stored "done earlier" state read by the join slot (no writer found, Q7) |
| B7 | `cmd/d2bot/automation_baal_synth_test.go:22,28..39`: the fixture writes 0x8001 and no progression byte | section 4 | Add the real bytes to the fixture (section 4) and keep 0x8001 as a second hero |

## 4. Is the synthetic G7 save faithful? Verdict: PARTIAL

[docs/probes/baal-unlock-synthetic-2026-12-10.md](../probes/baal-unlock-synthetic-2026-12-10.md) builds v96 saves by hand and runs them through the real scan, detection and ledger path. Compared with what game.exe writes at the kill (Q2..Q4, V run), byte by byte (Normal; NM and Hell shift the offsets by 96 x d and the progression to 10 and 15):

| Byte(s) | Synthetic fixture | game.exe at the kill (Normal) | Same? |
|---|---|---|---|
| file 0x1a9..0x1aa, quest word 40 (0x14f + 10 + 96 x d + 80) | 0x8001 (bits 15 and 0) | 0x2001 (bits 13 and 0); 0x3001 once the log is viewed (U), 0x2401 after the next game start (Q7) | **No**, bit 0 yes |
| header 0x24 (status) | 0x20 (+0x04 hardcore) | unchanged | yes |
| header 0x25 (progression) | 0x00 | 0x05 (Nightmare kill: 0x0A; Hell: 0x0F; never lowered) | **No** |
| header 0xa8..0xaa (difficulty bytes) | 0xa8 = 0x80 always, also for the Nightmare hero whose Nightmare Eve is "done" | the difficulty played keeps bit 7 (a Nightmare Baal kill means 0xa9 bit 7, 0xa8 cleared, I from d2d `main.cpp:1319`) | no (harmless to the detection) |
| other Eve-related bytes | none | none (record state 5 and the gold piles are not saved) | yes |

What the test proves anyway: the scan, `quest.BaalDead` (bit 0), the ledger and the gate unlock from a word that has bit 0 set; bit 0 is what the game writes, so the detection is faithful for the real signal. What it does not prove: reading a word with bit 13 and no bit 15 (the real value), the progression-based unlock (`saves/progress.go:226` was bypassed through the Eve fallback at line 227), and that the next-difficulty entry works (Q7, B1, B2). The fixture's world cannot be produced by a game run (progression 0 with bit 0 set is repaired at the first join), so it is "mechanics only", as the probe note says.

Proposed fixture bytes (bot-only, for the card that fixes B7): per done difficulty d, word 40 = 0x2001 (a second hero 0x3401), `h[0x25] = 5 x (d_max + 1)` where d_max is the highest done difficulty, `h[0xa8 + d_max] = 0x80` and the others 0; add the control hero with word 0x2000 (bit 13 only: not done) and the party case is not needed.

## 5. PR candidate

**No PR candidate.** No d2d deviation is proven with a differential that shows mismatches before the fix: D1 to D3 have the game side run (or runnable) but the d2d side was not built, and none changes a single-player result. A verifier must re-run `d76_baal.py` from the real entry before anything is drafted.

## 6. Drill recipe (lab, later; nothing was run)

Prereqs: lab binary of docs/d2d-fork.md, one hidden slot, a throwaway character (mechanics only, docs/probes/test-characters.md CHEATED/IMPOSSIBLE rule), verbs of docs/forkdbg.md and docs/forkcheats.md (`debug goto <level>`, `debug quest set|bit|list`, `debug mon set`, `step N`, `dump quests`).

| U to confirm | Steps | Expected |
|---|---|---|
| U1 the kill unlock | `debug goto 132`, kill Baal (or `debug mon set` to near death), `dump quests`, read the d2s progression byte with the lab save read | word 40 bits 13 and 0; progression 5 x (difficulty + 1); a hero killing from 131 gets bit 14 and no progression change |
| U2 the saved bytes (Q6) | right after the kill, without Save and Exit, read the save file | quest word equals the memory word; progression byte already written (the game saves in the kill call) |
| U3 the box | restart that character with `--start-screen charselect` and `Return` | the difficulty box (Normal, Nightmare; Hell only at progression >= 10); `Return` alone never enters; keys R, N, H pick |
| U4 the join repair (Q7) | a save with word 40 = 0x8001 and progression 0: enter Normal, leave, read the file | bit 10 set (0x8401) and progression 5; the next restart shows the box |
| U5 Hell button | progression 9, 10 | button only at 10 |
| U6 exit from 132 | after the kill, cast a Town Portal in 132 (B5) | portal allowed or refused: record it |

## 7. Matrix-cell updates (proposed text)

- decomp70 Q14/Q15: "V run decomp76: word 0x28 bits 13 and 0 and progression max(old, 5 x (difficulty + 1)) by `FUN_0058dd30`; the game saves in the same call; credit needs the player's own level 132; Q15's 'neither was seen' -> now run (the on-disk bytes still U)".
- docs/progression/difficulty.md section 3 "Unlock (game rule, S) ... writes `progression` (U)": "the unlock is the progression byte only (V run decomp76), asked at character select from 5, Hell from 10; the Eve word is not consulted".
- docs/progression/difficulty.md section 2/open question 1 (does the dialog appear): "it appears for progression >= 5 (LoD), on every start (V read game.exe and d2d), not only the first".
- docs/probes/baal-unlock-synthetic-2026-12-10.md: add "verdict decomp76: partial; detection by bit 0 faithful, word and progression byte differ".
- docs/act5.md Baal row: "kill must be in 132 for credit; saved at the kill".

## 8. Dead ends and limits

- The d2s save writer `FUN_0052e2a0` was hooked, not run: the bytes on disk are I (Q6).
- A writer of quest bit 15 (0x8000) was searched (an immediate `push 0xf` in front of `FUN_0065c360`): none found; bit 15 is read by the join slot only, so the bot's "bit 15" reading is harmless but unexplained (U).
- The gold roll `FUN_004bc500` (inclusive upper bound) and the missile 625 / Tyrael path were not run.
- Whether a Town Portal works in level 132 and how the bot leaves it was not traced (B5, U6).
- The box's exact UI (button positions, key bindings R, N, H) are d2d's code read, not game.exe's controls; game.exe's hotkeys are U.

## 9. Reproduce

```
tools/emu/d76_run.sh OUTDIR     # kill.txt party.txt join.txt diffbox.txt; each prints its mismatch count (0 expected)
# disassembly: . $D2_EMU_DIR/env.sh; $PY tools/emu/dc22_dis.py 0x58df20 0x200
# the committed runs: docs/research/data/decomp76-{kill,party,join,diffbox}.txt
```

## 10. Missing glossary terms (for the report)

"Progression byte" (d2s header 0x25, 5 x completed difficulty plus acts), "difficulty box" (the character-select popup that appears from progression 5), "Eve credit" (being in level 132 at Baal's death).
