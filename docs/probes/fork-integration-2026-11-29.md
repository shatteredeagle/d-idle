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

| Cell (brief's names) | Command shape | Equal |
|---|---|---|
| rare 14 x 10000 | `igo <rin,jew,aar,ob1,sst,am1,dr1> 6 <30,85> 1-10000` | 140000 / 140000 |
| magic 6 x 5000 | `igo <amu,ob1,dr1> 4 <30,85> 1-5000` | 30000 / 30000 |
| unique / set 12 x 3000 + 6 x 1500 | `igo <rin,aar,cap> <5,7> <1,30> 1-3000`; `igo <8cb,hax,aar> <5,7> 5 1-1500` | 45000 / 45000 |
| crafted asked directly 16 x 3000 | `igo <rin,amu,aar,sst> 8 <20,40,60,90> 1-3000` | 48000 / 48000 |
| the 7 socket rows | `cube <123..126> 40 <two bases> <20,50> 1-2500` (8 cells); `cube <15,16,147> 40 axe,lsd 30 1-2500` | 55000 / 55000 |
| forced 8 rows | `cube 6`, `cube 7,8,9,10`, `cube 17`, `cube 18`, `cube 19` | 16000 / 16000 |
| crafted 36 rows x 4 bands | `cube <64..99> L <its base> L 1-300`, L = 20 / 40 / 60 / 90 | 43200 / 43200 |
| upgrade 1400 / 1400 | `cube <129..132> 40 <cap>xap, buc>xuc, xap>uap, ltp>xtp, hax>9ha, 9wa>7wa, brs>xrs> 30 1-200` | 1400 / 1400 |
| upstream's own | `remade 1-5000` | 5000 / 5000 |
| `items 1-10000` | the known elixir | 9994 / 9995 |
| upstream's `rare 1-5000` | elixir asks (below) | 4993 / 5000 |

The upgrade cells now run through game.exe's FUN_00565ab0 (the cube oracle with the tier's class in the match array, `IN>TIER`), not the separate FUN_00557ab0 script of G5b, which was not kept; same 7 bases, 200 fingerprints each, defence, durability, mods and seeds compared.
Runner: `oracle-all.sh` over 224 cells, 8 at a time, under `tools/agentrun.sh`.

## Fork tests (V, the worker host)

- Unit, built in the integration tree (24 targets, all rc 0): `test_cube`, `test_cube_make`, `test_drops`, `test_rules`, `test_save_file`, `test_affix_own_seed`, `test_books_row`, `test_classic_items`, `test_item_unit_seed`, `test_mod_damage_hold`, `test_rare_roll`, `test_remade_item`, `test_set_pick_old`, `test_stand_quality`, `test_unique_found`, `test_game_tables`, `test_drop_at`, `test_imbue_reply`, `test_gold_placeholder`, the Act 1 treasure test, `test_game`, `test_combat`, `test_monsters`, `test_protocol`.
- Python verb tests on the binary (game data on the worker host): `save_atomic_d2d`, `cubemake_d2d`, and the nine regression tests `lab_verbs_d2d`, `item_verbs_d2d`, `vault_verbs_d2d`, `item_colour_d2d`, `item_pic_d2d`, `labels_d2d`, `merc_verbs_d2d`, `cursor_verb_d2d`, `overlay_d2d`, then `smoke_d2d`: all pass. `paygold_d2d`: fail, pass, pass (the failing line "the differing line carries only the stash gold", the flake shape the rebase round recorded for the earlier binaries, U that it is a flake).
- Not run (U): upstream's whole ctest, the rest of the fork verb tests, any Proving Ground scenario.

## Bot side (V)

- `go test -p 1 ./internal/d2dctl/` (fakes): ok.
- Headless d2d of the new binary in a d2d slot (`D2D_AGENT=forkintegrate tools/d2dslot.sh run`, `--headless --item-verbs --vault-verbs --vault-pay`, throwaway HOME, no real save read or written): `TestRealD2D` PASS; a throwaway client program on `d2dctl` (not committed): `caps` lists every vault name plus `cube.make`, `VaultCaps().Complete()` true, `vault stats`, `item full` (8 records), `item decode` of each, `item vault` of a carried potion then `item create` of its bytes gives the same norm hex, the stats count 1 vault and 1 create.

## What differs from game.exe now

- The elixir (`elx`): game.exe draws its roll (FUN_0065e8e0) and d2d stubs it, so the own seed after differs; 1 line of `items`, and the 5 printed of the 7 lines of `rare` (V; the other 2 not printed, U that they are elixirs too). Known before this card.
- From the itemgen docs, unchanged (S): a cube base upgrade keeps no new block, speed or base weapon damage on d2d's item; the transmute's sound.
- Not compared (U): gambling and imbue entry points, the owner's class on class items.

## For the rollout (coordinator)

1. Image from `bin/d2d.integrate-20261129-1475e4828` (`fork-rebase-builder.sh image` takes the builder's binary by ref; this one was built on the worker host, so pass it with `tools/dev-update.sh --d2d <path>`), in the night window, after the owner's go.
2. Before: the rebase round's open checks still apply (upstream ctest, the bot-side real-d2d suite, one Proving Ground scenario each for a fight row and a vendor row; docs/probes/fork-rebase-20261128.md "Ready to run").
3. After: `caps` on each sandbox lists `cube.make` and the vault names; one hero plays a town visit with a buy; `ops save check` valid; the d2dctl `CubeMake` client (bot branch `agent/forkcube`) can then go on.
4. Rollback: the running `d2dbot:devp30t` image (its d2d is the devp30 atomic-save build).
