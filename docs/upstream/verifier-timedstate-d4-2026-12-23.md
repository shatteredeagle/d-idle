# Verifier report: fid/timedstate-d4-r1 (timedstate D4, Taunt length 0, TASK-75555)

> status: current (agent verifyd4, Opus, 2026-12-23, card TASK-75714). Independent adversarial pass required by docs/contracts/upstream-pr.md ("Independent adversarial verification"). Docs only: no game, no build, no differential re-run. Attach verbatim to docs/research/pr-timedstate-d4-evidence-pack.md.

## Verdict: INCOMPLETE. Not refuted. GO on the narrowed claim once gate 4 is done.

Claim under test (pack section 1): game.exe's timed-state put `FUN_0056e970` gives a state put with length 0 no end; Taunt's length is 0; d2d floors every curse-do length at 25 frames and so drops Taunt after one second. Fix `f92130072`: `until = length == 0 ? ~0u : now + max(length, 25) * 40`.

- I found no counterexample, no harness artefact of the pierce kind, and no test cheat.
- Gate 2: the pack's U link C5 ("nothing else in game.exe ends the state") is now V for the timed end path and for the generic sweeps. It is not V for every remover in the binary (section 3, residual). The way through is to narrow the wording, not to wait for R4 (section 5).
- Gate 4: still open. No scripted state hashes (d2ddet), and 6 related tests exit 77. That blocks `PROOF: complete` whatever this report says.

Tags: V = read by me with capstone over the emulator's game.exe (`disasm.py`, linear sweep, worker host), or read in the fork at `f92130072`, or in the 1.14d MPQ tables. U = unverified. J = my judgment.

## 1. Harness audit first (the pierce lesson)

