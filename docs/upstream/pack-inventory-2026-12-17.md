# Upstream pack inventory, 2026-12-17: every draft and decomp finding against the PR contract

> status: current (card packinv, TASK-74897, 2026-12-17; corrected by card packinv2, TASK-74961, same day: the cairn row, a read-only audit of every fork fid/* branch against upstream main, the third candidate, the ranked lab list; see section 0b). Docs only: nothing posted, pushed, commented or labelled; no game, no emulator, no Go run. The lead reads it to pick what to prove next (owner standing mode: keep 3 upstream PRs open on psi29a/d2decomped).
> Tags: **V read** = read in the file named, this session. **U** = not checked or not settled. **I** = inferred. No number below is mine: each is copied from the file named in its row, with a V run or V read as that file tags it. I ran nothing, so none of it is V run by this card.

## 0. How I read upstream state, and the contract I scored against

- Upstream state: `gh pr list --repo psi29a/d2decomped --state all --author @me --limit 200 --json number,title,state,headRefName` (read only, 2026-12-17). It returned 199 PRs: 197 merged, 1 closed (#1005, mon_bin bounds), 1 open: **#855** (lockstep clock). The ranked queue `docs/upstream/pr-queue.md` is dated 2026-11-11 and is stale: almost every row it calls "not posted" is merged now (see section 3). A match of a draft to a PR number below is by title and branch name; where the title only resembles the claim I say I.
> update 2026-12-27: PR #855 (lockstep clock) was closed by the owner on 2026-12-27 (V, gh read); it no longer counts toward the cap of 5 open PRs.
- Contract (`docs/contracts/upstream-pr.md`, V read): a differential of game.exe's own code against ours with at least 100,000 random cases or the whole input space when smaller, mismatches before more than 0 and after 0; no U link in the causal chain (a U is verified or removed and listed under limits); `pr_guard` clean; statistics only as corroboration; one claim per PR; nothing else moved; an independent adversarial verifier; Limits in the body; an evidence pack `docs/research/pr-<topic>-evidence-pack.md` with `PROOF: complete`; authorship and body format; no game data; each post logged as `posted:`; and nothing posted without the user's go.
- Evidence packs: the 15 packs that exist (`docs/research/pr-*-evidence-pack.md`, V read: `ls`) belong to the 2026-11 batch that is all merged. **No unmerged candidate below has a pack.** So "evidence pack" is a missing item for every row in section 1; I do not repeat it per row except where it is the only thing left.

## 0b. Audit of the fork branches against upstream main (card packinv2, V read, 2026-12-17)

How: `gh pr list --repo psi29a/d2decomped --state all --author @me --json number,title,state,headRefName --limit 400` (199 PRs, same counts as section 0), `gh api repos/psi29a/d2decomped/commits/main` (head `d4533c915`, 2026-12-17; the fork checkout's own `upstream/main` ref is 2026-12-11 and I did not fetch into it), raw file reads of upstream main through `gh api .../contents/<path>` (GET only), and `git diff upstream/main...<branch>` / `git log` on the fork checkout (read only). Nothing fetched, pushed, posted, commented or labelled.

Result: the fork has 138 distinct `fid/*` branch names (local, private remote, GitHub fork). 64 of them (grouped by stem: the `-rN` variants of one claim) carry the head name of a PR in the list or share a stem with one: posted and merged, proof closed (inventory section 3 and the old queue). Seven stems have no PR of ours at all. For each, what upstream main holds today:

| Fork branch (stem) | What it is | Upstream main today (V read) | Verdict |
|---|---|---|---|
| `fid/cairn-portal-r1`, `-r2` | claim: the 5th Cairn Stone's portal offsets are subtiles (+ oracle `cairn_portal.py`, `test_cairn_portal.cpp`) | **claim merged**: maintainer commit `d8c4c89ad` (2026-11-18 21:25 UTC, `gh api .../commits/d8c4c89ad`), "The Cairn Stones' portal in the ring: offsets are subtiles (FUN_00593710)"; main's `components/game/world/quests/shared.cpp` lines 912 and 931 read `object.x + 6 / 5.f` and `lambda->x + 6 / 5.f, ... lambda->y - 3 / 5.f`, comment "subtiles: a tile is 5". `r2` exists on the private remote (base `9b64c11a`, 2026-11-18, 3 commits); the oracle files are not on main (`tools/emu/` has only `cairn_event.py`) | STALE ROW in packinv: it said "not posted" and rank 2. Merged by the maintainer, no claim PR possible. Only an oracle-only PR remains, a shape the contract does not name (owner decision). Evidence pack: `docs/research/pr-cairn-portal-evidence-pack.md` on branch agent/packcards |
| `fid/monster-block-r1`, `-r2` | claim: monster block only through NoShldBlock or a layer-7 shield | not fixed: `components/game/ai/units.hpp:523` still builds `type_info.can_block ? per_difficulty.to_block : 0`; no `test_monster_block` or `monster_block.py` on main | still open, rank 1 (section 1) |
| `fid/death-corpse-exp-r1` | claim: the corpse is told `experience - start` when the share reaches the level's start | not fixed: `components/game/world/travel.cpp` line 390 on main is still `actor->exp_lost = std::max<std::int64_t>(stat_values[kExp] - experience, 0)`, the parent line the branch diff replaces; `death_penalty.py` and `test_death_penalty.cpp` are not on main | still open, third candidate (section 5) |
| `fid/merc-levelup-life-r1` | claim: a merc's level-up sets its life (FUN_00572840) + oracle `merc_levelup.py` | **merged**: #604 (`fid/merc-life-r1`, "fight: a merc's level-up sets its new level-up life (FUN_00572840)"); main's `components/game/fight/deaths.cpp` line 648 carries the comment "FUN_0057e860 -> FUN_00572840: the level-up sets its base max life (stat 7, 0x5729d1)", and `tools/emu/merc_levelup.py` and `tests/game/test_merc_levelup.cpp` are on main | branch is the older name of #604: stale, nothing to post |
| `fid/holybolt-heal-r1` | oracle only: Holy Bolt's heal (`holybolt_heal.py`, `test_holy_bolt_heal.cpp`), no claim commit | not on main (`tests/game/test_holy_bolt*.cpp` exist for other claims; #915 changed the Holy Bolt walk) | oracle-only; no deviation shown; not a PR candidate until a rerun finds one |
| `fid/melee-block-r1` | oracle only: `mel_block.py`, `test_melee_block.cpp` | not on main | same: oracle-only; no deviation shown |
| `fid/shrine-roll-oracle-r1` | oracle only: `shrine_roll.py`, `test_shrine_roll.cpp` (shrine row roll, `FUN_0054f9d0`) | not on main (`roll_shrine` is in `components/rules/world/shrines.cpp`, comment on the 8-try re-roll at line 24) | oracle-only; it is the oracle for shrine-trace D4; no deviation shown |

Drafts the inventory marks "not merged" that main has partly or fully overtaken (the same kind of stale row as cairn):

| Inventory row | What main holds (V read unless marked I) | Fix of the row |
|---|---|---|
| section 1 P08 (rank 3 after this fix) timed-state put rule (covstates2 D1 to D5, 54,685 of 100,000 differ) | Four of the covstates2 deviations are merged: D1 Taunt/Battle Cry in the one curse slot (#625, #879), D3 Attract blocks every curse (#603, #877), D6 `curse_resistance` (#879 "share 0x20 curse slot and curse_resistance"), and D7 the States.txt group (`components/game/fight/states.cpp:142..167`, `state_group`, FUN_0056c740; the PR number I did not identify: U). D2 (Inner Sight / Slow Missiles share one slot), D4 (25-frame floor), D5 (same-skill Battle Cry) were not found fixed, not searched in depth (U) | row 4 shrinks to D2, D4, D5; the "54,685 of 100,000" is the pre-fix figure and is stale; rerun needed before any claim |
| section 1 P14 shrines (rank 6 after this fix) D1 to D6 | #879 merged (curse slot across shrines); D4 (row roll) has an oracle branch only (`fid/shrine-roll-oracle-r1`) and `roll_shrine` carries the re-roll comment; D1, D2, D3, D5, D6 not found changed (U) | note #879 and the oracle branch; the six claims stay unproven |
| section 4 `revive-mode-issue.md` | #834 (revive-think) and #1077 (resurrect place mask) are merged; I could not search main for `ResurrectMode` (GitHub code search answered 404 for this token): U | stays U; recheck by reading main's revive path before the issue is posted |
| section 4 `merc-aura-issue.md` D2 (no merc life regen) | #615 "a hurt merc regenerates its level-up life / 2000 a frame (FUN_005a6920)" and #728 "pets: a summon regenerates its life" are merged | likely covered (I): recheck against #615's diff before posting |
| section 1 P12 hire list and P11 pierce rows (ranks 4 and 5) | not found on main by title; `components/rules/monsters/hire.hpp:38` documents the list entry (FUN_00576070); `components/game/fight/missiles.cpp:535..549` has `pierce_chance` (FUN_0059f940) | no change to the rows; both stay unproven (U) |

## 1. Candidates not upstream yet, ranked by readiness (these are the packs)

Columns: claim; upstream state; proof size (cases, mismatches before / after); U links left; verifier report; pr_guard; one claim; rank; NEXT MISSING PROOF.

| Rank | Pack (private branch, base) | Claim | Upstream | Proof size | U links left | Verifier | pr_guard | One claim | NEXT MISSING PROOF |
|---|---|---|---|---|---|---|---|---|---|
| 1 | P07 monster block gate: `fid/monster-block-r2`, three commits on upstream `c1b38311` (2026-11-20) | A monster that is hit blocks only through gate A (MonStats `NoShldBlock` bit) or a layer-7 shield look, with `ToBlock` capped at 75; d2d lets every `mBL` row block (`FUN_00622720`) | not posted (no merged PR with this title or branch in the list) | 2,469 cases, the whole spawnable row x difficulty space (under 100,000, so exhaustive is the contract's route): parent 228 differ (195 + 33), claim 0; room control 0 (`docs/research/decomp44-monster-block-r2.md` section 2; body `docs/upstream/bodies/monster-block-body.md`). Whole table of 659 item codes: 24 shields, 0 disagree | 3: d2d's per-spawn shield pick equals game.exe's is not re-run; no Act 2 level could be brought up in the emulator; 31 placeholder rows not spawnable (body, Limits) | yes: `docs/research/decomp43-monster-block-verify.md` GO WITH FIXES (Opus); fixes F1 to F5, F7 applied in r2. The 19 mutants were NOT rerun on r2 (decomp44 section 2). No second pass | 0 FAIL, 0 WARN (decomp44 section 1, V run) | yes (the pets question D6 was split out: `decomp44-pet-block-trace.md`, I, no PR) | 1 | (a) rebase onto current main and rerun `monster_block.py compare` there (r2 base is four weeks old; 14 AI search PRs #1109..#1123 landed since, which touch `ai.cpp` near the call); (b) the evidence pack; (c) the full ctest of the rebased tree (decomp44 section 3: "queued", result not in the doc: U); (d) a second verifier pass on the rebase, since the mutants did not run on r2 |
| ~~2~~ merged | D1 Cairn Stones' Tristram portal offset: `fid/cairn-portal-r1` and `-r2` | the claim | **MERGED upstream** by the maintainer, commit `d8c4c89ad`, 2026-11-18 (section 0b, V read) | (the earlier row said not posted: wrong) | n/a | n/a | n/a | n/a | out of the ranking | only an oracle-only PR remains (owner's call; pack on agent/packcards) |
| 2 | death penalty corpse experience: `fid/death-corpse-exp-r1`, two commits (base `b6e6940d` era, 2026-11-16) | The corpse is told `experience - start` when the share reaches the level's start (`FUN_005359f0 0x535a63..0x535a6f`); d2d told `experience - (start + 1)` | not posted; held on purpose | 120,000 cases x 2 seeds: parent 31,792 and 31,750 differ, claim 0 (`bodies/death-corpse-exp-body.md`; `docs/research/dc36-lane-b.md` section 7). Meets the 100,000 rule | the body itself says the effect is at most one point and only in a 5 or 10 percent band after a level start; a second step (`FUN_0057f700` 75 percent) is a different deviation (D2) not covered | no (decomp36 verifier lists it as "held") | not run ("Not run for any of the three: `presubmit --quick`, `pr_guard`", dc36-lane-b section 7) | yes | 2 | verifier pass; pr_guard and presubmit; rebase (base is five weeks old). Value trivial: the doc says hold it for a PR that also fixes D2 (the 75 percent step), which would need its own differential |
| 3 | P08 timed-state put rule, now only covstates2 D2, D4, D5 (D1, D3, D6, D7 merged, section 0b) | d2d's put rule differs from game.exe's | not posted, no branch | V run: 54,685 of 100,000 sequences differ before (pr-queue row 8). No fix, so no "after" | the fix is a missing-rule change; scope one rule at a time (pr-queue row 8) | no | n/a | not scoped | 3 | choose ONE rule, build a fix, rerun the differential to 0. Not yet a pack |
| 4 | P12 hire list made once per NPC (`FUN_00578b30`, `FUN_00576070`) | game.exe builds a hire list once; d2d rebuilds on every open (UPDATE 2026-12-31, hire-list-once-trace.md: wrong, d2d does not rebuild on open, shared.cpp:508, V read; no deviation; only E1, the join roll order in game.exe, open, U) | not posted, no branch | V read both; stock generation 0 differ in 40,800 lines (pipeline row 12) | U whether the list differs at all (it may only matter for rerolling) | no | n/a | yes | 4 | emulator run of `FUN_00576070` twice with the flag, `OpenHire` twice in `test_game`; first prove the lists differ |
| 5 | P11 pierce rows follow the last-unit rule (arrows, javelins, Blessed Hammer) | the same `FUN_005a8730` filter as Lightning (#444) | not posted, no branch | S only; no oracle (pr-queue row 5) | the whole chain beyond the filter (U); reconcile with #225's pierce charges | no | n/a | yes | 5 | extend `light_pierce.py` to rows with ToHit, hit and damage functions |
| 6 | P14 shrines D1 to D6 (`docs/research/shrine-trace.md`) | operate reach, Reset timer, missile hits on players, row roll `FUN_0054f9d0`, Experience stat | not posted | none proven; game side S (emulator image was missing) | all | no | n/a | six claims in one trace: split first | 6 | rebuild the emulator image, then one claim at a time |

The old queue rows 4 (resurrect mode) and 9 (warp-walk blocked unit) are treated in section 4 (issue draft) and section 3 (#547 merged).

## 2. Open upstream now

| Item | Claim | Upstream | Proof | U links | Verifier | pr_guard | Readiness | Next |
|---|---|---|---|---|---|---|---|---|
| #855 `feat/lockstep-clock`, draft `drafts/fork-lockstep-clock.md`, text `prs/F1.md` | `d2d --lockstep` and `--time-scale`, a virtual game clock (tooling, off by default) | OPEN | not a game.exe claim: a unit test `test_lockstep` plus a devctl run (two runs give equal frames); F1.md says "Not a game.exe claim ... you may decline it" | none for a rule; the contract's differential does not apply to tooling (U whether the contract has a tooling clause: it does not say) | no report found (V read: `ls docs/upstream` shows none for F1) | pass is stated in F1.md ("two WARNs, answered") | n/a: a feature PR, outside the fidelity contract | nothing from us unless the maintainer asks; do not count it as a fidelity slot |

Standing mode wants 3 open PRs; today 1 is open and it is a feature. The fidelity slots are empty: rank 1 (monster block) and rank 2 (death-corpse-exp) in section 1 are the candidates; both are still unmerged on upstream main (section 0b). Cairn is not one of them any more.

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

## 5. Best two, and the third

With cairn out (merged, section 0b), the ranking is: rank 1 monster block, rank 2 death-corpse-exp. The "third" slot of standing mode (after monster block) is therefore death-corpse-exp, then nothing: no other row has a branch with a claim commit (section 0b: the other fork branches without a PR are oracle-only or stale).

### Best 1: P07 monster block gate (`fid/monster-block-r2`)

Closest to the contract: exhaustive over the whole row space (2,469, before 228, after 0), a control, 17 non-equivalent mutants caught, an independent verifier GO WITH FIXES with the fixes applied, `pr_guard` 0 and 0. Exactly what remains:

1. Rebase onto current upstream main and rerun the compare there (V run needed on the new base; the r2 numbers are from a base of 2026-11-20). The deviation is still on main (`ai/units.hpp:523`, section 0b), but the call moved files, so the claim commit does not apply as is (the pack on agent/packcards, section 2).
2. A second independent pass on the rebase (the verifier's mutants m1 to m19 were not rerun on r2).
3. The full ctest result of the rebased tree (U: "queued" at the last edit of decomp44).
4. The evidence pack `docs/research/pr-monster-block-evidence-pack.md` with `PROOF: complete`, and the 3 Limits as U lines (shield pick equals game.exe's per spawn; no Act 2 level run; 31 placeholder rows).

### Best 2 = third candidate: death penalty corpse experience (`fid/death-corpse-exp-r1`)

Named: **death-corpse-exp is the next pack after monster block.** The deviation is still on main (`travel.cpp` line 390, section 0b, V read). Why it is closest of the rest: its proof already meets the case-count rule (120,000 cases on each of two seeds, parent 31,792 and 31,750 differ, claim 0, V run on 2026-11-16 as `dc36-lane-b.md` section 2 tags it), the chain is two read ranges (`FUN_005359f0` `0x535a63..0x535a6f`, S/V read in decomp36) and the claim is one line. It is behind monster block because: its effect is at most one point of corpse experience, in the 5 or 10 percent band after a level start, Nightmare and Hell only (body "Limits"), and the maintainer may ask why it is worth a PR. What a verifier needs to start (nothing is run yet; every item is U until done):

1. The branch is five weeks old (base `b6e6940d`, 2026-11-16): apply the two commits to current main and rerun `death_penalty.py gen/game` and `test_death_penalty --death-penalty` and `compare` (the body's "How to re-check" block). The claim line is in `World::death_penalty`, which still has the parent text, so the rebase should be a one-hunk conflict at most (I: not tried).
2. Run `tools/pr_guard.py`, `tools/presubmit.py --quick` and the full ctest on the rebase (the body's checklist is unticked; dc36-lane-b section 7 says none was run).
3. The verifier's own harness: re-read `FUN_005359f0` `0x535a3b..0x535a95` independently and kill mutants of the one line (for example `loss` instead of `experience - low`, off by one, the unsigned test `above low`), plus a case where the loss is zero (a level-1 or Normal difficulty). The oracle already samples start, start + 1 and start + loss -1/0/1/2.
4. Decide with the owner whether it goes alone or bundled with D2 (the 75 percent step, `FUN_0057f700` `0x57f81c..0x57f86c`; d2d takes `told x 75 / 100`, game.exe takes `(told / 100) x 75` above 1,048,576, clvl 60 and up). D2 has no differential (card 2 in section 6 drafts it); a bundle needs one for D2 first.

Not a candidate: the oracle-only branches (`holybolt-heal`, `melee-block`, `shrine-roll-oracle`) show no deviation, and cairn is merged.

## 6. Lab differentials needed, ranked (for cards to lane-lab; none run by this card)

Ranked by how much each unblocks a PR. "No live game" = emulator (unicorn) plus the d2d test binary built on the worker host from the game's own data; that is the flow of `docs/emu-image.md` (V read); I did not check today that the image and the data are in place there (U). A row marked "lab binary" needs a d2d run of the fork's lab verbs (not the game): the drill recipe, not the emulator.

| Rank | Card draft | Unblocks | No live game, worker host? |
|---|---|---|---|
| 1 | `monsterblock-rebase` | P07 (gates 1, 2, 4 of the pack) | yes, emulator + ctest |
| 2 | `deathcorpse-rebase` | death-corpse-exp (gates 1, 4) | yes, emulator + ctest |
| 3 | `monsterblock-look` and `monsterblock-act2` | P07 limits L5, L7 (shrinks the Limits list; not a gate) | look: yes; Act 2: only if an Act 2 level can be brought up (it could not, U) |
| 4 | `deathcorpse-d2` | the bundle option of death-corpse-exp | yes in principle (hook the corpse inventory); large |
| 5 | `timedstate-recheck` (covstates2 D2, D4, D5 on current main) | P08 (decides whether any claim is left) | yes, `cs2_run.sh` exists |
| 6 | `shrine-d4-run` (the `fid/shrine-roll-oracle-r1` oracle against `roll_shrine`) | P14 D4 | yes, oracle exists on the branch only |
| 7 | `cairn-oracle-rerun` and `cairn-nudge` | only the oracle-only PR and the maintainer's merged fix (confirms it, no claim) | rerun: yes; the nudge read: yes; the live drill: lab binary |
| 8 | `inactiverestore`, `elrun-x6`, `pr29run`, `hirelist-twice`, `pierce-rows` | none a PR soon (bot or research items; rows kept from the earlier list: section 6 of the first version of this file) | yes (all emulator) |

### Card drafts (title, scenario, expected on both sides, evidence line)

1. **monsterblock-rebase** (rank 1). Scenario: apply the claim of `fid/monster-block-r2` by hand to current upstream main (the `block_chance` call goes to `Monster::target` in `components/game/ai/units.hpp`, line 523 on 2026-12-17), build `test_monster_block`, run `monster_block.py gen`, `game`, the d2d output, `compare` for claim and for the oracle commit alone. Expected, game.exe: the stored 2,469 rows, byte identical (game.exe did not change); d2d claim: 0 of N differ, d2d parent: 228 of N (N can move if MonStats rows changed upstream: say so), room control (`MB_SPOT=5`) 0, pins rc 0. Evidence line: the four compare lines, `pr_guard` 0 and 0, the ctest `tests passed` line, and the mutant list m1 to m19 rerun (17 abort, m14 and m18 equivalent). Tag when done: V run.
2. **deathcorpse-rebase** (rank 2). Scenario: apply `787628ff` (oracle) and `c7746e98` (one line in `World::death_penalty`, `travel.cpp` line 390 on main) to current main; run the body's "How to re-check" block with seeds 1 and 7 at 120,000 cases. Expected, game.exe: `FUN_00535ab0` told value is `experience - low` when the share reaches the level's start, else the loss; d2d claim 0 of 120,000 on both seeds, parent about 31,792 and 31,750 (these two numbers move only if the case generator changes). Evidence line: both compare outputs, the pr_guard line, ctest. Tag: V run.
3. **monsterblock-look** / **monsterblock-act2**. look: run `FUN_005739d0` (the look pick) for every shield-capable row over many seeds against `rules::monster_look` and `Monster::target`; expected both sides: the same layer-7 index per seed; evidence line: cases and mismatches (or cite the population port's existing differential if it covers it: U, not searched). act2: bring an Act 2 level up in the emulator and call `FUN_00622720` on a BaseId 0 row; expected the MonStats2 layer-7 list's chance on both sides; evidence line: rows and 0 differ, or the reason the level cannot start (the limit stays).
4. **deathcorpse-d2**. Scenario: run `FUN_0057f700` (`0x57f81c..0x57f86c`) with the corpse inventory hooked, told values 0, 1, 99, 100, 1,048,575, 1,048,576, 1,048,577, 10,000,000. Expected game.exe: `told x 75 / 100` to 0x100000, `(told / 100) x 75` above; d2d: `told x 75 / 100` always, so a differ above 1,048,576. Evidence line: rows and the first differing told value.
5. **timedstate-recheck**. Scenario: rerun the covstates2 sequences (`cs2_run.sh`) on current main for D2 (Inner Sight, Slow Missiles in one slot), D4 (25-frame floor, Taunt length 0), D5 (same-skill Battle Cry refresh). Expected game.exe: one node per state id (D2), length kept as given, 0 = no end (D4), same skill and level extends the end, lower refused, higher replaced (D5); d2d: a one-slot replace, a 25-frame floor, a no-op (the old rules; the merged PRs of section 0b may have changed them). Evidence line: per deviation, sequences run and differ; D1, D3, D6, D7 must show 0 differ now (they merged).
6. **shrine-d4-run**. Scenario: the `shrine_roll.py` oracle (`FUN_0054f9d0`, every Parm0 x level id, 100,000 seeds per cell) against `rules::roll_shrine`. Expected: the same row per seed, including the 8-try re-roll; evidence line: cells, seeds, differ count. If 0, shrine-trace D4 closes with no PR.
7. **cairn-oracle-rerun**, **cairn-nudge**. rerun: cherry-pick `8a98c838e` (the oracle) onto main, run seeds 1 to 40, then 41 to 200, and diagnose seed 20 (no d2d row on the first run). Expected: game rows equal the 2026-11-18 ones; d2d rows equal game.exe on both portals (0 differ, the maintainer's fix is in main). nudge: read or run `FUN_0056d130` (0x56d130) on a blocked subtile; expected the requested spot or a free spot nearby; settles C4 of the pack. Evidence line: rows and the placed (x, y) of five blocked spots.

Also read: the decomp-lane finding of `agent/thinkcompare` (`docs/research/priorart/fetish-vampire-compare.md`) gives D1 to D3 "no proven deviation", the 14 of 3,000 extra Fetish asks are a harness feed (target life default 100), so: no PR candidate and no differential needed. Two I-level watch points stay (flee pace when the Run bonus is 0; Fetish path type 13 against 2); no differential can show them today.

## 7. Findings from this session and their state (decomp lane)

| Finding | Branch | Deviation | Tag | PR-able | Next |
|---|---|---|---|---|---|
| Room restore: 7,500 frames | on main (`docs/research/priorart/room-restore-reference.md`, card inactiverestore) | d2d keeps monster life forever; game.exe restores full life at 7,500 frames or more since the store | V d2d side; game side V from external texts, U against game.exe bytes | not yet (no differential, large fix) | lab differential `inactiverestore`, rank 8 in section 6 |
| El rows reference (formulas of sections 4 b, c) | `agent/elreference` (not yet on main) | none claimed; X6 leech scale open | V read (D2MOO) / U vs game.exe | no | lab differential `elrun-x6`, rank 8 in section 6 |
| Fetish and Vampire think | `agent/thinkcompare` (not yet on main) | none; the 14 of 3,000 are a harness artifact | V read, S for the runs | no | none |

## 8. Hand-off notes

- Slot plan for standing mode (3 open): #855 is open and is a feature; the first fidelity PR to open is rank 1 (monster block), then rank 2 (death-corpse-exp), after the two cards of section 6 are run and a verifier passes. Both are different subsystems (monster block in `ai/units.hpp`, the death penalty in `world/travel.cpp`), so the "one PR per file" rule in the index does not block either (I: file sets not diffed).
- Old index rows that read "NOT posted" and are now merged (`pr-queue.md` rows 1 to 3j, `MAINTAINER-INDEX.md` I1 to I5, L1, F14) are not edited here (shared files); the lead may add a `> status:` banner at merge.
- Nothing here contradicts `docs/research/priorart/` text beyond what each row cites.
