# Fork rebase round 2026-11-30 (branch pushed, built, tested; nothing switched)

> status: current (card forkrebase3, TASK-1242, 2026-11-29). Private fork line `didle/rebase-20261130` = upstream main `10cc53438` merged into `didle/integrate-20261129`. No image was built or loaded, no container, sandbox, lab binary or i0..i5 instance was touched; the rollout is the coordinator's (last section). Tags: V = verified (how said), S = read in a doc or log, U = unverified. Not verified live (no game instance used). Previous rounds: [fork-rebase-20261128.md](fork-rebase-20261128.md), [fork-integration-2026-11-29.md](fork-integration-2026-11-29.md); sync status: [upstream-sync-2026-11-29.md](upstream-sync-2026-11-29.md).

## The branch (private fork, private remote only)

`didle/rebase-20261130`, from `didle/integrate-20261129` (`1475e4828`) by the routine of docs/process/fork-sync-cadence.md (rule 3: upstream main merged into the newest integration line, no rewrite, no force-push). The name is `rebase-` so the drift timer (which watches only `didle/rebase-*`) sees this line again.

| Commit | What |
|---|---|
| `21f573ab4` | merge of upstream main `10cc53438` (2026-11-29 14:51 CET, still upstream's tip at 09:48 EST, V `git fetch upstream`), conflicts resolved as below |

V: `git ls-remote <private remote> refs/heads/didle/rebase-20261130` printed `21f573ab49ea...` after the push. A slash-free alias branch `rebase-20261130` (same commit) exists in the worker host's fork checkout only, for `build-fork.sh`, which names files after the branch.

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

## Binary

TODO

## Equality with game.exe (the 224-cell oracle)

TODO

## Fork tests

TODO

## Upstream ctest against pure upstream main

TODO

## Bot side

TODO

## What differs from game.exe now

TODO

## For the rollout (coordinator)

TODO
