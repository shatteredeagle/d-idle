# Fetish and Vampire think: d2d against the reference text, line by line

> status: research, 2026-12-17, card `thinkcompare` (TASK-2094). Docs only: I ran no game, no emulator and no Go. Consumer: the fidelity open items card. Question set by [engine-knowledge-2026-12-05.md](engine-knowledge-2026-12-05.md) sections 4 d and 4 g and [recon-runs.md](recon-runs.md) rows S4 to S8 and P3.
> Tags. **V read**: I read the line in the file named, in this session. **S**: an existing trace of ours states it (named; it holds the V run). **I**: inferred from reads. **U**: unverified, no read or run settles it. **J**: no read (none used here). Nothing here is V run by me: the only runs behind the verdicts are the differentials in `act1-refresh-upstream-main-2026-12-07.md` and `decomp45-skmage-vampire-trace.md`, quoted as S.
> Nothing is copied from the reference projects beyond names, addresses, file:line and short paraphrase.

## 0. Answer in eight lines

1. Both think bodies match the reference text step for step, for every branch the three sources agree on: Fetish 13 of 13 steps same (section 2), Vampire 18 of 18 same (section 3). The three sources (D2MOO, Redivivus, d2-recon machinery text) agree with each other on draw order and on every constant (V read).
2. The Fetish "one extra back-off ask, 14 of 3,000" is not a think difference. The d2d think reads the TARGET's life percent where the reference does (`act1.hpp:437` against D2MOO `AiThink.cpp:3344,3372`); the replay harness left that field at its default of 100 (`monsters.hpp:1103`) until upstream `70a2d11`. S: `act1-refresh-upstream-main-2026-12-07.md` sections 1 and 3 (control run with the line removed gives 14 and 16 again). The game host fills the field from the real target (`components/game/ai.cpp:1622`, `:1685`, V read), so the live game never had the artifact. Classification: harness feed, retracted as a d2d deviation.
3. The open item in recon-runs row S8 ("the 14 are the open item") and engine-knowledge 4 d ("likely extra ask is a second call at the state change") are therefore stale: the call at the state change is one call in both (D2MOO `:3377`, d2d `:440`).
4. Vampire: 0 of 3,000 differ on upstream main on three seeds (S, `act1-refresh-upstream-main-2026-12-07.md`; 541 cases carry the real vampire5 `aip5` of 1, S `decomp45-skmage-vampire-trace.md` Q5). The "11 of 1,500" residual of recon-intake rank 5 is the pre-fix replay and no longer reproduces there.
5. What no run settles (U, section 5): which arms of the Vampire body the 3,000 cases reach (the flee arm and the step-2 melee arm are the ones the reference project's own logs never reached), the host-side facts of a back-off (the 8 and 14 subtile limit, the think-event drop), and the Fetish leader-command arm (harness scenes carry no command).
6. Two I-level watch points that no differential can show today: the flee pace when the Run bonus is 0 (section 3, V8) and the Fetish path type 13 against 2 (F4).
7. D1 to D3 (section 4): no proven deviation, so no PR candidate and nothing for the fork.
8. Bot findings: none. The bot reads no think body (B1).

## 1. Files read

Reference (all read-only clones under the lab checkouts the docs name; commit short hashes from `git log -1`):
- D2MOO (`4c74633`): `source/D2Game/src/AI/AiThink.cpp` lines 230 to 245 (`AIRollChanceParam`), 2890 to 3128 (Vampire), 3312 to 3433 (Fetish); `AiTactics.cpp` 295 to 392, 470 to 500 (`SetVelocity`, `MoveToTarget`, `Escape`), 640 to 668 (`WalkToTargetWithRandomPathType`); `AiUtil.cpp` 1295 to 1305 (`sub_6FCF2E70`, AI state 3 or 19); `MONSTER/MonsterMode.cpp` 436 to 452 (`SetVelocityParams`).
- Redivivus (`89f39c1`): `Source/D2Game/Monster/Ai/AI.cpp` 2617 to 2803 (Vampire), 2944 to 3047 (Fetish).
- d2-recon (`a2912c1`): `docs/specs/monsters/ai/machinery.md` T28 (634 to 697), T30 (744 to 777).
d2d (private fork, branch pushed to its private remote): `didle/imbue-follow2` at `cde81fd94`: `components/rules/ai/thinks/act1.hpp` 355 to 402 (Vampire), 421 to 458 (Fetish); `thinks/thinker.hpp` 16 to 60 (`away`, `away_keep`, `set_pace`); `components/rules/monsters/monsters.hpp` 1103, 1184 (`target_life_pct`, `think_circle`); `components/game/ai.cpp` 1593, 1622, 1626 to 1651, 1685 (host feed). The 12-04 head `didle/navtruth-20261204` differs in this file only by `away_keep` (flags 0 back-offs) and the Foul Crow, Raven, Arach, Andariel rows; its Fetish body is line-for-line the same, offset by one line (`:420-457`). Upstream main: the fetish body equals the fork head's (S, `act1-refresh-upstream-main-2026-12-07.md` section 3).
Our docs: `recon-runs.md`, `recon-intake.md`, `engine-knowledge-2026-12-05.md`, `act1-monster-fidelity-2026-12-04.md` (rows F16, F18; section 14), `act1-refresh-upstream-main-2026-12-07.md`, `decomp52-act1-head-replay-2026-12-09.md` (D4), `decomp45-skmage-vampire-trace.md` (Q4, Q5), `tools/emu/mai3_run.sh`, `mai3_mm.py`, `mai_ais.py`.

Notation: `aipN` is the 1-based column of MonStats (`aip1`); d2d `aip[k]` is 0-based (`aip[k]` = `aip(k+1)`); D2MOO enums are 0-based like d2d. State words: D2MOO `dwAiParam[0..2]` = recon `v14, v18, v1C` = d2d `state, state2, state3`.

## 2. Fetish (row 30, `FUN_005f53e0`, D2MOO `AITHINK_Fn030_Fetish`)

Params: `aip1` attack chance, `aip2` stall, `aip3` attack loop count, `aip4` weak percent (D2MOO enum `:3312-3318`).

| step | reference behaviour (file:line) | d2d behaviour (file:line, `act1.hpp`) | verdict |
|---|---|---|---|
| F1 command | If a head record of kind 1 or 14 exists and its unit is found: state and count to 0, `SetVelocity(13, 50, 0)`, walk at the unit with flags 0, free the record, return (D2MOO `AiThink.cpp:3325-3339`; Redivivus `AI.cpp:2950-2977`, kinds 1 and 0xE in two blocks; recon T30 step 1). Any other record or a missing unit: free it, go on (`:3341`) | `:422-432`: on a command (any kind) push `command_done`; if kind 1 or 14 and the unit was found: state and count 0, pace 50, walk flags 0 (`ThinkUnit::kin` for 14), return | same (V read). Path type 13 is not stored, only the pace 50 (I, see F4). The arm is not in the replay (harness scenes carry no command, `mai_ais.py:71`): U for the run |
| F2 target life | `UNITS_GetCurrentLifePercentage(pTarget)` once, before the switch, no draw (D2MOO `:3344`; Redivivus `:2979`; recon T30 step 2 "the target's life") | `input.target_life_pct` read in state 1 only (`:437`); the host sets it from the real target (`components/game/ai.cpp:1622`, `:1685`); test default 100 (`monsters.hpp:1103`) | same on the real path (V read). The 14 of 3,000 came from the default (section 2.1) |
| F3 state 0, in melee | state 1, count 0; ONE draw `Range(100) < aip1`: attack 1 at the target, else idle `aip2` (D2MOO `:3349-3362`; Redivivus `:2981-2992`; recon T30 state 0) | `:434-435` and `swing` `:433`: count 0, state 1, one draw `roll() >= aip[0]` then idle `aip[1]` else A1 | same, same draw count (V read) |
| F4 state 0, not in melee | `SetVelocity(13, 50, 0)` then walk at the target with flags 7 (D2MOO `:3365-3366`; recon T30 step 4) | falls out of the `if` to `:456-457`: pace 50, `walk` (type 7) | same pace and flags (V read). Path type 13 against the unset type: d2d's own comment (`:415-419`) says the two path types path alike (`collision.md` "Path types"); that is a claim of the earlier decomp, not re-read here: I |
| F5 state 1, count test | `++count`; if `count > aip3` and target life `> aip4` take the transition (D2MOO `:3370-3372`) | `:437`: `aip[2] < ++count && aip[3] < target_life_pct` (increments on every think in state 1, as the reference) | same (V read) |
| F6 state 1 transition | state 2, count 0, `SetVelocity(2, 50, 0)`, ONE `Escape(target, 14, 1)`, return whatever it answers (D2MOO `:3374-3378`; Redivivus `:2994-3003`; recon T30 state 1) | `:438-441`: state 2, count 0, pace 50, ONE `away(14, false)`, result dropped, `MonAct::none` | same: one ask (V read). The wrong line cite in engine-knowledge 4 d (`:3380-3390`) is corrected to `:3372-3378` |
| F7 state 1, in melee | draw `< aip1`: attack 1, else idle `aip2` (D2MOO `:3381-3391`) | `:443` `swing()` | same (V read) |
| F8 state 1, not in melee | `SetVelocity(13, 50, 0)`, walk flags 7 (D2MOO `:3394-3395`) | `:456-457` | same (V read) |
| F9 state 2, target within 12 | `SetVelocity(2, 50, 0)`; `Escape(14, 1)`; on failure state 0, count 0, idle 10; return (D2MOO `:3399-3408`) | `:450-454`: pace 50, `away(14, false)`: set off returns `none`; else state and count 0 and `idle 10` | same (V read) |
| F10 state 2, target past 12 | `++count`; if `count > 1` state 0, count 0; ONE draw `< 20` walks with random path type 4, else idle 10 (D2MOO `:3411-3426`; Redivivus `:3016-3040`) | `:446-448`: same order, `think_circle(rng, 4)` (one extra byte draw for the path type, `monsters.hpp:1184`) else idle 10 | same, including the draw order, count reset before the roll (V read). The circle's path-type draw (`byte < 128` gives 5, else 6, D2MOO `AiTactics.cpp:655-661`) matches `think_circle` (V read) |
| F11 other state | idle 10 (D2MOO `:3429-3431`) | `:454` `return { idle, 10 }` | same (V read) |
| F12 back-off side effects | `Escape` with distance 14 above 5 stores 14 as the override distance (`min(14, 77)`), then moves; flags 4 drops the think event on a refused move (D2MOO `AiTactics.cpp:481-503`, `MonsterMode.cpp:438-452`) | `thinker.hpp:16-19`: `away(n, run)` hides this in the host callback: "one that can't drops the think it filed (flags 4)" | think side same; the host side (distance field, event drop) is U here: in the replay both sides answer through the same callback shape (S) |
| F13 the back-off ask count (14 of 3,000, recon-runs S8) | exactly one `Escape` at F6, one per think at F9 | exactly one `away` at F6, one per think at F9 | same by read; the 14 were a harness feed (section 2.1) |

### 2.1 Where the 14 of 3,000 came from (S, V read)

- The replay builds the think input from the scene; before upstream `70a2d11` it did not set `target_life_pct` (default 100, `monsters.hpp:1103`). game.exe's `FUN_00621f20` (D2MOO `UNITS_GetCurrentLifePercentage(pTarget)`) answered the scene's real target life. With target life below `aip4` (33) the reference does NOT take the F6 transition (stays in melee or walks) while the d2d think saw 100 and took it: one back-off ask more, the exact label of the old count.
- S: control run, one line removed, gives 14 (seed 20261204) and 16 (seed 20261206) again; main gives 0 of 3,000 on three seeds (`act1-refresh-upstream-main-2026-12-07.md` sections 1 and 3; `decomp52-act1-head-replay-2026-12-09.md` row D4 still says "which commit: I" for the lab pin, consistent: the pin carries the old test).
- I: nothing here contradicts the 12-09 note that the lab pin shows 14 because its test is old.
- Class: HARNESS ARTIFACT. Not a d2d rule, not a bot concern. The matrix row text is in section 7.

## 3. Vampire (row 28, `FUN_005f4a70`, D2MOO `AITHINK_Fn028_Vampire`)

Params (D2MOO enum `AiThink.cpp:2890-2897`; d2d `aip[k]`): `aip1` melee chance, `aip2` cast chance, `aip3` active distance, `aip4` upgrade (Skill2, Skill3) cast chance, `aip5` flag word: bit 0 shots (Skill1 or Skill4), bit 1 Skill2 (Firewall), bit 2 Skill3 (Meteor). `h` is the second target (`AIUTIL_SelectAiTargetWithCollisionCheck`, D2MOO `:2911`; d2d `input.second`, `second_dist`).

| step | reference behaviour (file:line) | d2d behaviour (`act1.hpp`) | verdict |
|---|---|---|---|
| V1 cooldown | `if state3 > 0 then --state3` first (D2MOO `:2905-2908`; recon T28 step 1) | `:363` | same (V read) |
| V2 hit branch (AI state 3 or 19: `sub_6FCF2E70`, `AiUtil.cpp:1301`) | state 0 becomes 1; track `state2 = dist` if `dist < 30 and dist > state2` (`:2914-2922`) | `:364-366` `got_hit`: same two lines | same (V read). `got_hit` is host-defined (`components/game/ai.cpp:1593`, `monster.got_hit()`): that it equals state 3 or 19 is U here |
| V3 hit branch, in melee | ONE draw `<= 30` taken BEFORE the bit test; shot (draw `< 50`: Skill1, else Skill4, at the think target) only if it is `<= 30` and bit 0, else A1 (D2MOO `:2924-2940`; Redivivus `:2641-2654`; recon T28 step 2 "always drawn, before the bit test") | `:367`: `roll() > 30 || !shoots` (the draw is taken first) then A1, else `shot(target)`: `roll() < 50 ? 0 : 3` | same order and count (V read). This is the "step 2 melee arm" the reference project's logs never reached (recon-runs section 2.2): two sources (D2MOO, Redivivus) agree on the order |
| V4 fleeing (`state == 2`), life | life of the unit itself; `>= 75`: state 1 and walk flags 7 (D2MOO `:2944-2952`) | `:370` `life_pct > 74`: state 1, `walk` | same, integer percent (V read) |
| V5 fleeing, close | if `dist < 14 or dist <= state2`: pace override from `Run`, then `Escape(8, 1)` (flags 4), return on success (D2MOO `:2954-2968`) | `:371-374`: pace, `away(8, false)`, return `none` on success; comment `flags 4: no aidel think when it can't` | same (V read). Flags 4 here and flags 0 at V9 and V16 are the only two kinds the host must tell apart: `away` (drops the think) against `away_keep` (keeps it), `thinker.hpp:16-19` and `:46-51` (V read) |
| V6 flee pace value | `nVel = Velocity > 0 ? clamp(100 * Run / Velocity - 100, 0, 120) : 0`; `SetVelocity(0, nVel, 0)`; a value of 0 leaves the stored velocity as it was (`MonsterMode.cpp:438-452`: each field is set only when not 0) (D2MOO `:2956-2962`; recon T28a; Redivivus `:2664-2670`) | `:373`: `*pace = velocity > 0 ? clamp(run*100/velocity - 100, 0, 120) : 0` | formula same (V read). The zero case is the watch point: the reference keeps the older stored pace, d2d writes 0 (`set_pace` at `thinker.hpp:57` writes only non-zero; this line does not). Whether "0" means "no override" to the host is U (I: probably, the Act 1 replay oracle compares the pace field and reads 0 of 3,000, but it starts from a clean control) |
| V7 fleeing, cast gate | `dist >= aip3`: idle 15; then `Range(100) >= aip2`: idle 15 (D2MOO `:2970-2980`) | `:375` `aip[2] <= dist || roll() >= aip[1]`: idle 15 (short circuit keeps the draw only past the first test) | same (V read) |
| V8 fleeing, Skills | Skill2 (bit 1, cooldown `<= 0`, draw `< aip4`) then Skill3 (bit 2), each sets the cooldown to 11 (D2MOO `:2982-2994`) | `cast` `:358-362`: loop over slots 1 then 2; same tests in the same order (the draw only when bit and cooldown allow), cooldown 11 | same (V read). Never reached by any log of the reference project (recon-runs 2.2); the 3,000-case replay reaches it only for cases with bit 1 or 2 set (random `aip5`, S `decomp45` Q5: slots 1 and 2 answered 5 and 3 times, V run S) |
| V9 fleeing, shot or circle | bit 0 with a second target within 20: draw `< 50` Skill1 else Skill4 at `h`; otherwise walk random path type 4 (D2MOO `:2996-3009`; Redivivus `:2685-2700`) | `:377` `!at_hand || second_dist > 20 ? think_circle(rng, 4) : shot(second)` | same (V read) |
| V10 low life | `life < 33`: state 2, `Escape(8, 0)` (flags 0), on success return, else go on to melee or walk tests (D2MOO `:3013-3020`) | `:379-382`: state 2, `away_keep(8, false)` (the head `cde81fd94`; the 12-04 head had `away`: the flag-0 arm is the later fix) | same at the current head (V read) |
| V11 in melee | state 1; draw `< aip1`; if not (bit 0 and `h`) A1; else second draw `> 30` A1; else if `h` within 20 draw `< 50` Skill1 else Skill4 at `h`; fall through; draw `< 33` circle 4 else idle 10 (D2MOO `:3022-3056`; recon T28 step 6) | `:383-390`: same; `!at_hand ||` short-circuit keeps the second draw conditional exactly as the reference's `!bit || !pTarget ||` chain | same (V read) |
| V12 not in melee, distance | `dist >= aip3`: state 1 walks (flags 7), else idle 15 (D2MOO `:3059-3068`) | `:391` | same (V read) |
| V13 not in melee, active | state 1; draw `< aip2`: Skills, then not (bit 0 and `h` within 20) walks 7, then draw `>= 75` circle, then draw `< 50` Skill1 else Skill4 at `h` (D2MOO `:3071-3109`; recon T28 step 7) | `:392-400`: same order: `roll() > 74` circle, else `shot(second)` | same (V read) |
| V14 not in melee, keep distance | draw failed: `dist > 20` walk 7; `dist < 9` and draw `< 50`: `Escape(8, 0)` (flags 0), return; then draw `< 50` circle 4 else idle 10 (D2MOO `:3112-3133`; recon T28 "the second 50 inside 9") | `:393-397`: same; the refused back-off answers `idle aidel` via `away_keep` | same (V read); the "refused: idle aidel" label is d2d's model of "no action, the filed think stays" (S: `thinker.hpp` comment; U whether the host's aidel equals the reference's) |
| V15 draw order, all arms | recon controls (T28c): the `> 30` draw of step 6 before its two tests fails 1, the second 50 inside 9 dropped fails 2, byte 3 fails 23 | the d2d order matches each control's "as written" side | same (V read, in two sources) |
| V16 flags per back-off | state 2 close: flags 4 (`Escape(…, 8, 1)`); life under 33: 0; inside 9: 0 (D2MOO `:2964`, `:3016`, `:3120`; Redivivus `:2670` arg 1, `:2704` and `:2769` arg 0) | `away` at `:374`, `away_keep` at `:382` and `:396` | same (V read) |
| V17 cooldown value and decrement | set 11 after a cast, decremented once per think at the top | `:360` and `:363` | same (V read) |
| V18 which unit the cast goes at | Skills (slots 1, 2) at the think target; shots at the think target in the hit branch and at `h` elsewhere | `cast` returns a slot, the caller emits `{skill, n}` at the target; `shot(target)` at `:367`, `shot(second)` elsewhere | same (V read) |

The three sources agree. Redivivus and D2MOO differ only in names and in inlined helpers; d2-recon's pseudocode matches both except its numbering (1-based `aip(k)`, so its "aip(4)" is `aip[3]`).

## 4. Deviation list D1.. (d2d against game.exe)

None is proven. Candidates, each tagged; a differential means a run of game.exe's own think code under `tools/emu` against `rules::mon_think`.

| id | rule, game.exe | rule, d2d | tag | differential |
|---|---|---|---|---|
| D1 | Vampire flee pace: a computed Run bonus of 0 leaves the stored velocity unchanged (`MonsterMode.cpp:438-452`) | `*pace = 0` is written (`act1.hpp:373`) | I (the host may treat 0 as no override) | yes, exists: `tools/emu/mai3_run.sh Vampire 3000 <seed>` compares the pace pair; it needs a scene whose stored pace is non-zero before the think (the generator's scene carries none, U): add one to the generator and compare `pace(...)` in `mai3_mm.py` output. Oracle: game.exe pace words after the think |
| D2 | Fetish leader command (kinds 1 and 14): `SetVelocity(13, 50, 0)` then walk flags 0 (D2MOO `:3334-3335`) | pace 50, walk flags 0, path type not stored (`:427-428`) | I (path types claimed alike) | yes, would need a scene with a kind-1 and a kind-14 head record: `mai_ais.py:71` turns the command off for Fetish and Quill Rat; the Act 1 files for Fallen carry commands, so the generator knows how. Oracle: the act, the pace pair and the effects line |
| D3 | Vampire and Fetish back-offs: distance field 8 and 14 (stored as `unk0x20`) and the think-event drop with flags 4 | hidden behind the host callback (`thinker.hpp:16-19`) | U | partly: the replay models the callback; a differential of the HOST (the real `away` implementation) needs the game-side run of `Escape`, outside `mon_think`: not built |

PR candidates: none. No d2d deviation is proven, so the rule "mismatches before > 0, after 0" is not met for any item (section 2.1: the only mismatch was a harness feed, fixed in the test, not in d2d).

## 5. What is not settled (U list, for the next run)

1. Arms reached by the 3,000 cases (Vampire): the reference project's logs never reached the step-2 melee arm, the flee branch and `Skills`. Our oracle draws `aip`, life and state at random (S `decomp45` Q5), so the arms are probably reached, but no table says so. Recipe: extend `mai3_mm.py` to print, per case, the AI state word before the think and the act; count cases with `state == 2` (flee), with `got_hit` and in melee (V3), and with bit 1 or 2 of `aip5` set (V8). Zero cases in an arm means that arm is not covered by the 0 of 3,000.
2. Fetish command arm (F1): not in the replay. Recipe: a scene with `command = 1` and one with `14`, same oracle as `mai3_run.sh Fetish`.
3. Host facts (F12, D3): the back-off callback, the second-target pick (`FUN_005ddc30`; the reference name is "with collision check", d2d host `ai.cpp:1626-1651` builds sight and path tests), the `got_hit` definition (V2). These live outside the think body; the Act 1 replay feeds them through the same callback shape on both sides.
4. Fork verbs: no live drill is needed for the think body. If wanted, the recipe is the one already in `recon-runs.md` section 4 items 2 and 3 (spawn `fetish1` and a Catacombs `vampire5`, step, read acts); I wrote none here and ran no game.

## 6. Bot findings B1..

- B1 (none): our bot reads no think body and no `aip`; Fetish and Vampire appear only through the fight rules (danger rows, `internal/danger/unblockable.json`, the decomp45 findings B1 to B3 in `decomp45-50-synthesis-2026-12-09.md`), not through this compare. I opened no bot file for this card.

## 7. Matrix proposals (proposed text, not applied)

- MA08 (Act 1 AI types), Fetish row: "think body read against D2MOO, Redivivus and d2-recon T30: 13 of 13 steps same (thinkcompare 2026-12-17); the 14 of 3,000 extra ask was the replay feed (target life default 100), retracted; main 0 of 3,000 on three seeds (act1-refresh-upstream-main-2026-12-07)." Residual U: the leader command arm (not in the replay).
- MA08, Vampire row: "think body read against the same three sources: 18 of 18 steps same; 0 of 3,000 on main; the arms the reference project's logs never reached (step-2 melee, flee, Skills) are in agreement across D2MOO and Redivivus (V read), coverage by our corpus is U (recipe in thinkcompare section 5)."
- Fidelity open items rank 5 ("Vampire residual 11 of 1,500"): close with the 0 of 3,000 on main, keep a U note for the flee pace zero case (D1).
- `recon-runs.md` rows S8 and P3 and engine-knowledge 4 d: "the 14 are the open item" is superseded; point to this doc and to `act1-refresh-upstream-main-2026-12-07.md` section 3. (Proposed; those docs are not mine.)

## 8. Dead ends and corrections

- Dead end: I looked for a second Fetish ask in the transition and found none; the extra ask was never in the body, which is why the reads here and the 12-09 note on the pin agree.
- Correction of a cite: engine-knowledge 4 d gives D2MOO `AiThink.cpp:3380-3390` for the state-1 transition; it is `:3369-3378`. It also names Redivivus `AI.cpp:2944` as "onward": the function starts there, the state-1 transition is at `:2994-3003`.
- engine-knowledge 4 g says "bit 1 = slot 0 or 3, bit 2 = slot 1, bit 4 = slot 2": those are the mask values (1, 2, 4), i.e. bits 0, 1, 2 in D2MOO's `1 << n`; no disagreement.

## 9. Glossary and shared-file lines

- Missing glossary term (proposed, not edited): "think replay harness feed" (a field of the replay input the harness must set from the scene; a default there can look like a d2d rule difference, the Fetish row being the example).
- Shared-file lines: none (the merge generates them from the task card).
