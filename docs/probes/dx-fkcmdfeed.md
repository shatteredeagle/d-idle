# dx-fkcmdfeed: one feeder file for the command and item verbs

> status: written 2026-12-22 (card fkcmdfeed, TASK-75134; plan item 21 of [../research/devctl-exit-plan-2026-12-19.md](../research/devctl-exit-plan-2026-12-19.md), card text in [../research/devctl-exit-cards-2026-12-19.md](../research/devctl-exit-cards-2026-12-19.md)). Tags: V verified by the command named, S shown by an existing record, U unverified. Fork code is not in this repo (GPL, docs/decisions.md); this file is the record. Follows [dx-fkverbfiles.md](dx-fkverbfiles.md) and dx-fkjournal.md (branch `dx-journal`).

## The commit (V)

Private fork remote, branch `dx-cmdfeed`, tip `ff1c0d9cdf210ecb78d6d4cc37564ebd6214fd5c` on `eaf4dd564` (the `dx-journal` tip, serial chain). V: `git ls-remote` of the private remote printed `ff1c0d9cdf210ecb78d6d4cc37564ebd6214fd5c refs/heads/dx-cmdfeed` after the push of 2026-12-22 (no GitHub remote touched). Diffstat (V, `git diff --stat HEAD~1`): 5 files, 81 insertions, 23 deletions.

## AC1: what the feeder holds (V, read from the commit)

New fork-only file `apps/d2d/devctl/cmd_feed.hpp`, namespace `d2d::client::cmd_feed`. Each function is the exact `session.send(cmd::...)` (plus the local side effect the client's pointer path also does) that the handler sent before; no behaviour was changed by the move.

| Feeder function | Message(s) | Called by (handler, parse and reply only) |
|---|---|---|
| `select_skill` | skillbar `choose`, host hand, `SelectSkill` | `cmd skillhold` (fork_verbs.hpp), `cmd select` (verbs.hpp) |
| `use_skill` | `UseSkill` per held frame | `verb_hold_frame` (click_hold.hpp) |
| `repair`, `to_belt`, `to_body`, `merc_item`, `drop`, `identify_with`, `stash_gold` | `Repair`, `ToBelt`, `ToBody`, `MercItem`, `Drop`, `IdentifyWith`, `StashGold` | `cmd repair/tobelt/body/merc/drop/idwith/stashgold` (fork_verbs.hpp) |
| `belt_put` | `ToCursor` then `ToBelt` | `cmd belt put` |
| `send_plan` | every `Command` of an `item_verbs::Plan` in order | `item equip/unequip/move/identify/drop/merc-*`, `gold deposit/withdraw` |
| `buy`, `sell`, `pickup`, `take_portal`, `take_waypoint` | `Buy`, `Sell`, `Pickup`, `Interact -2000-which`, `Waypoint` then close the panel | `buy`, `sell`, `pickup`, `portal`, `waypoint` (world_verbs.hpp) |

Already fork-only before this card (V, read): the item and gold verbs' Commands are built by `plan_*` in `components/game/item_verbs.hpp`; the feeder only applies the plan. Refusal checks (rules run on copies: vendor, gold, space, panel open) stay in the handlers: they name the refusal in the reply, they do not build a message. All `Command` types are upstream's (`components/game/protocol.hpp`, V: `git grep "struct Repair"` and the others on `564b44792`); the fork adds none.

Not moved, on purpose (V, read): upstream's own `cmd` verbs in `verbs.hpp` (`move`, `skill`, `interact`, `pickup`, `resurrect`, `stat`, `skillpt`, `belt`, `waypoint`, `caravan`, `imbue`, `place`, `hand`, `use`, `grid`, `transmute`, `said`, `chat`, `trade`, `buy`, `sell`, `close`) build their Command inline. They are upstream's code and moving them would add hunks to his file, the opposite of the card's aim. Also not moved: `debug_skills.cpp` `UseSkill` (family 11, lab setup, not this family).

## AC3: upstream-owned files the family still touches (V, by `git diff -U0 564b44792 HEAD` in the fork, files upstream has)

5 files, 12 hunks that belong to families 9 and 10 (the file totals are larger, the rest are other families):

| File | Hunks of this family | What |
|---|---|---|
| `apps/d2d/devctl/verbs.hpp` | 7 of 12 | include of `fork_verbs.hpp`; the `fork_cmd` call at the top of `cmd`; the `cmd select` block (3 lines now); `grid ... stash`; the `cmd` usage text; the `register_fork_verbs` call; `menu choose` (client-side action, not a Command) |
| `apps/d2d/options.cpp` | 1 (11 fork flags in one hunk, one of them `--item-verbs`) | flag registration |
| `apps/d2d/options.hpp` | 1 | the bool `item_verbs` |
| `apps/d2d/session.hpp` | 1 of 2 | `menu_choose` field for `menu choose` |
| `apps/d2d/main.cpp` | 1 line of 23 hunks | `set_item_verbs(options.item_verbs)` |

The count was not lowered by this card (the hunks were already single calls after fkverbfiles); what changed is that no upstream-owned file builds a Command of ours. `verbs.hpp` has no `cmd::` of the fork's except the unavoidable `grid ... stash` ternary (U: kept as a one-token change in upstream's line, not moved).

