# timedstate D4, link C5: does anything in game.exe end a Taunt state that has no end?

> status: current, 2026-12-27 (card timedc5, Sonnet, docs only; no game, no d2d slot, nothing pushed or posted). Parent: `pr-timedstate-d4-evidence-pack.md` (gate-2 link C5, limit L7), `docs/upstream/verifier-timedstate-d4-2026-12-23.md` section 3 residual. Author of the reads: the agent, with the emulator image's disassembler on the worker host (read only).

## Answer

**C5, for a hostile monster that is alive: no path found, and the closure is now argued from where a state id can come from, not from a call graph (V read for each remover below, D for the tables, I for the closure argument).** One finding changes the wording: game.exe has a conditional path that gives a no-end curse node an end in the past (`FUN_005cec90`, stat 110, Cleansing). It can only reach a unit that is a Cleansing aura target, and the aura filter refuses enemies (S: `palaura-trace.md`), so it does not touch a Taunted enemy. The pack's L7 can be cut down to the short U list in section 5.

Tags: V read = read in the disassembly (`disasm.py` of the emulator image, plus data tables read from the image); D = MPQ tables of the patched 1.14d stack read through the emulator's `mpq_file`; S = an existing trace; I = inferred; U = unverified. Nothing here is V run: no emulator differential was run (no new number claims a PR rests on).

## Q1. What is the Taunt do's one-frame event, and what handles it?

