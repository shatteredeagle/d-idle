# Fork integration branch 2026-11-29 (built, tested; nothing switched)

> status: current (card forkintegrate, TASK-1209, 2026-11-29). One private fork branch carries the rebased line, the atomic save, the vault verbs and caps, the item generator fixes and `cube make`. No image was built, no container, sandbox, lab binary or i0..i5 instance was touched. The rollout is the coordinator's (last section). Tags: V = verified (how said), S = read in a doc or log, U = unverified. Not verified live (no game instance used).

## The branch (private fork, private remote only)

`didle/integrate-20261129`, tip `1475e4828` (V: `git ls-remote <private remote> refs/heads/didle/integrate-20261129` after the push). From `didle/rebase-20261128` (`df517276a`):

| Commit | What |
|---|---|
| `f93afaed4` | the atomic-save patch, cherry-picked from the devp30 line's `568900934` (itself `69e8e62a7`), applied cleanly |
| `411e9c9c5` | merge of `forkcube` (`5619dac3b`: `itemgen-fix3` `3f26aaede`, which holds `itemgen-rare`, `-cubemods`, `-upgrade`, plus the `cube make` verb) |
| `1475e4828` | `caps` lists `cube.make`; the cube oracle and its twin take `IN>TIER` base-upgrade jobs |

- The vault verbs and caps were already in the rebase line: `didle/atomic-save-devp30-20261128` (what the sandboxes run) is `didle/rebase-20261128`'s ancestor `418eb9319` plus the one atomic-save commit (V: `git rev-list --count rebase..atomic-save-devp30` = 1). So the brief's premise that the sandbox line has verbs the rebase line lacks did not hold; nothing else had to be carried.
- The generator had moved (V, `git diff -M bf7671a78 HEAD`): the itemgen branches sit on fork commit `bf7671a78`, before upstream split `rules.hpp` into `rules.cpp`, `items/item_gen.hpp`, `items/cube.{hpp,cpp}` and ported its own rare roll (FUN_005c1bf0), the remade unique / set, the class-affix rare column and the classic (version 0) paths. Resolution: upstream's generator kept, the fork's remaining deltas ported onto it by hand: `ItemRequest` (forced `pre=` / `suf=` rows, the creation flags) as the last parameter of `roll_item` / `generate_item`; the forced row in FUN_005c1560's pick; crafted (FUN_005c21d0); the class affix as FUN_005c1940 asks; `game_affix_ids`; the cube's creation args, mods on the item (chance on the unit seed, value on the own seed), ethereal x1.5 per cube mod, the base-upgrade redraw and the copy's seeds; `cube_dry` and the verb. Upstream's classic quality draw and `replenish_arm` in `cube_make` kept.
- Two small changes of meaning, both in the merge commit: the made item keeps its unit seed after the transmute (`seed_kept`, upstream's `item_seed`), and `cube_same_item` no longer compares the fingerprint: upstream now stamps `uid` from the unit seed, so two dry runs on different seeds never compared equal and every gem upgrade answered `det=0` (V: `test_cube_make` failed before, passes after).

## Binary (V)

`bin/d2d.integrate-20261129-1475e4828` under the fork directory on the worker host, sha256 `761793e3c5dda3b1...`, 19869488 bytes, provenance `.txt` next to it. Built in the worktree at that commit (clean), Release, `-DD2D_WERROR=OFF`, ninja at nice 19. No existing binary was overwritten.

## Equality with game.exe (V, emulator on the worker host, nice 19)

`drops.py` of the integration tree (game.exe's own functions in the emulator) against `drop-dump` of the integration build, line for line, 224 cells:

RESULTS

## Fork tests (V, the worker host)

UNIT

## Bot side (V)

- `go test -p 1 ./internal/d2dctl/` (fakes): ok.
- Headless d2d of the new binary in a d2d slot (`D2D_AGENT=forkintegrate tools/d2dslot.sh run`, `--headless --item-verbs --vault-verbs --vault-pay`, throwaway HOME, no real save read or written): `TestRealD2D` PASS; a throwaway client program on `d2dctl` (not committed): `caps` lists every vault name plus `cube.make`, `VaultCaps().Complete()` true, `vault stats`, `item full` (8 records), `item decode` of each, `item vault` of a carried potion then `item create` of its bytes gives the same norm hex, the stats count 1 vault and 1 create.

## What differs from game.exe now

DIFF

## For the rollout (coordinator)

1. Image from `bin/d2d.integrate-20261129-1475e4828` (`fork-rebase-builder.sh image` takes the builder's binary by ref; this one was built on the worker host, so pass it with `tools/dev-update.sh --d2d <path>`), in the night window, after the owner's go.
2. Before: the rebase round's open checks still apply (upstream ctest, the bot-side real-d2d suite, one Proving Ground scenario each for a fight row and a vendor row; docs/probes/fork-rebase-20261128.md "Ready to run").
3. After: `caps` on each sandbox lists `cube.make` and the vault names; one hero plays a town visit with a buy; `ops save check` valid; the d2dctl `CubeMake` client (bot branch `agent/forkcube`) can then go on.
4. Rollback: the running `d2dbot:devp30t` image (its d2d is the devp30 atomic-save build).
