# Ladder rows in the real game.exe 1.14d, single player (live check for fidelity PR L1)

> status: final 2026-11-29 (agent ladderlive). Tags: V verified live (how said), U unverified. Real game.exe under Wine, hidden instance i5, character Ladlive (fresh Sorceress, clvl 1, CHEATED/IMPOSSIBLE inputs, mechanics only). Not d2d.

## Verdict

| Question | Result |
|---|---|
| Ladder Cube recipe 3 Dol + Chipped Emerald makes a Hel Rune | **YES** (V: the bot's own `Town.Transmute`, output read back with the bot's item reader: `transmute outputs: [r15]`, item `r15 Hel Rune` in the pack) |
| Control, non-ladder recipe 3 Ral -> Ort | **YES** (V: same run, `[r09]` before the Hel transmute, so the cube worked in the run) |
| A ladder-only unique generated in single player | **NOT SHOWN** (U: no cheap route, see below) |
| Ladder runeword Spirit (Tal-Thul-Ort-Amn, 4-socket long sword) | **NO, not made** (V: the sword stayed a "Gemmed Long Sword" with its four runes acting as plain socket mods) |
| Single player is game type other than 0 | **consistent** (V for the premise: a ladder Cube row was taken; U for the mapping: the disassembly claim in `docs/upstream/prs/L1.md` that the Cube test skips a ladder row only when game `+0x6a` and `+0x74` are both 0) |

Reading: the Cube row accepted proves the row test did not fire, so game type (`+0x6a`) is not 0 in this single player game (given the disassembly read, U). The runeword refusal fits the runeword check reading the ladder field (`+0x74`) alone, which is 0 here. Nothing beyond that is claimed.

## How

- Instance i5, Wine game.exe, offline single player, difficulty normal, Rogue Encampment. Tools: `tools/live.sh ladderlive townlive|d2cheat|oog`.
- SETUP writes (declared, ledgered with reasons, made while the character was on the character screen; the .d2s was edited with `d2cheat save Ladlive items=...`, a new key added by this branch: simple items, plus a normal long sword with empty sockets). Nothing was created in game memory.
  - Run 1 (`ladder1`): Horadric Cube, 3 Dol, 1 Chipped Emerald (`gcg`), 3 Ral, all in the pack.
  - Run 2 (`ladder2`): a normal long sword item level 30 with 4 sockets, Tal, Thul, Ort, Amn runes. A first sword at item level 10 loaded with 3 sockets (the game clamps sockets by item level: V, stat 194 read 3); it was dropped on the ground in town and replaced by the item level 30 one (stat 194 read 4).
- Run record: after each `d2cheat runstart` marker only real input: `townlive cube r08 r08 r08`, `townlive cube r14 r14 r14 gcg` (right-click the cube, transfer in, click Transmute, wait, transfer out: `internal/town/cube.go`), and for run 2 `townlive rune <code> lsd` (pick the rune up, click the sword). `d2cheat ledger --since-run ladder1`: **writes after start: 0**; `--since-run ladder2`: **writes after start: 0**.
- Item readout: `townlive state` (bot reader: base code, name, flags, item stats map). The runeword evidence is also a game-window shot (tooltip: "Gemmed Long Sword", the name `TalThulOrtAmn`, Adds 1-60 lightning, 3-14 cold, poison, life stolen, Socketed (4); no Spirit name, no skill bonus lines).
- The save format of the simple items follows the private d2d fork's writer; the game loaded them first time (Cube, runes, gem, long sword all read back with the right base codes and cells).

Note: after the live runs the `townlive rune` and `hoveritem` helpers were refactored (the click moved out of `internal/town` into `cmd/townlive`, for the pointer-call ratchet); the refactored form was not run live (U). The runs above used the first form, same clicks.

## Ladder unique: what remains (U)

No cube recipe makes a unique of a chosen base (the unique rows of cubemain are the exceptional to elite upgrades, which copy an existing unique and are themselves ladder rows, not a generator). The ladder-only uniques (Tyrael's Might, Griffon's Eye, Seraph's Hymn, Metalgrid, Nature's Peace, ...) come only from drops; the repo has no live drop harness that fits a run of about 30 minutes (rings and amulets need very high item level for their ladder uniques). Not run. What remains: farm the unique pick (Hell, a boss with high magic find) until a row with the ladder flag drops, or test the unique upgrade recipe with an exceptional unique in the pack. The disassembly read says the unique pick tests the same two fields as the Cube row, so the Hel result is indirect evidence only.

## Dead ends and lessons

- Item level clamps sockets: a normal weapon needs item level 26 or more for 4 sockets.
- `d2input` key name for the menu is `Esc`, not `Escape`.
- The `d2cheat` allow-list now carries `Ladlive` (built-in, `internal/cheat/policy.go`); `docs/probes/test-characters.md` has the row.

## Left running

Instance i5 is left running, Ladlive alive in town, panels closed. Bring-back: `tools/game.sh start i5` then `D2_INSTANCE=i5 tools/live.sh multi oog "start Ladlive"` (the coordinator owns starting).