The pierce candidate was refuted because the harness threw away FUN_005adf10's return value and treated a room getter as the missile's death (docs/emu-image.md "Harness lesson"). I checked the D4 harness (`tools/emu/tsd4_fight.py`, which is the fork's `tools/emu/state_length.py`) for the same class of bug.

| check | result | tag |
|---|---|---|
| Is a function's return dropped? | `put()` returns `r != 0`, and `game` / `inc` ignore it. Harmless: every return-0 path of `FUN_0056e970` (0x56e9ba) exits before any node is created or attached. The refresh path returns the old node without attaching anything. The observable is the node list, kept by the create (0x6251f0), attach (0x626e10) and remove (0x6277e0) hooks. | V read 0x56e970..0x56ebdd |
| Is "the end" observed where game.exe really ends a state? | The harness prints `perm` when the node's end field (+0x18) is 0. In game.exe the only timed end is the sweep `FUN_00627460`. It frees a node only when node flags carry bit 2 and end <= frame (0x627490..0x6274a4). The put sets bit 2 (`or ebx, 2`, 0x56eb19) and a non-zero end only inside `length != 0` (0x56eb00 `test eax, eax / je 0x56eb21`). So "end 0" and "no bit 2" are the same event, and the field the harness compares is the field that decides the end. | V read |
| Are the scheduler's arguments thrown away? | Yes: hook 0x5417d0 returns 0 and logs nothing. Not a defect for this claim. The event 12 it files at frame + length only triggers the sweep above, which tests bit 2 and the end. The put files no event for length 0 (the call at 0x56eb1c sits inside the `!= 0` branch). | V read |
| End setter model | Hook 0x625310 stores the end but does not set bit 2 (the real one does when end > 0, 0x62531f..0x625321). Output only reads the end, so the counts do not change. | V read |
| d2d side reads its own state | `test_state_length --state-length` runs the real `Fight::spot` and prints `monster.curse`. The state number it prints comes from the test's own `kState` map, but both sides use the same table, and the claim is about the end, not the number. Taunt's length comes from the case (0) on both sides. | V read of the test |
| Is d2d's length really 0 in play? | `Fight::calc` -> `eval_calc` -> `run_calc` returns 0 for an empty calc (skills.cpp: `if (calc.empty() ...) return 0`). Taunt's `auralencalc` is blank in the 1.14d Skills.txt. So the new branch is the live path, not dead code. | V read (fork) + V read (MPQ table) |

Result: no dropped-return or wrong-oracle defect. The before/after counts (16,950 / 81,379 / 18,930, then 0) measure the claimed field. I did not re-run them (brief: stay light).

## 2. The chain, re-derived

| # | Link | Tag |
|---|---|---|
| C1 | Taunt (137) is the only Skills.txt row naming the `taunt` state, as `auratargetstate`. `auralencalc` is blank. | V read (MPQ Skills.txt) |
| C2 | Taunt's do `FUN_005d8570` puts the calc result (0x5d8627 `FUN_00646ca0(caster, [row+0x60], skill, level)`) at record +0x18, the state from row +0x82, and the curse flag +8 = 1. It then calls `FUN_005c35c0`. The wrapper copies +0x18 unchanged to the put's +0x10 (0x5c365a..0x5c3660). With +8 set it passes the end callback 0x5c3370 (0x5c367d..0x5c3682). No clamp anywhere on the length. | V read 0x5d8570..0x5d875b, 0x5c35c0..0x5c3794 |
| C3 | `FUN_0056e970` creates the node with end 0 and flags 0x20 (curse), +0x800 (0x63a6b0), +8 (States +0x10). Bit 2 is not set, and no event 12 is filed, when length is 0. | V read |
| C4 | A refresh (same state, skill, level) with length 0 returns the old node and leaves its end alone (0x56eaa2 `je 0x56eaca`). A lower level is refused (0x56ead3 `jl`). A higher level or another skill: the old node is removed and the new one put. | V read |
| C5 | Nothing else ends it while the monster lives. **V for the paths in section 3; U for the residual listed there.** | see 3 |
| C6 | d2d's floor is the `std::max(length, 25)` line in the curse-do arm of `strike.cpp`. | V read (fork diff) |

## 3. Every path that ends a state node (C5)

A node is freed only through `FUN_00626c00`. Its callers: `FUN_006269f0` (itself), `FUN_00626cd0` (free after an explicit remove), `FUN_00626d10` / `FUN_00626d40` (whole list freed: the unit is freed or reset), `FUN_006272e0`, `FUN_00627460`, `FUN_00627540`. (V, call xref over the full linear sweep.)

| path | what ends | Taunt's node? | tag |
|---|---|---|---|
| `FUN_00627460` (event 12 handler sweep; callers 0x55f138, 0x5a7ef8, 0x580808, client 0x480884) | nodes with bit 2 and end <= frame. With frame 0: decrements the end of bit-2 nodes. | never: no bit 2 | V read |
| `FUN_006272e0` | nodes with flag 4, and turns their state off | never: the put sets no flag 4 | V read |
| `FUN_00627540` (callers 0x57f33d, 0x5a659a) | nodes not owned by type 4, not flagged 0x181, whose state is not `monstaydeath` (DataTables+0x104 for a monster, `plrstaydeath` +0x100 otherwise, `FUN_0063a4a0`): the death sweep | at death only (d2d also ends it at death) | V read |
| `FUN_00626d10` / `FUN_00626d40`, and `FUN_005421a0` (state list at DataTables+0x174, reached from unit removal 0x5433f0 -> 0x542e10) | everything / the listed states, on unit free or removal | not while alive | V read, J for the +0x174 list contents |
| explicit remove `FUN_006277e0` (47 calls, 39 functions) | see the rows below | | |
| - constant state 0x1b anywhere before a remove or state call | none: every `push 0x1b` / `mov edx, 0x1b` feeding a call is a stat (0x5806f0, stat 27 mana recovery bonus), an item or body table (`FUN_00629bb0`), or a missile id (`FUN_0056ecb0` at 0x56f0fb) | none | V (grep of the sweep, each site read) |
| - `FUN_0056c740` (states of the same States.txt group) | other states in a non-zero group | never: Taunt's group is blank | V read + MPQ States.txt |
| - `FUN_005d6410` (on hit: states flagged at DataTables+0xe4, column `remhit`) | remhit states | never: Taunt's remhit is blank | V read; column mapping V by `FUN_0063a4a0`'s +0x100/+0x104 = plrstaydeath/monstaydeath and d2d's bin_columns.inc order |
| - `FUN_00578c20` (states flagged +0xfc, `curable`) from the healer and well cures `FUN_00578ca0` / `FUN_00578d30` / `FUN_005856a0` / `FUN_00585720` | the player's, merc's and pets' curable states | Taunt is curable, but these act only on the player side (d2d `Fight::cure` notes); a taunted unit is hostile | V read of the functions, J that no hostile monster reaches them |
| - removers that take the state from a skill row +0x80 (`FUN_005c8380`, `005c8520`, `005ca6c0`, `005d9460`, `005c6370`, `005c87a0`, `00646d60` via +0x80/+0x94) | the unit's own skill state | never: no Skills.txt row has `taunt` in those columns (only Taunt's `auratargetstate`, +0x82) | V read + MPQ table |
| - curse-slot replacement through `FUN_00625760(unit, 0x20)` (`FUN_005d01a0`, `005d7310`, `005d0350`, `005d7430`, and the put itself) | the current curse node, when another curse lands | yes, by design; d2d's one curse slot does the same | V read |
| - fixed other states: 0x36 (`FUN_004c20b0`), 0x62 (`FUN_00621ce0`), 0x72 (`FUN_005d2a10`), 0x15 (`FUN_005da660`), 0x6a (`FUN_005806f0`) | not 27 | never | V read |
| - **residual, not classified** | `FUN_00646020` (list at DataTables+0x17c, gated by unit flag +0xc8 bit 3), `FUN_005bef90` (states from a row at +0x9a), `FUN_005cedc0` (state from a record +0x48), `FUN_005d5220`, `FUN_00534c70`, `FUN_00663b40`, `FUN_00643620`, `FUN_005701b0` (item row +0x80 state), and calls through function pointers (AI think tables, state callbacks) that a linear sweep cannot follow | | **U** |

