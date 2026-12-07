# Imbue and sockets without the NPC dialog: game.exe vs d2d, and a fork verb (agent imbuesock, 2026-12-07)

> status: research, current. Owner idea (scope corrected 2026-12-07): the REAL quest reward (Charsi's imbue, Larzuk's sockets) is spent through a fork verb instead of the town dialog, whose d2d version has no Imbue line (`internal/town/npc.go` EntryImbue note, #2378). No bot-side reward ledger (not wanted); extra gold-bought uses stay a later design hook only. Docs only: no game, no Go, fork read-only. Method: linear disassembly of the lab `game.exe` 1.14d (`~/.cache/q31/all.txt`, the capstone dump of the 0x31 trace), same as `quest-msg-0x31-npc-check-2026-12-07.md`. Tags: V read = read in the disassembly or the fork source; I = inferred; U = unverified. Nothing here is V run, so nothing backs a PR.

## Verdict

1. The reward is spent by ONE game.exe function, `00579d60` (the C->S 0x38 NPC-transaction handler body), reached from `0054bca0`. Its Charsi arm (NPC class 0x9a) imbues, its Larzuk arm (class 0x1ff) adds sockets. Both test the quest's "reward pending" bit and clear it afterwards (V read).
2. A verb can send that message without any open dialog (no dialog test anywhere on the path), but game.exe DOES require the NPC to be in range (50 units, box test) and in the same act, unlike 0x31 (V read). The game's own eligibility and one-use checks stay, because the verb only sends the client message. No memory write is needed (the fork already has the message, `cmd imbue`). So this idea needs no new ADR as long as the verb is a message sender; only a verb that wrote memory would fall under ADR 0014 (I).

## Q1. Which function does what (V read)

| Step | Address | What it does |
|---|---|---|
| opcode table | `006e0d18 + 8*0x38` | handler `0054bca0`, size flag 1; class 3 in `0054d848`, so the same entry gate as 0x31 (`0057eec0`: refused when dead, mode 0x11 or state 0x36) |
| packet | `0054bca0` | length must be 13, else 3 (bad packet). Dwords: +1 kind, +5 NPC unit id, +9 item unit id. Calls `00548f80(player, npc id, type 1, range 0x32)`; only when it returns 0 does it call `00579d60(kind, npc, item)` |
| range and act gate | `00548f80` (distance `00548ef0`) | looks the NPC up by id (`00552f60`); not found = 1; the NPC's act differs from the player's (`00620bb0`/`0061a1b0`/`006427f0`) = 2; |dx| or |dy| of the two positions above 0x32 = 1. Any non-zero = the transaction is skipped, no reply |
| body | `00579d60` | looks the NPC up again, needs a monster unit with data, kinds 1, 2, 3 (buy, sell and the others) go elsewhere; any other kind falls to the class chain at `00579f32` |
| item must be on the cursor | `00578610` | true only when the player's cursor item (player +0x60) has the unit id sent. Otherwise the arm returns 3 |
| Charsi arm (class 0x9a) | `00579f43`..`0057a1c0` | quest test, item test, build, reply (below) |
| Larzuk arm (class 0x1ff) | `0057a26b`..`0057a494` | quest test, item test, sockets, reply (below) |
| Anya (0x200) | `0057a499` | same shape (personalize), not asked here |

Charsi arm: cursor check (`00578610`); quest record of the player's act via `00543520`; `65c310(record, 3, 1)` = test bit 1 of quest 3 (Tools of the Trade). Bit clear: reply byte 7 (refused) plus `00563c00`, which puts the item back. Item test `0062c590` (refuses quality and flag cases; d2d: only unsocketed low, normal or superior). Then the old item is made into a rare (quality 6, item level from the character level: `00558200` result, +4 when above 5) by `00558d90`, the new item replaces it on the cursor, and `00591790` runs: `65c360(rec,3,0)` sets bit 0 (reward granted), `65c3a0(rec,3,1)` clears bit 1 (pending), and when bit 15 is not set it switches the quest entry off. Reply: S->C 0x58 with byte 6 (done) or 7 (refused).

Larzuk arm: same cursor check; `65c310(rec, 0x23, 1)` (quest 0x23, Siege on Harrogath, bit 1); item test `0062c770`; socket count from `0062bc20` (item type tier by item level, capped, `00627e70`, `0062bcb0` stores it), flag 0x800 set (`006280d0`), item replaced on the cursor, then `005877c0`: set bit 0, clear bit 1 of quest 0x23. Reply 0x58 byte 6 or 7.

Bit helpers (V read): `00410b10` sets, `00410b30` tests, `00410b50` clears bit `quest*16 + bit` of the quest array at `record[0]`.

So the one-use limit is exactly the pending bit (bit 1): the arm needs it set and the success path clears it, in the game's own code (V read).

## Q2. Can a fork verb reach it, and with which checks?

- Message path: C->S 0x38 `{kind, npc id, item id}` with the item already on the cursor (0x19 ToCursor first, as `quest service` in `docs/design/quest-verbs-and-ui-text-2026-12-07.md` E7 does). No dialog, panel or "talk open" flag is read on the path (I: call lists of `0054bca0`, `00548f80`, `00579d60` read, not every instruction of the 3000-line body).
- Range: game.exe needs the player within 0x32 units (square) of the NPC and the same act. A verb must first walk up (as `quest talk` does) or refuse with a `dist` error. This is stricter than 0x31 and is the one difference to the 0x31 finding.
- Eligibility: item test (`0062c590` / `0062c770`), quest bit, cursor match are the game's, kept.
- d2d (fork source read-only, branch worktree `wt-armorhit`, `components/game/world/commands.cpp` Imbue arm): requires the NPC index in the level list and a held item, then per NPC: pending bit 1 and `rules::imbuable` / `socketable`; imbues; `tools.imbued(quests())` consumes the bit. No distance check, no act check (V read). Same bit as game.exe.
- Memory writes: none needed for the message route. `cmd imbue <npc> [item]` exists (E9). A verb that wrote the quest bit or the item itself would be INSTRUMENTATION or SETUP only if declared; it would be a crutch inside a measured run (docs/cheats.md, AGENTS.md CRUTCH RULE). A new ADR is needed only if the owner wants memory writes or gold-paid extra uses (ADR 0029 covers one player-paid vault cost only). Approval is the user's own decision, never an agent's.

## Q3. Run labels (docs/process/run-labels.md)

- A verb that sends the game's own message and spends the real pending bit once is not a write after the start: the game writes its own state. Earned stays honest (I; to confirm with the runner's `writes after start` ledger line, U).
- It still replaces the click path, so a run's judgment must not claim the town UI was exercised (the dialog is the thing skipped).
- Gold-bought extra uses would be a design extension: they are not the vanilla reward, so such a run would need its own label basis (a declared extension, not Earned) until the owner defines it (I).

