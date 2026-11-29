# Fork rebase round 2026-11-30 (branch pushed, built, tested; nothing switched)

> status: current (card forkrebase3, TASK-1242, 2026-11-29). Private fork line `didle/rebase-20261130` = upstream main `10cc53438` merged into `didle/integrate-20261129`. No image was built or loaded, no container, sandbox, lab binary or i0..i5 instance was touched; the rollout is the coordinator's (last section). Tags: V = verified (how said), S = read in a doc or log, U = unverified. Not verified live (no game instance used). Previous rounds: [fork-rebase-20261128.md](fork-rebase-20261128.md), [fork-integration-2026-11-29.md](fork-integration-2026-11-29.md); sync status: [upstream-sync-2026-11-29.md](upstream-sync-2026-11-29.md).

## The branch (private fork, private remote only)

`didle/rebase-20261130`, from `didle/integrate-20261129` (`1475e4828`) by the routine of docs/process/fork-sync-cadence.md (rule 3: upstream main merged into the newest integration line, no rewrite, no force-push). The name is `rebase-` so the drift timer (which watches only `didle/rebase-*`) sees this line again.

| Commit | What |
|---|---|
| `21f573ab4` | merge of upstream main `10cc53438` (2026-11-29 14:51 CET, still upstream's tip at 09:48 EST, V `git fetch upstream`), conflicts resolved as below |
| `d7e6d7769` | fork fix: the Town strings (section "Town strings" below) |

V: `git ls-remote <private remote> refs/heads/didle/rebase-20261130` printed `d7e6d7769aef...` after the second push (`21f573ab49ea...` after the first). A slash-free alias branch `rebase-20261130` (same commit) exists in the worker host's fork checkout only, for `build-fork.sh`, which names files after the branch.

- Drift before: 194 behind, 158 ahead (V `git rev-list --count --left-right`). After: 0 behind (V `git rev-list --count HEAD..upstream/main`).
- Our merged upstream PRs: the 11 of ours that upstream merged after the old base (#834 revive think, the guided-missile and Poison Explosion batch, `search.py`, the monster-foe refactor) are now in the line, and none has a fork copy (V: subject search of `upstream/main --not integrate` against `upstream/main..integrate` found 0; `git log --author=<our account> upstream/main --not HEAD` is empty after the merge). Nothing is carried twice.

## What the line carries over upstream

147 non-merge commits, 134 files, +10826 / -239 (V `git rev-list --count --no-merges upstream/main..HEAD`, `git diff --shortstat upstream/main HEAD`); by files: tests 36 %, `components/game` 14 %, `assets/icon` 13 %, `apps/d2d` 11 % plus `apps/d2d/devctl` 10 % (V `--dirstat`). By round (V `git log --first-parent`):

| Part | Where it came in |
|---|---|
| atomic save (temp, checked writes, fsync, rename, `.bak` of the last whole save) | `f93afaed4` (integration line) |
| item generator fixes: crafted roll, forced `pre=` / `suf=`, creation flags, cube output mods on the item, ethereal x1.5 per cube mod, base upgrade, class affix, `game_affix_ids`; the `cube make` verb and `caps cube.make`; the oracle modes `drops.py igo` / `cube`, `drop-dump igo` / `cube` | `411e9c9c5` (forkcube merge), `1475e4828` |
| forkcaps: `cmd skillhold`, caps `input.use-item`, `input.cast-*` | `bd2140853`..`b88f72bd6` |
| devp29 direct equip verbs (`item equipdirect`, `unequipdirect`, `wearset`) | `b057d7dd8`.. |
| devp26 lab reads (pads, position, grid raw, warptriggers click), stepverbs (super spawn, object add/state, merc hire/level/heal, wp list, quest words) | 2026-11-23 rounds |
| vault verbs and caps (`item vault`, `vault stats`, `debug creditgold`, `item price`, paygold, the unit id guard) | 2026-11-21/22 rounds |
| the older lab and item verbs, labels, overlay, frame feed, cursor, `--ladder-runewords`, the icon art without third-party art | before 2026-11-21 |

Switch defaults (V read in `apps/d2d/main.cpp` after the merge): `--lab-verbs`, `--item-verbs`, `--vault-verbs`, `--vault-pay`, `--ladder-runewords` all `false`, as before.

## Conflicts and how they were resolved

Five files, exactly the merge-tree forecast of the sync doc (V `git merge` output). Everything else auto-merged; the merged tree compiled first time (all 1973 targets of the tests-on build, V `ninja` rc 0), so no meaning conflict like the round-31 `buy` message turned up at compile time.

| File | Hunk | Resolution (rule 4: upstream's where it has the change, our lab hunks stay) |
|---|---|---|
| `apps/d2d/session/controls.cpp` | include list (our `save_file.hpp` vs upstream's `player_relations.hpp`, `protocol.hpp`) | all kept |
| `assets/icon/README.md` | the file table | upstream's new Android icon row taken; the fork's own `hero.png` / `steam-*.png` rows kept (the fork removed the svg masters and `steam-render.sh` on purpose, `768de7755` / `92a573ce9`) |
| `components/game/fight/strike.cpp` | `Fight::land`: our combat journal note vs upstream's soft-blow get-hit flag | upstream's soft-blow line and `blow_hurt(..., !blow.no_get_hit)` taken, then our journal note on the result, as before |
| `components/rules/items/item_gen.hpp`, `components/rules/rules.cpp` | 2 + 5 hunks: our `ItemRequest*` vs upstream's `int record_flags` on `roll_item` / `generate_item`; the socket and ethereal flag tests; the magic-to-superior fallback's recursion | the decision below |

## Decision: the item creation flags

Since 2026-11-28 upstream's `roll_item` / `generate_item` take the create record's +0x80 bits as `int record_flags` with `kNoEthereal` 2, `kForceEthereal` 4, `kNoSockets` 8 (`134f4591b` start items, `200f50330` imbue). Our `ItemRequest` carried the same three plus 0x10 and the forced rows.

- **Flags: upstream's int, extended by one bit.** `record_flags` stays the one flags parameter, with upstream's names and values; the fork adds `kForceSockets = 0x10` (game.exe: sockets for sure, the 33 % draw still spent). The socket test becomes `(record_flags & kNoSockets) || (!under && !(record_flags & kForceSockets))`; the ethereal test is upstream's line unchanged (ours was the same logic in another order: neither draws when bit 2 is set, both draw and then force on bit 4). The fork's `item_flags::` names are gone.
- **Forced rows: their own parameter.** `ItemRequest` is renamed `ForcedAffixes` and holds only `prefixes[3]`, `suffixes[3]` (FUN_00558d90's +0x68 / +0x74), passed as a new last parameter `const ForcedAffixes* forced = nullptr` after `record_flags`. Upstream has nothing that says a forced row, so a clean mapping onto the int is impossible: rows are six row numbers, not bits.
- Call sites: `cube.cpp` builds `record_flags` (`sock` without a count `kForceSockets` else `kNoSockets`; `eth` `kForceEthereal` else `kNoEthereal`) and a `ForcedAffixes` from `pre=` / `suf=`; `drop-dump cube` passes `kNoSockets` as an int; `test_cube` uses upstream's names; upstream's own callers (`setup.cpp` start items, the imbue) are unchanged. `docs/research/re/drops.md` and the `cube.hpp` comment follow.
- Why: the future upstream PRs (drafts `itemgen-cube-flags.md`, `itemgen-forced-affix.md`) then match the fork: PR 1 adds one constant and passes flags from the cube; PR 5 adds the one `ForcedAffixes` parameter. This is the shape the sync doc proposed (section 1.4). Behaviour change against the integration line: none intended; the oracle below checks it.

## Town strings (coordinator note, fixed in `d7e6d7769`)

The coordinator passed on a finding of the maintainer-index agent: text inside string literals read "ClientSession". V (`git show 554cff0ee`, `git grep` on both sides):

- The slip is **ours**: fork commit `554cff0ee` (2026-11-22, "Mirror upstream's Town -> ClientSession rename (6694a7bb0) on the fork side before the merge") renamed the word everywhere, string literals included. Upstream's own rename never touched them: upstream main has `"1 Town"` and `"Town Portal"` (V `git grep upstream/main`).
- What it broke (V source read; effect in play U): `apps/d2d/load.cpp`, game.exe's level-type names (`"1 Town"` .. `"5 Town"`, 0x6e7d50) read `"1 ClientSession"` ..; `apps/d2d/skills/pad.hpp`, the skill name the skill pad dispatches through a carried tome read `"ClientSession Portal"`, so the Town Portal skill name never matched there; three comments (`scene.hpp`, `skills/bar.hpp`, `frontend/frontend.cpp`). Every fork binary since the 2026-11-22 round carries it (the sandboxes' `d2d.integrate-20261129-1475e482-linuxbuild` too).
- Fix: `d7e6d7769` puts upstream's text back; `load.cpp`, `pad.hpp`, `bar.hpp` and `frontend.cpp` are now byte-equal to upstream main (V `git diff upstream/main -- <files>` empty). A search of every fork-only added line for "ClientSession" inside quotes or outside a type use finds nothing else (V). Fork-only fidelity fix, nothing to send upstream (upstream never had it); list it in the PR index as "fork slip, fixed, no upstream PR".

## Binary (V)

| Item | Value |
|---|---|
| For rollout | `bin/d2d.rebase-20261130-d7e6d776-linuxbuild` under the fork directory on the worker host, sha256 `6a0e3d85afb07227c58f8c6f6681368f9895f8b2ad909a59051f08bbcb6dcf75`, 19044272 bytes, provenance `.txt` next to it |
| How | `tools/ops.sh run build-fork.sh rebase-20261130 --jobs 3` (the ops script, the linux build container on the NAS builder) from a local slash-free alias branch at `d7e6d7769`, deleted after; 443 s, rc 0 |
| glibc | highest symbol versions `GLIBC_2.38`, `GLIBCXX_3.4.32` (V `objdump -T`), below the sandbox image base's 2.43 |
| Also built, not for rollout | `bin/d2d.rebase-20261130-21f573ab-linuxbuild` (the merge commit alone, sha256 `2f479a58598f04c6...`, provenance written); kept, never overwritten |

No existing binary was replaced (the script refuses an existing name; V). One incident: the first container build at `--jobs 6` dropped the NAS to 2.1 GB available and `build-fork.sh`'s own guard stopped the `d2-builder` container (exit 3, no artifact). I started the container again (`docker start d2-builder`, it was the build infrastructure my run had stopped; restart policy `unless-stopped`, 7.5 GB available then) and built at `--jobs 3`. No sandbox or play container was touched.

Host build for the tests: the merged tree configured with `D2D_BUILD_TESTS=ON`, `D2D_BUILD_TOOLS=ON`, Release, `-DD2D_WERROR=OFF`, ninja at nice 10 on the worker host (`build-rebase-20261130`, all 1973 targets rc 0; `d2d` rebuilt at `d7e6d7769`); pure upstream main `10cc53438` the same way in its own worktree (`build-upstream-10cc534`, 1941 targets rc 0).

## Equality with game.exe (the 224-cell oracle, V)

The integration doc's 224 cells (`integrate-work/oracle-jobs.txt`, copied unchanged), `drops.py` of the rebase tree against `drop-dump` of the rebase build, 6 at a time, nice 19, under `tools/agentrun.sh`. `drop-dump` comes from the merge commit's build; the Town fix touches only `apps/d2d`, not `drop-dump`'s sources.

| Cell (brief's names) | Equal now | Integration line |
|---|---|---|
| rare 14 x 10000 | 140000 / 140000 | same |
| magic 6 x 5000 | 30000 / 30000 | same |
| unique / set (18 cells) | 45000 / 45000 | same |
| crafted asked directly 16 x 3000 | 48000 / 48000 | same |
| the 7 socket rows (11 cells) | 55000 / 55000 | same |
| forced 8 rows | 16000 / 16000 | same |
| crafted 36 rows x 4 bands | 43200 / 43200 | same |
| upgrade | 1400 / 1400 | same |
| `remade 1-5000` | 5000 / 5000 | same |
| `items 1-10000` | 9994 / 9995 | same (the elixir) |
| `rare 1-5000` (the asks) | 4993 / 5000 | same (the elixir asks) |

Total 398587 / 398595, the 8 unequal lines the known elixir ones. So the flags decision and upstream's generator commits since 11-27 (start items in the first game, the imbue as a drop, the no-sockets draw order, a new weapon's base damage) changed no oracle line.

## Fork tests (V, the worker host)

- Unit, rebase build, 25 targets, all rc 0: the integration doc's 24 (`test_cube`, `test_cube_make`, `test_drops`, `test_rules`, `test_save_file`, `test_affix_own_seed`, `test_books_row`, `test_classic_items`, `test_item_unit_seed`, `test_mod_damage_hold`, `test_rare_roll`, `test_remade_item`, `test_set_pick_old`, `test_stand_quality`, `test_unique_found`, `test_game_tables`, `test_drop_at`, `test_imbue_reply`, `test_gold_placeholder`, the Act 1 treasure test, `test_game`, `test_combat`, `test_monsters`, `test_protocol`) plus upstream's new `test_start_items` (it calls `generate_item` with `kNoEthereal | kNoSockets`, the flags API this round kept).
- Python verb tests, one at a time on the rebase build's d2d: `save_atomic_d2d`, `cubemake_d2d`, `lab_verbs_d2d`, `item_verbs_d2d`, `vault_verbs_d2d`, `item_colour_d2d`, `item_pic_d2d`, `labels_d2d`, `merc_verbs_d2d`, `cursor_verb_d2d`, `overlay_d2d`, `input_verbs_d2d`, `input_verbs2_diff_d2d` (22 steps, 0 differences), `itemprice_d2d`, `creditgold_d2d`, `smoke_d2d`: pass. `paygold_d2d`: see the flake row below.
- **`input_cast_tp_diff_d2d` (forkcaps): 2 differences of 22, twice on the rebase build (merge commit and `d7e6d7769`); 0 of 22 on the integration binary in the same hour (V).** Both are results of upstream behaviour (rule 5), not of a conflict resolution:
  - `refusal: empty tome` (REFUSAL-MOVED-SOMETHING): the tome from `debug give tbk` now carries 4 charges where it carried 2 (V: `tome=[3]` after the first cast against `tome=[1]` before), so the third use is not a refusal: the scroll is cast in both arms. The test's setup assumption broke; which upstream commit makes the new tome fuller is U. Test fix (fork, next round): empty the tome by charges read, not by a count of two.
  - `hold Inferno (channel), right hand (verb run only)` (HOLD-PROPERTY): `cmd skillhold` of Inferno for 50 frames starts one cast and then no breath (mana 200 -> 200, 0 missile sightings while held; integration: 3 sightings, 1 mana). Upstream reworked the held breath on 11-28 (`c0ad0fc06` renewal puts the sequence at row 8, `42051e2f4` a released breath's channel ends by flag 0x40), and upstream's own `test_inferno_channel` passes on this build. U whether a held right button on the same build breathes (the test compares only the verb run for channels). Until the fork owner checks, treat `cmd skillhold` of a channel skill as unverified on this line; Zeal (left, repeat) and Fire Bolt (right, repeat) holds pass.

## Upstream ctest against pure upstream main (V)

`ctest -j5 --timeout 600` (`D2_MPQ_DIR` = the lab data dir, SDL dummy drivers), nice 10, then every failure once more serially.

| Build | Result |
|---|---|
| pure upstream `10cc53438` | 678 / 680 pass; fail `test_mpq`, `test_outdoor` |
| rebase line (merge commit) | 698 / 704 pass; fail `test_mpq`, `test_outdoor`, `paygold_d2d`, `item_create_identified_d2d`, `item_colour_d2d`, `coop_d2d` |

| Failing on the rebase line | Upstream | Serial rerun | Reading |
|---|---|---|---|
| `test_mpq`, `test_outdoor` | fail the same | fail | the worker host's data dir (known baseline, image-rollout3) |
| `coop_d2d` (`cmd select 32766 0 -> err select: skill 32766 is not on the hero`) | **passes** | fails; fails on the integration binary too | not new, but it is ours: the fork's `cmd select` refuses a skill the hero lacks (forkcaps), upstream's test selects one on purpose. Earlier rounds called it a baseline failure because their "pure base" was a fork line. A fork deviation the next round should resolve (gate the refusal behind `--lab-verbs`, or accept and skip the test in the fork) |
| `item_create_identified_d2d` (4 x `err dup same seed and code already carried`) | not in upstream (fork test) | fails; fails on the integration binary the same way | known, fork test against the fork's dup guard (`611fc53b3`) |
| `item_colour_d2d` | not in upstream | passes (and passed standalone) | load flake of the parallel run |
| `paygold_d2d` | not in upstream | new binary: fail, pass, pass standalone, pass in the serial ctest; integration binary: fail, pass, fail | the known flake, same failing lines on both ("digest differs in 0 line(s)", "repeat ...", "refusals ...") |

`touch_controls_d2d`, which image-rollout3 listed as failing, passes on both builds now. New failure caused by this round: none in ctest; the two `input_cast_tp_diff_d2d` differences above are the only new ones.

## Bot side

V: `D2D_AGENT=forkrebase3 tools/d2dslot.sh run -w 1800 -- realtest.sh` (the image-rollout3 script, paths changed) under `tools/agentrun.sh`, got slot 6 after the admission wait (the worker host's load stayed above 2 per core for about 25 minutes): the rollout binary `d2d.rebase-20261130-d7e6d776-linuxbuild` headless (`--item-verbs --vault-verbs --vault-pay --no-save`, slot-private XDG dirs, no real save read or written), then the `go test -c` binaries of `internal/d2dctl`, `d2dinput`, `d2dsrc`, `d2dworld` built from bot main `b4d61e31c`: `TestRealD2D` x 3 and `TestLive` PASS, all rc 0; 0 error lines in the d2d log. Not run: a `caps` listing on this binary (the `cubemake_d2d` and `vault_verbs_d2d` tests above use those verbs and pass).

## What differs from game.exe now

- The elixir (`elx`), as before: 1 line of `items`, 7 of the `rare` asks (V oracle).
- Fixed this round: the level-type names and the Town Portal skill name (section "Town strings"); effect in play U.
- From the itemgen docs, unchanged (S): a cube base upgrade keeps no new block, speed or base weapon damage on d2d's item; the transmute's sound; an ethereal weapon's base damage after a cube mod (upstream now keeps a new weapon's base damage until loaded, `f9e2cfbaa`; our x1.5 per mod does not reach it).
- Everything upstream changed between `28a6c6491` and `10cc53438` (194 commits: fight and channels, pets and revives, missiles, traps, start items, imbue, the Party screen, touch and controller input, Android): not played (U).

## For the rollout (coordinator)

1. Image from `bin/d2d.rebase-20261130-d7e6d776-linuxbuild` (sha256 `6a0e3d85...`), by the image-rollout3 round-2 procedure: `tools/dev-update-host.sh ... --d2d <that file>` with a new tag, step 0 inside the image (`--version` banner, `ldd`, the 60 s headless run, `caps` listing `cube.make` and the vault names), then one sandbox at a time with a safety copy and the 30-minute watch. Rollback: `d2dbot:devp30v` (today's image).
2. Accept or send back first: `coop_d2d` (a fork deviation in `cmd select`, all fork binaries), `cmd skillhold` of a channel skill unverified (Inferno), the `empty tome` test setup. None touches the bot's play path: the bot buys by verb, casts by `cmd`/`UseSkill` and does not use `skillhold` in a sandbox (S, docs/design/input-cast-verbs.md: the planner is dark).
3. Not run (U): a Proving Ground fight row and vendor row on this binary (step 0 of image-rollout3 ran them on the integration binary); the rest of the fork verb tests of older rounds (`levelmap`, `levelmonsters`, `levelobjects`, `combat_reads`, `input_items_diff`, `warptriggers`, `devp26`, `itemdecode`); any live game.
4. Drift: the line is 0 behind upstream as of `10cc53438`; the drift timer sees it as the newest `didle/rebase-*` tip from its next run.
