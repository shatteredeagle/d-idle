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
- Step 4 (upstream ctest) PENDING: 2113 build targets, about 13 per minute under load. Command: `in the line's fork build dir (named build-didle-rebase-20261221): nice -n 19 cmake --build . -j4 && D2_MPQ_DIR=<the lab data dir> nice -n 19 ctest -j8 --timeout 600`; compare each failure with a pure-upstream build (known baseline: `test_mpq`, `test_outdoor`, `item_create_identified_d2d`, `coop_d2d`, `touch_controls_d2d`, `paygold_d2d`).
- Step 6 (Proving Ground fight and vendor rows) PENDING: only 23:00 to 07:00 EST.