## Deviations

| ID | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|
| D1 | 0x38: NPC within 0x32 units (box) and same act, else dropped (`00548f80`) | no range or act test in the Imbue arm | V read both | Could be built: native `00548f80`/`00548ef0` with two stub units (positions 49, 50, 51; act equal/unequal), oracle the return value 0/1/2, as `tools/emu/wp_refuse.py`. Not built here |
| D2 | the entry gate `0057eec0` drops 0x38 while dead or state 0x36 | not shown for Imbue | U | small function; run it with a zero player block |
| D3 | imbue ilvl = `00558200` result (+4 above 5), quality rare | `imbue_item(..., clvl, rng)` (fork test pins ilvl 12 for clvl 8) | I (consistent) | native `00558d90` run is heavy; skip unless the rare roll matters |

No PR candidate: D1 is read only on both sides (no V run), and a legal client cannot trigger it (a click walks to the NPC).

## Bot findings

B1. `internal/town/npc.go` (EntryImbue note) and `internal/town/imbue.go` drive the dialog click flow that d2d cannot show; the message route does not need it. Nothing changed here.
B2. `docs/design/quest-verbs-and-ui-text-2026-12-07.md` E7 says the World checks quest bit and item rule; add that game.exe also checks range (D1) so the verb must stand near the NPC.

## Open questions for the fork author

1. Does `quest service` already refuse when the hero is more than 50 units from the NPC (game.exe drops it silently)?
2. Which `kind` value does a fork Imbue send, and does d2d accept kinds 1 to 3 for these NPCs (game.exe routes them to buy/sell)?
3. Return codes: game.exe ends the Charsi arm with 0x58 byte 6/7; does d2d answer 7 when the pending bit is clear (refused, item back to the pack)?
4. Does the d2d Imbue consume the bit when the item test passes only? game.exe checks item then bit order differently per arm (Charsi: bit first, Larzuk: bit first).
5. Should the verb also handle Anya (`0x200`)? Same message.

## Drill recipe (U to confirm later; not run here)

Lab binary (docs/d2d-fork.md), throwaway character with the Malus (docs/forkcheats.md): (1) `quest talk charsi` NOT sent: stand 60 units away, `quest service <axe>`; expect refusal on both sides (D1). (2) Walk within range, no dialog open, `quest service`: expect item imbued, bit 1 cleared, bit 0 set (`quest status`). (3) Repeat: refused, item back. (4) Same for Larzuk after Siege.

## Matrix-cell update (proposed text)

For the quest-verb design doc E7: "game.exe 0x38 (`0054bca0` -> `00579d60`, Charsi arm class 0x9a, Larzuk arm 0x1ff) needs the NPC within 0x32 units and the same act, the item on the cursor, and the quest's pending bit (quest 3 / 0x23, bit 1), which success clears (`00591790`, `005877c0`). No dialog test. V read."
