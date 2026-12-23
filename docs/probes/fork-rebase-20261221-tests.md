# Fork rebase 20261221: the three python failures and the test patches

> status: note for the round on `didle/rebase-20261221` (tip before the fix `94f590c99`). Steps 4 and 6 of the runbook are pending.

## Failures and classification (V: run on the host build of 94f590c99)
| Test | Cause | Class |
|---|---|---|
| `input_verbs2_diff_d2d` | The store now opens on the tab the test wants, so the test's tab-click loop never runs. That click used to dismiss the NPC menu the greeting brings back (`menu_after_speech`, net.cpp `take_npc_quest`). With the menu up, the next right-click buys nothing (update.cpp requires `npc_menu.npc < 0`). | test follows upstream |
| `input_items_diff_d2d` | The deposit box opens holding all carried gold (upstream `0fe32648f`), so typed digits are appended. | test follows upstream |
| `cubemake_d2d` | Already fixed on the line (`94f590c99`, ignores the new `clock=` field). | test |

Verbs2 root cause detail (V): pointer session after the first buy has inventory=0 and menu=4 on the new binary, inventory=1 and menu=0 on the old one (e1c33aac). A build with `c3fe8ad37` (UI 8 refusal) reverted fails the same way; with `e3b366a32` reverted the inventory stays open but menu=4 still blocks the buy. `3a1657ac4` (game clock) was not built (its revert conflicts with later edits; not needed). Why the store opens on that tab now: U. That the menu reopens over an open store may be a d2d quirk against game.exe: U, not compared.

## Patches
Commit `a29d5df66` on `didle/rebase-20261221` (private remote, ls-remote confirmed): `tests/input_verbs2_diff_d2d.py` clicks the tab until `menu==0`; `tests/input_items_diff_d2d.py` sends Backspace x10 before `text {amount}`. Rerun on the 94f590c99 binary: 22 steps and 19 steps, 0 differences (V).

## Runbook section 4 steps 4 to 6
- Step 5 (real-d2d suite) PASS (V): the new binary headless in a slot with `--item-verbs --vault-verbs --vault-pay --no-save`; `d2dctl`, `d2dinput`, `d2dsrc` TestRealD2D and `d2dworld` TestLive all rc 0.
- Step 4 (upstream ctest) DONE, RED on one test (V, 2026-12-23 night): build rc 0; ctest 1021 of 1026 pass. Failures `test_mpq`, `test_outdoor`, `item_create_identified_d2d`, `coop_d2d` are the known baseline. `pad_use_d2d` is NEW: it fails on `build-didle-rebase-20261221` (`tests/pad_use_d2d.py:826`, `debug warps` prints no 6-column row, StopIteration) and PASSES on `build-line-20261219` (9.3 s), so it is a rebase regression, not baseline. The old pure-upstream build (10cc534) cannot serve as comparison (binary from Nov 29 lacks the flags, source tree gone). Cause (V, source diff): the fork's `debug warps` prints 8 columns; the line commit 0d3e596ed changed the test filter to `>= 6`, the forksync commit fb5fa9817 took `tests/pad_use_d2d.py` whole from the old source and lost it. Fix `1d6475e85` (test only, `== 6` back to `>= 6`) is on `didle/rebase-20261221` (private remote); the fixed script passes by hand on the rebase binary (V). Open (U): other fork-only test edits may have been lost the same way in fb5fa9817.
- Step 6 (Proving Ground fast tier, `-tier fast -parallel 1`) DONE (V): rebase build GREEN 20 RED 14 BLOCKED 1; the shipped `d2d.current` binary (cmdfeed-ff1c0d9c-clean) run the same way GREEN 19 RED 15 BLOCKED 1. The red set of the rebase is a subset of the baseline's (only `vault.equip-v2-swap` differs, red on baseline, green on rebase): no new red row. All rows are CHEATED-setup or Unverified: mechanics evidence only. Logs: `pg.log` and `pg-base.log` in the night-run directory on the worker host.