The taunted unit's think. Taunt's do drops the unit's think events (`FUN_00540e60(unit, 2, 0)`, 0x5d8728) and files one at frame + 1 (`FUN_005417d0(unit, 2, frame+1)`, 0x5d8741). Event 2 is the monster think (d2d ai.cpp notes, consistent with 0x542221). Special AI 12's think is `FUN_005e8340` (d2d ai.cpp:1567). Its direct call closure to depth 4 (350 functions) reaches no node remover. At depth 6 to 8 it reaches only the generic removers classified above (remhit, item state, skill-row state, 0x62, 0x72, unit removal). V, rough call graph: functions without a frame pointer are folded into their neighbour, and indirect calls are not followed. So this is strong evidence, not a proof.

## 4. Refutation attempts

| attempt | result |
|---|---|
| A1 dropped return / wrong "end" hook (pierce class) | not present (section 1). The compared field is the one the end sweep tests. |
| A2 wrong oracle: does "end 0" mean "no end"? | yes. The only timed end (`FUN_00627460`) needs bit 2, which goes with a non-zero length (V read). |
| A3 the do or wrapper clamps or replaces the length | no: the length passes unchanged from the calc to the put (V read). |
| A4 another path ends state 27 (think event, target loss, hit, group, heal) | none found among the classified paths (section 3). Residual U listed. |
| A5 test cheat: does the d2d test force the outcome? | no. The real `Fight::spot` runs on typed-in rows. The `kState` map only labels the output. Taunt's length 0 is the true table value on both sides, not a chosen input. |
| A6 the fix is dead code in play | no: d2d's empty calc gives 0 (V read), and Taunt's `auralencalc` is blank (V). |
| A7 the fix widens to other skills | only for a length that becomes 0. That means a Confuse/Attract/Dim Vision/Terror length divided by AiCurseDivisor down to 0, where game.exe also gives no end (same put). The pack says no real cell reaches 0. I did not re-check the divisor cells (U). |
| A8 rebase | local `upstream/main` = `4c5eb09ce` = the branch base (V, local ref, not fetched today). Commit `f92130072` is on the private remote (the private remote's tracking branch `fid/timedstate-d4-r1` contains it, V). |

## 5. Contract gates (docs/contracts/upstream-pr.md)

- **Differential proof:** passes as reported: 100k mix, 100k focus, 109,230 exhaustive pairs, before > 0, after 0. Harness audited, not re-run.
- **Chain with no U link:** passes **if the claim is narrowed** to what is V: "game.exe's put gives a length-0 state no end and its end sweep never ends such a node; d2d floors it at 25 frames." Then "no other game.exe path removes Taunt's state while the monster lives" goes under Limits, citing section 3's residual. As worded ("game.exe's Taunt has no end"), the residual U row keeps the gate open.
- **One claim:** yes. **No test cheats:** yes. **pr_guard:** reported 0 FAIL / 0 WARN, not re-run here.
- **Nothing else moved:** **fails / open.** No `tools/d2ddet` scripted hashes (they need the lab patch set on both trees and a Taunt scenario). 6 related tests exit 77 (need game data). The callers list in pack section 6 is complete for `until` (V spot check of the arm).
- **Verifier:** this report. INCOMPLETE because of gate 4; no finding against the claim.

## 6. What remains, in order

1. Narrow the claim wording in the pack and the PR body as in section 5. Move C5's residual to Limits (lane lead, docs only).
2. Gate 4 on the worker host with game data: run the 6 exit-77 tests on base and tip, and d2ddet with the lab patch set on both trees plus a Barbarian Taunt scenario. Alternatively, if the coordinator accepts it, record why the hashes cannot differ outside the curse field. This needs a lab-patched build (lane-lab or ops).
3. Optional, to drop the Limits line: classify the residual removers in section 3 (about 8 functions plus the DataTables+0x174 / +0x17c list contents, readable by running the States loader in the emulator). Or run live drill R4 (pack section 7) when lane-lab is up. R4 is no longer needed for gate 2 if step 1 is taken.
4. Re-check AiCurseDivisor cells for a divided length of 0 (A7). Fetch upstream and re-confirm the base before pushing.
5. Then re-score `PROOF:`. With 1 and 2 done and pr_guard re-run, this verifier's verdict on the narrowed claim is GO.

## Files read

AGENTS.md; lanes/decomp/CLAUDE.md; docs/agents/rules-short.md; docs/contracts/upstream-pr.md; docs/research/pr-timedstate-d4-evidence-pack.md; backlog card TASK-75555; docs/upstream/verifier-pierce-2026-12-23.md; docs/emu-image.md "Harness lesson"; tools/emu/tsd4_fight.py, run-py.sh; the emulator's disasm.py and emu.py (loader only); fork at `f92130072`: the commit diff, components/game/fight/strike.cpp (curse-do arm, lines about 2300 to 2420), tests/game/test_state_length.cpp, components/rules/combat/skills.cpp (`eval_calc`, `run_calc`), components/game/fight/missiles.cpp (`Fight::calc`), components/game/fight/setup.cpp (`Fight::cure` notes), components/txtbin/bin_columns.inc (States columns), grep of ai.cpp for Taunt and of components/game for curse clears; MPQ States.txt row 27 and Skills.txt rows naming `taunt`.

game.exe (capstone, read only): `FUN_0056e970`, `FUN_005d8570`, `FUN_005c35c0`, `FUN_006251f0`..`FUN_00625342` (node fields, end setter and getter), `FUN_00626c00`, `FUN_00626d10`, `FUN_00626d40`, `FUN_006272e0`, `FUN_00627460`, `FUN_00627540`, `FUN_0063a400`, `FUN_0063a420`, `FUN_0063a460`, `FUN_0063a4a0`, `FUN_0056c740`, `FUN_00578c20`, `FUN_005d6410`, `FUN_00646020` (head), `FUN_005bf5d0`, `FUN_005806f0`, `FUN_005421a0` (head), `FUN_00542e10`, `FUN_0056ecb0` (head). Plus call xrefs of 0x6277e0, 0x626c00, 0x626cd0, 0x625310, 0x625330, 0x627460, and the call-closure of `FUN_005e8340` to depth 8.

Commands (worker host, scratch only, nothing kept in the repo): `disasm.py ADDR` for the functions above, `disasm.py --all` into a scratch file, then small Python scripts for the xrefs, the `0x1b` feeder grep and the call closure. Two reads of the MPQ tables through the emulator's `mpq_cache()`.
