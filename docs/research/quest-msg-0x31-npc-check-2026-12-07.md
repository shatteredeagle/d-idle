# C->S 0x31 quest message: does game.exe check the open NPC? (agent q31check, 2026-12-07)

> status: research, current. Decomp question from `docs/design/quest-verbs-and-ui-text-2026-12-07.md` (E4, R1). Docs only: no game, no d2d slot, nothing pushed or posted. Method: upstream's `tools/emu/disasm.py` (capstone) on the lab `game.exe` 1.14d, read-only; output kept under `~/.cache/q31/`. Ideas and addresses only; no code copied. Tags: V read = read in the disassembly (no emulator run for this trace); I = inferred; U = unverified. Nothing here is V run, so nothing here backs a PR.

## Verdict

**game.exe does not check the open dialog, the interaction state or the distance for 0x31. It trusts the client like d2d does** (V read, with the limits in section 4). What it does check is shorter than a click: the packet size, that the sender is alive and not in state 0x36, the NPC unit id (looked up; the quest handler compares its class), the player's act, and the quest state inside the per-quest handler. d2d's handler has the same effective set (string offered by that NPC now, same level). No deviation, no fork fix needed.

## Q1. The route of 0x31 (V read)

| Step | Address | What it does |
|---|---|---|
| dispatcher | `0054d750` | table at `006e0d18`, 8 bytes per opcode (handler, size flag); opcode 0x31 -> handler `0054ba90`. Opcodes 0x14..0x66 go through a class table at `0054d848`; 0x31 is class 3 = the generic gate below. |
| gate | `0057eec0` with (1, 0, 0) | refuses (0) when the player has state 0x36, has no unit, or is in mode 0 or 0x11 (dead/dying); otherwise 1. With the two zero arguments it does no range or target test. Refused = the handler is skipped, no reply. |
| handler | `0054ba90` | length must be 9, else returns 3 (bad packet). Reads npc id (dword at +1) and string (word at +5) and calls `005443b0`. No other test. |
| builder | `005443b0` | npc id -1: no unit. Otherwise `00552f60(game, id, type 1)` looks the monster/NPC unit up by id in the game's id hash (no level, no distance); not found = null unit, class 0. Builds an event record {game, type 0xb, npc unit, player, class id, string}. |
| fan-out | `005438e0` | walks the game's quest list; for each entry with a handler in slot 0xb (offset `+0xcc`) and the right act (the player's act, via `00620bb0`/`0061a1b0`/`006427f0`) and an active entry (`+0xa` = 1 when the flag arg is 0), calls it. |
| quest handlers | 38 stores of `+0xcc` between `0058772f` and `005bdaa0`, 35 distinct functions (`00586e70`, `00587b00`, `00589580`, `0058b1c0`, `0058c290`, `0058d940`, `0058e990`, `0058f870`, `0058fa90`, `0058fdd0`, `00590980`, `00591490`, `00592250`, `00594960`, `00595c60`, `005983e0`, `00598640`, `00598a70`, `005997f0`, `0059af50`, `0059bd70`, `0059cb20`, `0059e0e0`, `0059e3c0`, `0059ebe0`, `005b36a0`, `005b39a0`, `005b4670`, `005b6100`, `005b6c60`, `005b6ed0`, `005b7740`, `005b8060`, `005b9240`, `005ba320`, `005bb210`, `005bc5a0`) | Each compares the event's class id with the NPC it serves (examples: `0058fdd0` 0x94, Akara; `0059ebe0` 0xb1; `00586e70` 0x1ff, Larzuk; `0058fa90` 0x9b), then the string, then the quest flags (`0065c310`/`0065c360`/`0065c3a0`). |

## Q2. Is an interaction, dialog or distance test anywhere on that path? (V read, I for "nowhere")

- The waypoint packet shows what a range test looks like: `0054c5d0` calls `00549570`, which looks the object up (type 2) and compares acts. `00549570` has no caller among the 38 quest handlers or in `005443b0`/`005438e0` (grep of the full linear disassembly: 0 call sites inside them).
- Callees of all 35 quest handlers (sorted by use): quest flags `0065c310`/`0065c360`/`0065c3a0`/`0065c3e0`; pcdata `006221a0`; timers `005537d0`; text, sound and state helpers `005443xx`-`00546xxx`; table lookups `006335f0`, `006253b0`. None reads the player's interact target, a dialog flag or computes a distance (I: I read the call lists and the first screens of `00586e70` and `0058fdd0`, not every instruction of the 35).
- One consequence (V read): a hero can be on the other side of the level and still get Akara's reward by sending the packet, if the NPC unit exists in the game and the quest state is right.

## Q3. d2d's handler (V read, fork source read-only)

`components/game/world/commands.cpp`, the `cmd::QuestMessage` arm:

- dropped when the quest layer is hosted or the NPC index is not in the level's NPC list (game.exe: a missing unit gives class 0, which no handler matches, same effect);
- the journal message (operate_fn kJournal) and the Moldy Tome are accepted without an NPC, as game.exe's handlers `0059...` do (the code comment cites `00594960`);
- otherwise `quest_talk(hc_idx)` must contain the string (the NPC offers it now), then `act1_said` .. `act5_said`.
- No interact, dialog or distance test. The gate game.exe applies before the handler (dead, state 0x36) is a separate question in `World::apply` (I: `fight.dead()` is checked for other commands; not checked here for 0x31).

## Deviations

| ID | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | NPC found by id game-wide, class compared per quest handler | NPC index in the hero's level list, `quest_talk` of that NPC | I (same effect for a legal client) | Yes, could be built: native `005443b0` + `005438e0` with a stub unit table, inputs (class id, string, quest flags), oracle = which flags the handler sets, as `tools/emu/wp_refuse.py` does for 0x49. Not built here. |
| D2 | `0057eec0` drops 0x31 while dead or in state 0x36 | not shown for 0x31 | U | Same harness style: the gate is a small function; run it with a zero player block and modes 0, 0x11 and state 0x36. |

No D about the question asked: neither side checks dialog, interaction or distance.

## Bot findings

B1. The verb layer's own check (talk open, NPC in reach) is stricter than game.exe's. That is fine for play (it matches a real click; the client does the check in the original game) and must not be described as a game.exe rule. Nothing to change. The design doc's R1 can say: game.exe is as permissive as d2d (V read).

## PR candidate

None. There is no d2d deviation here, and nothing in this trace is V run.

## Drill recipe (for a later U)

In the lab with a throwaway character in Act 1, with the fork's `quest hear` verb: (1) stand far from Akara with the quest due, send the message for her greeting by id; expect the reward as in game.exe (V read predicts yes). (2) Send it with a wrong NPC id (a different NPC): expect no change in both. (3) Send it while dead: expect no reply in game.exe (`0057eec0`); compare d2d (D2).

## Matrix-cell update (proposed text)

For the quest verb design doc, R1: "game.exe's 0x31 path (`0054ba90` -> `005443b0` -> `005438e0` -> the quest handlers at slot `+0xcc`) has no interaction, dialog or distance test; it checks the sender's state (`0057eec0`), the NPC's class and the quest state. V read, not V run."

## Shared-file lines for the merger

BACKLOG: q31check: game.exe 0x31 quest message trusts the client like d2d (V read, no deviation, no PR) - docs/research/quest-msg-0x31-npc-check-2026-12-07.md
INDEX: research/quest-msg-0x31-npc-check-2026-12-07.md: does game.exe check the open NPC for the 0x31 quest message (no)
CHANGELOG: none (docs only)