| step | what | where | tag |
|---|---|---|---|
| a | the Taunt do (`FUN_005d8570`) drops the unit's think events, `FUN_00540e60(unit, 2, 0)`, and files one at frame + 1, `FUN_005417d0(game, unit, 2, frame+1, 0, 0)` | 0x5d8728, 0x5d8741 (verifier, re-read here) | V read |
| b | `FUN_005417d0` is a thin wrapper: it calls `FUN_005416b0(type, frame, game, unit, 0, a, b)` | 0x5417d0..0x5417ee | V read |
| c | `FUN_005416b0`: for a type below 0xf it allocates an event record (`FUN_00540df0`: copies the unit's old +0x24 event chain, stores the unit pointer, the unit type at +0x10, the unit id at +0xc), stores type (byte +0), frame (+4, raised to frame+1 if it is not after the current frame, +0xa8), the two args (+0x14, +0x18) and a callback slot (+0x2c = 0), and links it into the bucket for `frame & 63` of the list picked by the unit type. A type-1 unit with type 2 and state 0x36 set first gets `FUN_005544b0(unit, 0)` | 0x5416b0..0x5417c1 | V read |
| d | unit type to list: table at 0x6e0b9c, player 0, monster 1, object 3, missile 2, item 4 (the image's data) | 0x6e0b9c | V read (data) |
| e | each frame `FUN_005414d0` walks five lists; the monster list (index 1, array +0x104) is run by `FUN_00541060`, which calls the record's callback if set, else the list default `FUN_005a7f80` | 0x5414d0..0x54158f, 0x541060..0x541160 | V read |
| f | `FUN_005a7f80` (monster default): types 3 to 12 go through a small jump table, every other type (so type 2) takes the generic path: if the unit has state 1 (freeze) and `FUN_005541b0(unit)` is 0 the event is dropped, else it calls the handler in table 0x6e2490 at the event type | 0x5a7f80..0x5a7fdc | V read |
| g | table 0x6e2490, entry 2 = `FUN_005b1740` (entries 0,1,3,5..: other handlers; entry 4 = 0) | 0x6e2490 | V read (data) |
| h | `FUN_005b1740` is the monster think: it finds the unit's AI record (unit +0x14 -> +0x28) and MonStats row, calls three pre-checks (`FUN_005b10e0`, `FUN_005b1650`, `FUN_005b13e0`; each one may stop the think by returning non-zero) and then the AI function stored at AI record +4 | 0x5b1740..0x5b1876 | V read |
| i | the pre-checks: `FUN_005b10e0` calls `FUN_005de080` (drops and re-files the unit's events, runs `FUN_005a7c20`, the unit's state upkeep, and `FUN_005a7e60`, the timed end sweep, which is `FUN_00627460`), `FUN_005b1650` looks states up (`FUN_005dd7f0` -> `FUN_006259b0`, a state-list read), `FUN_005b13e0` is the target/chase part (no state remover among its direct callees) | direct callees read for 5b10e0, 5b1650, 5b13e0, 5de080 | V read |

Result: the Taunt one-frame event is the ordinary monster think. It does not remove a state itself. Each think runs the timed end sweep, which frees only nodes with flag bit 2 and end <= frame (verifier V read, re-confirmed by the end setter `FUN_006260b0`, which sets bit 2 only when the end it stores is above 0, 0x6260b0..0x6260c5). A Taunt node has end 0 and no bit 2, so the sweep skips it.

The AI function after the pre-checks (special AI 12, `FUN_005e8340`, d2d `ai.cpp`) was not read function by function; see section 5.

## Q2. Which things can end (or give an end to) a state node, and can any of them name state 27?

A node is freed only through `FUN_00626c00` (verifier V). A state id reaches a remover by an immediate, a table cell, or a list. The folded call graph used earlier (`FUN_005e8340` closure) is not evidence: with functions that have no frame pointer folded into neighbours it grows to about 2,270 functions that include every remover, so it says nothing either way (V run of my own reachability script on the full sweep; dead end, see section 6). The argument that replaces it:

1. **Immediates.** No `push 0x1b` / `mov 0x1b` feeds a state call or remover (verifier V grep, each site read). I: re-confirmed for the removers below, all of whose state sources are in the table.
2. **Table cells.** The name `taunt` appears in the whole patched table set at exactly: Skills.txt row 137 (`skill`, `skilldesc`, `auratargetstate`), States.txt row 27 (`state`, `overlay1`), SkillDesc, Overlay (D; a cell-equals scan of the 70-odd tables the emulator can read: Skills, States, MonStats, Missiles, items, properties, levels, and so on). The Skills loader reads `aurastate` at row +0x80, `auratargetstate` at +0x82, `passivestate` at +0x94, `cstate1/2` of the item table at +0x9a/+0x9c (V read of the column descriptors at 0x615552..0x615a1c and 0x6322cf). No remover reads +0x82 directly (V read: none of the 40 functions that call the node remove `FUN_006277e0` contains a word read of +0x82).
3. **Lists built from States.txt flag columns.** The loader (`FUN_00618100`, end at 0x618c2c..0x618c7a) builds five lists with `FUN_00611dc0(bit)` from the flag bit of a column: bit 4 -> list +0x16c, bit 11 -> +0x174, bit 16 -> +0x17c, bit 5 -> +0x184 (V read; the bit numbers of the columns are the third dword of each column descriptor: `curse` 11 at 0x61831c, `curable` 12, `disguise` 16, `active` 5, `pgsv` 4). The register values at the call sites (ebx 4, edi 0x10) are constants set at the top of the loader and not changed (V read of every write to ebx and edi in 0x618100..0x618c85). Taunt's States.txt row has only `curable`, `curse`, `attblue`, `damblue`, `overlay1`, `onsound` (D). So Taunt is in the **curse list (+0x174)** and the **curable bitmap (+0xfc)** and in no other list: not group, remhit, active, restrict, disguise, plrstaydeath, monstaydeath, bossstaydeath, hide, shatter, udead, life, noclear, pgsv (D, `tc5` scan of the States columns).

So only functions that read the curse list, the curable bitmap, or skill row 137's own state can name state 27. The readers of the lists are the only absolute reads of `0x96bda4` / `0x96bdac` (the loader and its free) and the `[table + 0x174/0x17c/0xfc]` reads through the DataTables pointer (V read, grep over the full sweep, I for the 40-instruction window of the pointer-load match):

| reader | list | what it does | reaches Taunt's node? | tag |
|---|---|---|---|---|
| `FUN_005421a0` (called from the unit-removal chain 0x542e24) | curse list +0x174 | removes every state of the list from the unit being removed, node and flag | yes, at unit removal only (the unit is leaving; d2d ends it at death too) | V read |
| `FUN_005cec90` (called from `FUN_005cedc0` when the applied stat is 0x6e, item_poisonlengthresist) | curse list +0x174 filtered by the curable bitmap (`FUN_0063a460`) | for each such curse state on the unit it rescales the remaining length: new end = frame + (end - frame) * value / 100, writes it with `FUN_006260b0` (which sets bit 2 when the new end is above 0) and files the end event 12 at it (`FUN_005417d0`, clamped to frame + 1 when in the past); the same is done for state 2 first | **yes, conditionally**: for end 0 the new end is frame * (100 - value) / 100, which is below the frame for any value 1..99, so the next sweep frees the node | V read 0x5cec90..0x5cedb6, 0x483360 (muldiv), 0x6260b0 |
| `FUN_00578c20` and the cures around it | curable bitmap | the player's, merc's and pets' cures (healer, wells) | Taunt is curable; these act on the player side (verifier: J) | V read of the functions, J for the reach |
| `FUN_00646020`, `FUN_005c8990` (around 0x5c89ae), `FUN_00645270` | disguise list +0x17c (unit flag +0xc8 bit 3 gate in two of them) | clear or read disguise states | no: Taunt is not a disguise state (D) | V read + D |
| `FUN_005d5220` | pgsv list +0x16c | reads the list of progressive-damage states | no: Taunt has no `pgsv` (D) | V read + D |

Who can reach `FUN_005cec90`'s trigger: stat 0x6e comes from a state's stat list; of all Skills.txt rows only Cleansing (109) carries it (`aurastat1` = item_poisonlengthresist, calc `100-dm34`, so the value is 100 minus a level table, in 1..99 for real levels; D, scan of the aura and passive stat columns). Cleansing is an aura with `aurafilter` 73731 = 0x12003. The aura-filter trace (`palaura-trace.md` section 2, S) gives the bits: players and monsters (0x1, 0x2), and 0x10000 = the target has the same root owner, the same party or is allied; enemies are refused (0x8000 is the opposite test and is not in the word). A hostile Taunted monster is therefore never a Cleansing target. A monster that is friendly to the caster (merc, pet, a converted monster) is; for it the state would end at the next frame (I; no Taunt reaches those: Taunt targets enemies; a convert after a Taunt is the only crossing and is not read). No monster row names the skill (D: no MonStats cell `cleansing`), and the only item cell is the Runes.txt runeword parameter (D).

## Q3. The other 38 remover functions, classified by where their state comes from

All 40 functions that call the node remove `FUN_006277e0` (V read, xref of the full sweep) and where each one's state comes from:

| function(s) | state source | Taunt? | tag |
|---|---|---|---|
| 0x4c2180, 0x580610, 0x5806f0, 0x5d2a10, 0x5d2b60, 0x5da660, 0x621ce0 | fixed ids 0x36, 0x64, 0x6a, 0x72, 0x15, 0x62 | no | V read (each call site read) |
| 0x4e6720, 0x4e67d0, 0x558c50, 0x534c70 | a node found by node flags 0x40 (`FUN_00625790`, `FUN_006257d0`: the node's +0x14 owner field equals the arg and its flag word has the mask), not by state | no: a curse put sets 0x20, 0x800 and +8 (verifier C3), not 0x40 | V read, I for the flag word of a curse node |
| 0x4d9c30 | the client mirror of "state off": the id arrives from outside (the packet handler region), only the matching node is removed | not on the server; d2d does not run it | V read, I |
| 0x56c740 | other states of the same States.txt group | no: Taunt's group is blank (D) | V read + D |
| 0x56e970 | the put itself: the old node of a refresh or a curse-slot replacement | by design | V read |
| 0x5d01a0, 0x5d0350, 0x5d7310, 0x5d7430 | curse-slot replacement (`FUN_00625760(unit, 0x20)`) when another curse lands | yes by design, d2d's one curse slot does the same | V read |
| 0x5d6410 | remhit states (list +0xe4 / DataTables) | no: Taunt's remhit is blank (D) | V read + D |
| 0x5701b0, 0x5bef90, 0x5bf5d0 | item rows: the item's state / cstate1 / cstate2 (item table +0x98, +0x9a, +0x9c) and the potion path | no: no item cell names `taunt` (D) | V read + D |
| 0x5c6370, 0x5c8380, 0x5c8520, 0x5c87a0, 0x5ca6c0, 0x5d9460, 0x646d60 | the unit's own skill row +0x80 (`aurastate`) or +0x94 (`passivestate`) | no: Taunt's row has both blank, and only its +0x82 holds `taunt` | V read + D |
| 0x643620 | a generic put/clear wrapper whose state comes from its caller (callers are the skill-row functions above) | no (same argument) | V read, I |
| 0x663b40 | six fixed states 165..170 (table 0x6ee424), target an item unit | no | V read (data) |
| 0x5cedc0 | after applying a record's state list it removes the record's state at +0x48 (a state named by the skill record) | U for what fills the record's +0x48; the only table cell that names state 27 is Skills row 137's +0x82 | V read, U |
| 0x5421a0, 0x5cec90, 0x578c20, 0x578ca0, 0x578d30, 0x5856a0, 0x585720, 0x646020 | lists (Q2) | see Q2 | V read |

## Q4. State-setting functions that give an existing node an end

30 call sites of the end setters (`FUN_006260b0`, `FUN_00625310`) in 29 functions (V read, xref). Of those, most look the node up by a fixed state (ids 0x15, 2, 0x73, 0xb, 1, 0x79, 0xc, 0x35, 0x6d, and the put itself) or by a curse-slot lookup; about 15 take the state from a register (a skill's or an item's own state). By the argument of Q2 a register state can be 27 only when it comes from skill row 137's +0x82, whose consumer is the Taunt do and its put (V read: verifier C2), or from the lists above (only `FUN_005cec90`). I; the register-state setters (0x5aae10, 0x5ab110, 0x5be3f0, 0x5be7b0, 0x5beac0, 0x5beda0, 0x5c77c0, 0x5c7b10, 0x5c8190, 0x5d3320, 0x5d8290, 0x5d8c70, 0x5d97f0, 0x5f39b0, 0x570420) were not each read.

## 5. What stays U (so the PR wording is: "a state put with length 0 has no end; the end sweep never ends it; no remover found that names state 27 for a hostile monster")

- U1 the AI function of the Taunted unit (special AI 12, `FUN_005e8340`) and any function reached only through a function pointer (AI tables, state callbacks) was not read function by function; the direct callees of the think prelude were. The table argument above covers any such code that removes a state by id, because its id would have to come from an immediate, a cell or a list; indirect calls remain the one gap. I.
- U2 `FUN_005cedc0`'s record +0x48 (which state a skill record asks to remove after the put). Its only plausible source is the skill rows; no skill row but 137 names `taunt` and no remover reads +0x82.
- U3 the 15 register-state setters of section 4 (not each read).
- U4 the Cleansing crossing: a Taunted monster that is converted to the caster's side keeps its curse node and would lose it to Cleansing. I, not read; outside the claim (the claim is about a hostile monster).
- U5 the d2d side of `FUN_005cec90`: d2d's curse slot may have no equivalent of the stat-110 rescale (the fork checkout is not on this box; not read). D1 below.
- U6 numeric references: the loader maps names to ids (`FUN_006122f0` through the States name table); a table that accepted a numeric state id would not show in the name scan. I.

## 6. Dead ends

- The folded reachability over the full linear sweep (`FUN_005b10e0` + `FUN_005b1650` + `FUN_005b13e0`, `FUN_005e8340`) reaches 2,269 / 2,254 functions and every remover, because frame-pointer-less functions are folded and shared utilities link everything; it can neither support nor refute C5. Not used as evidence. The earlier pack paragraph that cites a depth-4 and depth-8 closure as "strong evidence" should say the same.
- The States loader was not run in the emulator image (no loader hook); the list membership came from the loader's column descriptors and the 611dc0 call arguments instead (V read), cross-checked against the States.txt flag columns (counts: curse 26 states, disguise 7, active 6 match a flag-bit reading of the lists).
- The DataTables struct is a static record at 0x96bc30 (the pointer at 0x744304 is initialised in the image), so writers use absolute addresses: grep for `[reg+0x174]` writes finds nothing; the writers are the `FUN_00611dc0` calls.

## 7. Deviation list (d2d vs game.exe)

| id | rule in game.exe | rule in d2d | tag | differential |
|---|---|---|---|---|
| D1 | an applied state whose stat list holds stat 110 (Cleansing) gives every curable curse node on the unit a shortened end, which also gives a no-end curse an end in the past (it ends at the next frame) | not checked (no fork checkout on this box); d2d may rescale only poison or nothing | U | yes, could be built: run `FUN_005cec90` under the emulator on a unit with a Taunt node (end 0) and a Dim Vision node (end N), value 25/50/99, frame 2000; oracle = the node list after; d2d side via `Fight` with a Cleansing state on the same monster. Not needed for D4 (enemies are never targets). |
| D2 | a Taunt (end 0) node ends only at death, unit removal, replacement by another curse, or D1 | d2d (branch `fid/timedstate-d4-r1`) the same except D1 | I | covered by the pack's differential for the first three; D1 is the rest |

## 8. Bot findings

None. The bot has no Barbarian build and never casts Taunt, and no bot file reads the curse node's end; nothing to describe.

## 9. PR candidate

No new PR candidate from this trace. The pack's candidate (`fid/timedstate-d4-r1`) is unchanged; this trace only closes C5's wording. Gate 4 (state hashes) stays open as the pack says.

## 10. Drill recipe (lab verbs, to confirm the U items later; not run)

Fork verbs from `docs/forkdbg.md`, lab binary from `docs/d2d-fork.md` and `docs/forkcheats.md`.
1. Taunt stays: `debug cast 137 unit <id>`, then `debug states` at 0 s, 2 s, 10 s, 60 s with the caster standing still (pack section 7, R4). Expect the state in game.exe at every time and, on the fixed branch, in d2d.
2. Cleansing crossing (U4, D1): a paladin lab character with Cleansing, a hireling or pet as the target; apply a curse (Dim Vision or Taunt) to the pet, then start the aura, read `debug states` on the pet. The state should vanish within a frame or two (game.exe, I). Same on d2d. The enemy case (the claim): a hostile monster in the aura radius with Taunt on it; the state must stay (V read says the filter refuses it).
3. Unit removal: kill the Taunted monster and check `debug states` on the corpse: ended (the death sweep keeps only the stay-death states, none of them Taunt).

## 11. Matrix and ledger updates (proposed text)

- `pr-timedstate-d4-evidence-pack.md` C5 row: "no remover that can name state 27 for a hostile monster: V read for the 40 node removers (state sources classified in `timedstate-d4-c5-trace.md` Q3), D for the tables (name scan, States flag columns), I for the closure; the one table-driven end for a curse node is `FUN_005cec90` (Cleansing stat 110), which an enemy is never a target of (S: palaura filter 0x12003); residual U1..U6 there".
- L7: replace by "U1 the AI function (indirect calls), U2 record +0x48, U3 register-state setters; the rest of the old list is classified".
- `covstates2-trace.md` D4 row: "C5: V read + D, residual U1..U3 in `timedstate-d4-c5-trace.md`".

## Files and tools read

AGENTS.md; `lanes/decomp/CLAUDE.md`; `docs/research/pr-timedstate-d4-evidence-pack.md` (sections 1, 5, 6, 6a, 7, 8, 8a); `docs/upstream/verifier-timedstate-d4-2026-12-23.md`; `docs/upstream/next-pack-pick-2026-12-23.md` (pick); `docs/research/palaura-trace.md` (aura filter section); `tools/emu/tsd4_fight.py`, `tsd4_rows.py`, `emu_setup.sh`, `run-py.sh`; game.exe through the emulator image on the worker host: `disasm.py` (single functions and the `--all` sweep, grepped and call-cross-referenced with scratch scripts that are not kept), the image's PE data read for tables 0x6e0b9c, 0x6e1810, 0x6e2490, 0x6ee424; the patched MPQ tables through `Emu.mpq_file` (States.txt, Skills.txt, ItemStatCost.txt, and a cell-equals scan across the 70-odd tables). Functions read in full or in the part that matters: 0x5417d0, 0x5416b0, 0x540df0, 0x540e60, 0x540f60, 0x5414d0, 0x581220, 0x5a7f80, 0x5b1740, 0x5de080 (callees), 0x5421a0, 0x5cec90, 0x5cedc0, 0x6260b0, 0x626090, 0x63a460, 0x611dc0, 0x646020, 0x645270, 0x5c8990, 0x5bef90, 0x5bf5d0, 0x5c6370, 0x5d5220, 0x534c70, 0x663b40, 0x643620, 0x6257d0, 0x4c2180, 0x4d9c30, 0x4e6720, 0x4e67d0, 0x558c50, 0x580610, 0x5d2b60, 0x6335f0, the States/Skills/item column descriptors in 0x618100..0x618b5c, 0x615552..0x615a1c, 0x6322cf, and the xrefs of 0x6277e0 and the end setters.

## Missing glossary terms (for the report, not edited)

"state node" (a unit's timed-state record: end at +0x18, flags at +0x10), "curse slot", "end sweep" (event 12, `FUN_00627460`).
