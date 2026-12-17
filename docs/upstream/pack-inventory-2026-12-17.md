# Upstream pack inventory, 2026-12-17: every draft and decomp finding against the PR contract

> status: current (card packinv, TASK-74897, 2026-12-17). Docs only: nothing posted, pushed, commented or labelled; no game, no emulator, no Go run. The lead reads it to pick what to prove next (owner standing mode: keep 3 upstream PRs open on psi29a/d2decomped).
> Tags: **V read** = read in the file named, this session. **U** = not checked or not settled. **I** = inferred. No number below is mine: each is copied from the file named in its row, with a V run or V read as that file tags it. I ran nothing, so none of it is V run by this card.

## 0. How I read upstream state, and the contract I scored against

- Upstream state: `gh pr list --repo psi29a/d2decomped --state all --author @me --limit 200 --json number,title,state,headRefName` (read only, 2026-12-17). It returned 199 PRs: 197 merged, 1 closed (#1005, mon_bin bounds), 1 open: **#855** (lockstep clock). The ranked queue `docs/upstream/pr-queue.md` is dated 2026-11-11 and is stale: almost every row it calls "not posted" is merged now (see section 3). A match of a draft to a PR number below is by title and branch name; where the title only resembles the claim I say I.
- Contract (`docs/contracts/upstream-pr.md`, V read): a differential of game.exe's own code against ours with at least 100,000 random cases or the whole input space when smaller, mismatches before more than 0 and after 0; no U link in the causal chain (a U is verified or removed and listed under limits); `pr_guard` clean; statistics only as corroboration; one claim per PR; nothing else moved; an independent adversarial verifier; Limits in the body; an evidence pack `docs/research/pr-<topic>-evidence-pack.md` with `PROOF: complete`; authorship and body format; no game data; each post logged as `posted:`; and nothing posted without the user's go.
- Evidence packs: the 15 packs that exist (`docs/research/pr-*-evidence-pack.md`, V read: `ls`) belong to the 2026-11 batch that is all merged. **No unmerged candidate below has a pack.** So "evidence pack" is a missing item for every row in section 1; I do not repeat it per row except where it is the only thing left.

## 1. Candidates not upstream yet, ranked by readiness (these are the packs)

Columns: claim; upstream state; proof size (cases, mismatches before / after); U links left; verifier report; pr_guard; one claim; rank; NEXT MISSING PROOF.

| Rank | Pack (private branch, base) | Claim | Upstream | Proof size | U links left | Verifier | pr_guard | One claim | NEXT MISSING PROOF |
|---|---|---|---|---|---|---|---|---|---|
| 1 | P07 monster block gate: `fid/monster-block-r2`, three commits on upstream `c1b38311` (2026-11-20) | A monster that is hit blocks only through gate A (MonStats `NoShldBlock` bit) or a layer-7 shield look, with `ToBlock` capped at 75; d2d lets every `mBL` row block (`FUN_00622720`) | not posted (no merged PR with this title or branch in the list) | 2,469 cases, the whole spawnable row x difficulty space (under 100,000, so exhaustive is the contract's route): parent 228 differ (195 + 33), claim 0; room control 0 (`docs/research/decomp44-monster-block-r2.md` section 2; body `docs/upstream/bodies/monster-block-body.md`). Whole table of 659 item codes: 24 shields, 0 disagree | 3: d2d's per-spawn shield pick equals game.exe's is not re-run; no Act 2 level could be brought up in the emulator; 31 placeholder rows not spawnable (body, Limits) | yes: `docs/research/decomp43-monster-block-verify.md` GO WITH FIXES (Opus); fixes F1 to F5, F7 applied in r2. The 19 mutants were NOT rerun on r2 (decomp44 section 2). No second pass | 0 FAIL, 0 WARN (decomp44 section 1, V run) | yes (the pets question D6 was split out: `decomp44-pet-block-trace.md`, I, no PR) | 1 | (a) rebase onto current main and rerun `monster_block.py compare` there (r2 base is four weeks old; 14 AI search PRs #1109..#1123 landed since, which touch `ai.cpp` near the call); (b) the evidence pack; (c) the full ctest of the rebased tree (decomp44 section 3: "queued", result not in the doc: U); (d) a second verifier pass on the rebase, since the mutants did not run on r2 |
| 2 | D1 Cairn Stones' Tristram portal offset: `fid/cairn-portal-r1`, three commits on upstream `52d4cdd1` (2026-11-18) | The 5th Cairn Stone's portal is StoneLambda's unit + (6, -3) SUBTILES and the timer's is StoneAlpha + (4, 4); d2d adds them as tiles (5x too far) | not posted | 39 map-seed rows (seeds 1 to 40; seed 20 gave no d2d row, not diagnosed): parent 39 differ on both portals, claim 0; 12 of 12 mutants fail the pins (`docs/upstream/cairn-portal-2026-11-18.md` sections 3, 4). 39 is under 100,000; the whole space is the eight stone places the pins cover, but that the eight are all of them is I | 5: the step from `FUN_0056ede0` to the missile position is read not run; whether game.exe's `FUN_0056d130` nudges a blocked spot (d2d does); the 100-unit distance gate; the subtile scale is the project's convention; the Gibbet fallback `shared.cpp` (`+6, +6`) left unchanged and uncompared (section 5) | **no** ("an independent Opus verifier runs first", section header; `task-648` result says "awaiting the independent verifier") | 0 FAIL, 0 WARN, presubmit 0 FAIL, tidy 0 (task-648 result); ctest 393 of 394, `smoke_d2d` fails on upstream main too | yes | 2 | independent verifier pass; rebase check against current main; close or list the 5 U links (the nudge and the `FUN_0056ede0` step are the two that touch the claimed value); evidence pack. Drill recipe exists (section 6, not run) |
| 3 | death penalty corpse experience: `fid/death-corpse-exp-r1`, two commits (base `b6e6940d` era, 2026-11-16) | The corpse is told `experience - start` when the share reaches the level's start (`FUN_005359f0 0x535a63..0x535a6f`); d2d told `experience - (start + 1)` | not posted; held on purpose | 120,000 cases x 2 seeds: parent 31,792 and 31,750 differ, claim 0 (`bodies/death-corpse-exp-body.md`; `docs/research/dc36-lane-b.md` section 7). Meets the 100,000 rule | the body itself says the effect is at most one point and only in a 5 or 10 percent band after a level start; a second step (`FUN_0057f700` 75 percent) is a different deviation (D2) not covered | no (decomp36 verifier lists it as "held") | not run ("Not run for any of the three: `presubmit --quick`, `pr_guard`", dc36-lane-b section 7) | yes | 3 | verifier pass; pr_guard and presubmit; rebase (base is five weeks old). Value trivial: the doc says hold it for a PR that also fixes D2 (the 75 percent step), which would need its own differential |
| 4 | P08 timed-state put rule (curses, Taunt, Inner Sight, Attract; covstates2 D1 to D5) | d2d's put rule differs from game.exe's | not posted, no branch | V run: 54,685 of 100,000 sequences differ before (pr-queue row 8). No fix, so no "after" | the fix is a missing-rule change; scope one rule at a time (pr-queue row 8) | no | n/a | not scoped | 4 | choose ONE rule, build a fix, rerun the differential to 0. Not yet a pack |
| 5 | P12 hire list made once per NPC (`FUN_00578b30`, `FUN_00576070`) | game.exe builds a hire list once; d2d rebuilds on every open | not posted, no branch | V read both; stock generation 0 differ in 40,800 lines (pipeline row 12) | U whether the list differs at all (it may only matter for rerolling) | no | n/a | yes | 5 | emulator run of `FUN_00576070` twice with the flag, `OpenHire` twice in `test_game`; first prove the lists differ |
| 6 | P11 pierce rows follow the last-unit rule (arrows, javelins, Blessed Hammer) | the same `FUN_005a8730` filter as Lightning (#444) | not posted, no branch | S only; no oracle (pr-queue row 5) | the whole chain beyond the filter (U); reconcile with #225's pierce charges | no | n/a | yes | 6 | extend `light_pierce.py` to rows with ToHit, hit and damage functions |
| 7 | P14 shrines D1 to D6 (`docs/research/shrine-trace.md`) | operate reach, Reset timer, missile hits on players, row roll `FUN_0054f9d0`, Experience stat | not posted | none proven; game side S (emulator image was missing) | all | no | n/a | six claims in one trace: split first | 7 | rebuild the emulator image, then one claim at a time |

The old queue rows 4 (resurrect mode) and 9 (warp-walk blocked unit) are treated in section 4 (issue draft) and section 3 (#547 merged).

## 2. Open upstream now

| Item | Claim | Upstream | Proof | U links | Verifier | pr_guard | Readiness | Next |
|---|---|---|---|---|---|---|---|---|
| #855 `feat/lockstep-clock`, draft `drafts/fork-lockstep-clock.md`, text `prs/F1.md` | `d2d --lockstep` and `--time-scale`, a virtual game clock (tooling, off by default) | OPEN | not a game.exe claim: a unit test `test_lockstep` plus a devctl run (two runs give equal frames); F1.md says "Not a game.exe claim ... you may decline it" | none for a rule; the contract's differential does not apply to tooling (U whether the contract has a tooling clause: it does not say) | no report found (V read: `ls docs/upstream` shows none for F1) | pass is stated in F1.md ("two WARNs, answered") | n/a: a feature PR, outside the fidelity contract | nothing from us unless the maintainer asks; do not count it as a fidelity slot |

Standing mode wants 3 open PRs; today 1 is open and it is a feature. The fidelity slots are empty: rank 1 and 2 in section 1 are the candidates.

## 3. Drafts and bodies that are merged (proof is closed; listed so nobody re-opens them)

Source of each number is the PR list above (V read: title and state) matched to the draft. Matches marked I are by title only.

| Draft or body | Upstream | Note |
|---|---|---|
| `drafts/baal-kill-credit.md`, `baal-credit-pr1041.md` | merged #1041 | Draft's own header says POSTED 2026-12-10 |
| `drafts/gidbinn-guardian-roll.md` | merged #1043 | header says POSTED 2026-12-11, `rows 450, mismatches 0` |
| `drafts/meshif-boat-landing.md` | merged #1042 | header says POSTED 2026-12-10 |
| `drafts/sandraider-fire-hit.md` | merged #1034 | header says posted 2026-12-10 |
| `drafts/council-rounds.md` | merged #1051 (`council-rounds-pr5`) | the draft itself is r4: 211 rows, 353 mismatches before, 0 after |
| `drafts/radament-search.md` | merged #1049 | draft: rows 864, 48 on the parent, 0 after |
| `drafts/imbue-staff-mods.md` | merged #1055 | draft: 300 jobs, 0 mismatches |
| `drafts/el-slot-numbers.md` | merged #1056 | draft header says not yet verified; the PR merged anyway (I: the verification happened after the draft header; not checked) |
| `drafts/cold-enchanted-length.md` | merged #445 | |
| `drafts/lightning-last-unit.md` | merged #444 | |
| `drafts/swing-start.md` | merged #530 | |
| `drafts/warp-arrival.md` | merged #490 | |
| `drafts/warp-walk-plan.md` | merged #547 | |
| `drafts/hitrec-modes.md`, `hitrec-norestart.md`, `hitrec-interrupt.md`, `hitrec-knock-in-hit.md` | merged #541, #548, #557, #559 | |
| `drafts/missile-block.md` | merged #553 | |
| `drafts/load-gold-clamp.md` | merged #539 | |
| bodies `seq-ias`, `smite-range`, `tele-refund`, `umod-multishot`, `gamble-price` | merged #565, #567, #585, #590, #589 | |
| bodies `crush-d5`, `decomp35-crush`, `decomp35-leech`, `decomp37-gear-absorb`, `decomp37-open-wounds`, `mana-burn-amount`, `merc-absorb`, `decomp39-melee-reach`, `crush-d6` | merged #634, #609, #587, #606, #600, #599, #632, #605, #637 | |
| `drafts/itemgen-cube-flags.md`, `itemgen-cube-mods.md`, `itemgen-base-upgrade.md`, `itemgen-crafted.md`, `itemgen-forced-affix.md` (I1 to I5) | merged #860 "Cube-made items follow game.exe item generation (FUN_00565ab0, FUN_00557ab0)" | I: the series went out as ONE batch PR (`prs/BUNDLE-itemgen.md`); I matched by title and did not diff the commits |
| `drafts/fork-ladder-runewords.md` L1 half (`prs/L1.md`) | merged #876 "a ladder unique is taken in a single player game" | I: title covers the unique half; the Cube-recipe half was not read in the PR |
| `drafts/fork-atomic-save.md` (F14) | merged #854 | |
| bodies `cold-enchanted-length`, `lightning-last-unit`, `warp-*`, `swing-start`, `load-gold-clamp`, `hitrec-*`, `missile-block` | same as the drafts above | duplicates of the drafts |

## 4. Not PR-able as claims (dropped, refuted, superseded, fork-only, or issues)

| Draft or finding | State | Why not a PR | Differential |
|---|---|---|---|
| `drafts/duriel-hf-level.md` | REFUTED 2026-12-10 (`docs/research/decomp58c-duriel-hf-verify-2026-12-10.md`) | game.exe sets Duriel's Holy Freeze level to aip1 in his think; d2d is right | n/a |
| `drafts/gidbinn-drop-trigger.md` | DROPPED 2026-12-10 | "runs for every monster" is false; the patch would let a second Gidbinn drop | n/a |
| `drafts/itemgen-class-affix.md` (I6) | DROPPED 2026-11-29 (`prs/I6.md`) | before-count 0 on 170,000; 1.14d tables make the filters no-ops | n/a |
| `drafts/zeal-gap.md` | SUPERSEDED: fixed upstream by `276f85c0` (another author) | one residual only, not pursued | n/a |
| `drafts/revive-mode-issue.md` | issue draft, not posted; the claim: a raised monster gets MonStats2 `ResurrectMode` (S1 for Fallen and Mummy, SQ for skeletons), d2d sets NU (`FUN_005ccb10`, `FUN_005fd7b0`) | game side V run 703 rows (0 disagree with the column); d2d side V read; no d2d-side test. #834 "Revive: a revived monster runs its own MonStats think" is related and merged: whether it already fixed this is U (`git grep ResurrectMode` was empty on `fb6d799d`, 2026-11-15, the draft says) | would need a d2d test; no fork branch |
| `drafts/merc-aura-issue.md` | issue draft, not posted; open part is D2: the hired merc has no steady life regeneration (stat 0x4a, set at every level-up). D1 and D3 merged (`50f7f610`). #615 "a hurt merc regenerates its level-up life / 2000 a frame" is merged: it may cover D2 (I) | game stat V run, effect U | recheck vs #615 first |
| `drafts/issue-modding-api.md` (M1) | issue draft, not posted | an issue, not a PR; maintainer said upstream stays a clean reimplementation until 1.0 (ADR 0003 amendment, as the draft says) | n/a |
| `drafts/fork-lockstep-clock.md` | see section 2 | | |
| `drafts/fork-combat-journal.md` (F4), `fork-debug-reads.md` (F3), `fork-dump-verbs.md` (F2), `fork-framefeed.md` (F7), `fork-overlay-dir.md` (F6), `fork-cube-make.md` (F15), `fork-item-verbs.md` (F8), `fork-input-verbs.md` (F9), `fork-lab-verbs.md` (F5) | offers, nothing posted (headers: "Draft only: an offer, not a request"). The index says "offer" for F2 to F9, F15 | beyond game.exe: tooling or instrumentation; the contract is about fidelity claims, so these are not PR-able as claims | none; F8 and F9 have "differential 0" for the game rule they reach (`MAINTAINER-INDEX.md` summary), not for the verbs |
| `drafts/fork-vault-verbs.md` (F10), `fork-vault-gold.md` (F11), `fork-direct-equip.md` (F12) | fork-only: "NEVER upstream without the user's go" in the fork's own docs | items or gold enter the game outside play | none |
| `drafts/fork-ladder-runewords.md` L2 half (`prs/L2.md`) | superseded draft; L2 itself PREPARED, offer | `--ladder-runewords` is beyond game.exe on purpose (ADR 0024); live: the real game refuses Spirit in single player | none (the premise was seen live, `docs/probes/ladder-live-2026-11-29.md`) |
| `docs/upstream/pr921-modding-review-DRAFT.md` | review draft of upstream #921, not posted | a review, not our claim | n/a |
| community PR 29 review `docs/research/pr29-review.md` | a PR on our own repo by another contributor; review draft, not posted | not an upstream pack; its run card `pr29run` (TASK-74875) is To Do | `playerdef_blk.py` at fbr -35 (see section 6) |

## 5. Best two

### Best 1: P07 monster block gate (`fid/monster-block-r2`)

Closest to the contract: exhaustive over the whole row space (2,469, before 228, after 0), a control, 17 non-equivalent mutants caught, an independent verifier GO WITH FIXES with the fixes applied, `pr_guard` 0 and 0. Exactly what remains:

1. Rebase onto current upstream main and rerun the compare there (V run needed on the new base; the r2 numbers are from a base of 2026-11-20).
2. A second independent pass on the rebase (the verifier's mutants m1 to m19 were not rerun on r2).
3. The full ctest result of the rebased tree (U: "queued" at the last edit of decomp44).
4. The evidence pack `docs/research/pr-monster-block-evidence-pack.md` with `PROOF: complete`, and the 3 Limits as U lines (shield pick equals game.exe's per spawn; no Act 2 level run; 31 placeholder rows).

### Best 2: D1 Cairn portal (`fid/cairn-portal-r1`)

Smallest change (two lines, one division by 5), 39 of 39 rows to 0 of 39, 12 of 12 mutants, pr_guard and presubmit clean. Exactly what remains:

1. An independent verifier: none has run (the contract requires one).
2. The U links that touch the value: (a) the step from `FUN_0056ede0` to the missile's position is read, not run; (b) whether `FUN_0056d130` nudges a blocked spot in game.exe (d2d does); a live drill (section 6 of the doc) or an emulator run closes both.
3. The whole-input-space argument: 39 rows is under 100,000, so the pack must show that the eight stone places are all of the places (I now), or add more seeds.
4. Rebase and rerun on current main (base `52d4cdd1`, 2026-11-18); evidence pack.

Not in the best two: death-corpse-exp meets the case count and needs only a verifier and pr_guard, but its own limit says the value is at most one point and the doc says to hold it. It is the cheapest third pack if a third slot must be filled, bundled with its D2 (75 percent step) only if D2 gets its own differential.

## 6. Lab differentials needed, ranked (for cards to lane-lab)

| Rank | Differential (proposed card name) | For which pack | What it settles | How (from the files, not run by me) |
|---|---|---|---|---|
| 1 | `monsterblock-rebase`: rerun `monster_block.py game` and `compare` on the current upstream main plus an Act 2 level | rank 1, P07 | the rebase numbers; the Act 2 U | `tools/emu` flow in `docs/research/decomp44-monster-block-r2.md` section 4; needs the worker host and the game data. Cheapest: the oracle and the 2,469-case files already exist |
| 2 | `cairnportal-live` (or an emulator run of `FUN_0056d130` on a blocked subtile): drill recipe section 6 of `docs/upstream/cairn-portal-2026-11-18.md` | rank 2, D1 | the nudge U and the `FUN_0056ede0` step U; confirms the portal in the real game | the doc's recipe uses the fork verbs (lab verbs, lab binary); `d2d-lab-binary` exclusive. Not run |
| 3 | `inactiverestore-live`: run `FUN_00542b40` natively on a made-up record at A = 7,499, 7,500, 40,000 frames and read stat 6; d2d side: a level change through the console `debug` verb | the finding `docs/research/priorart/room-restore-reference.md` (deviation: d2d has no 7,500-frame life restore; V on d2d, V from three external texts, U against game.exe) | turns the game.exe side from external text into V run; also the `restore` flag filter U | the test table in that doc ("Test input"). Even with a proof the fix is a new mechanism (store monsters per room with a frame stamp), a large change: it may not be a one-claim PR. Do it for the bot's sake first (the doc's practical note: a damaged boss is at stored life in d2d and at full life in game.exe past 7,500 frames) |
| 4 | `elrun-x6`: run the real monster-hit function and read the leech line, `leech += leech * nSrcDam / 128` against "srcdam over 128" (X6 of `agent/elreference`'s `docs/research/priorart/el-rows-reference.md`, UNVERIFIED, "highest value") | the El rows oracle spec (X6, not a deviation yet) | the factor-2 question for monster leech | the spec says: decide by running the real function; first check whether d2d has monster leech at all (U) |
| 5 | `pr29run` (TASK-74875): `playerdef_blk.py` at fbr -35, holy 0, speed 64..99, and the negative arm | community PR 29 (our repo, not an upstream pack) | D2b and the rate-0 case | task card text; worker host and game data; read-only |
| 6 | `timedstate-fix` differential: after a one-rule fix, rerun the covstates2 sequences | rank 4, P08 | a candidate with before 54,685 of 100,000 and after 0 | scope one rule first; no differential needs to be built, only the fix |
| 7 | `hirelist-twice`: `FUN_00576070` run twice with the +1 flag | rank 5, P12 | whether the lists differ at all | emulator, as in pipeline row 12 |

Also read: the decomp-lane finding of `agent/thinkcompare` (`docs/research/priorart/fetish-vampire-compare.md`) gives D1 to D3 "no proven deviation", the 14 of 3,000 extra Fetish asks are a harness feed (target life default 100), so: no PR candidate and no differential needed. Two I-level watch points stay (flee pace when the Run bonus is 0; Fetish path type 13 against 2); no differential can show them today.

## 7. Findings from this session and their state (decomp lane)

| Finding | Branch | Deviation | Tag | PR-able | Next |
|---|---|---|---|---|---|
| Room restore: 7,500 frames | on main (`docs/research/priorart/room-restore-reference.md`, card inactiverestore) | d2d keeps monster life forever; game.exe restores full life at 7,500 frames or more since the store | V d2d side; game side V from external texts, U against game.exe bytes | not yet (no differential, large fix) | lab differential rank 3 in section 6 |
| El rows reference (formulas of sections 4 b, c) | `agent/elreference` (not yet on main) | none claimed; X6 leech scale open | V read (D2MOO) / U vs game.exe | no | lab differential rank 4 |
| Fetish and Vampire think | `agent/thinkcompare` (not yet on main) | none; the 14 of 3,000 are a harness artifact | V read, S for the runs | no | none |

## 8. Hand-off notes

- Slot plan for standing mode (3 open): #855 is open and is a feature; the first fidelity PR to open is rank 1, then rank 2. Both are different subsystems (monster block in `ai.hpp`, quest portal in `shared.cpp` and `setup.cpp`), so the "one PR per file" rule in the index does not block either (I: file sets not diffed).
- Old index rows that read "NOT posted" and are now merged (`pr-queue.md` rows 1 to 3j, `MAINTAINER-INDEX.md` I1 to I5, L1, F14) are not edited here (shared files); the lead may add a `> status:` banner at merge.
- Nothing here contradicts `docs/research/priorart/` text beyond what each row cites.