## AC2: tests

Build (V): `cmake -S wt-cmdfeed -B build-cmdfeed -G Ninja` with the flags of dx-fkjournal.md, then `ninja -j4 d2d`, nice 19, through `tools/agentrun.sh fkcmdfeed --ttl 3600`, after the 1-minute load was below 40. Only target `d2d`; no other target was built (the 2000 test targets were not, `D2D_CHECK_HEADERS` was OFF, U). New binary sha256 `77c08e0269ca...`, parent (`build-journal`) `7dc5ca3aa13c...`.

- V, `ctest -R "item_verbs_d2d|input_verbs_d2d|vault_verbs_d2d|merc_verbs_d2d|lab_verbs_d2d|labels_d2d|cursor_verb_d2d|paygold_d2d|creditgold_d2d|combat_reads_d2d|smoke_d2d"` in `build-cmdfeed`: `100% tests passed out of 11`.
- V, the item-verb differential `tests/input_items_diff_d2d.py <d2d>` (the click path against the verb path): **3 differences of 19 steps, not 0**: `gold deposit 300 (pointer path: coin, amount box, Enter)`, `gold refusal: more than carried`, `move pack to stash 2,2`, each differing in `dump_player`, `dump_stats`, `gold`. The same run on the parent binary (`build-journal`, tip `eaf4dd564`) gives the same 3 differences and the same 16 OK steps (V, both runs read). So the feeder introduces none, and "still 0" is NOT met because it was not 0 at the parent. U: why (the three steps follow the gold pointer step; probably the gold amount box path leaves gold on one side only, and the stash move is judged on the gold digest). To close: run the differential on the `dx-verbfiles` binary and earlier to find where the first difference appeared, then decide whether the test or the engine is wrong.
- V, golden input file: `d2ddet wirecheck -golden internal/d2dctl/testdata/wire -file input.txt` (flags `--lab-verbs --item-verbs`) on the new binary and on the parent: identical, `pass:14 FAIL:3 skip:59`, exit 1. The 3 fails are the same on both: `item reward-state` (the verb is not on this branch), `quest status` and `quest text` (unknown verb: the fork's quest verbs are on another branch, as in dx-fkline.md). So "the golden input file passes" is NOT reached; it is no worse than the parent (S: dx-fkline.md and dx-fkjournal.md record the same quest failures).
- Not run (U): the full ctest, the other wire golden files (reads, lockstep, vault), the scenario event digests (no verb in the scenarios touched), no game.

## Unmet or open

- AC1 met (V, commit above; limit: refusal checks stay in handlers).
- AC2 not met in its letter: both checks run and are identical to the parent, but neither is green (3 differences, 3 golden fails), for reasons older than this card.
- AC3 met. AC4 met (ls-remote above).
- Bot side: no Go change; the wire text is unchanged (U beyond the two checks above).
