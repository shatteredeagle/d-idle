# Draft (local, NOT posted): "Direct equip verbs: a record straight onto a body slot" (fork feature F12, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe: items are worn without passing through the inventory. The fork's doc says "private fork only, NEVER upstream"; listed only so the index is complete. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if ever wanted): `devctl: item equipdirect | unequipdirect | wearset (lab, refused in a measured run)`

## What it is and why

`item equipdirect <hex> <slot> [identified=0|1]` makes an item from a vault record and wears it on a body slot, answering the displaced item's record; `item unequipdirect <slot>` answers the worn record and removes it; `item wearset` wears a set of records at once (a two-hander pushes the shield off and both come back). d.idle uses them to dress a hero from the vault in one step without a free backpack. Refused in a measured run.

Others: test fixtures (a hero in a given gear set), save editors.

## Interface

Needs `--item-verbs`, `--lab-verbs` or `--vault-verbs`; `caps` lists `item.equipdirect,item.unequipdirect,item.wearset`.

## Tests

`tests/devp29_d2d.py` (unit fields compared after the next frame, identified checks) (S: in the fork; U whether it ran on `1475e4828`).

## Files touched

`apps/d2d/devctl/direct_equip.hpp` (new, about 240 lines), `apps/d2d/devctl/verbs.hpp`, `docs/control_channel.md`, test.

## Commits (pushed)

`b057d7dd8`, `99504e0b5`, `13564adf6`, `4c5d1ae03`.

## Risk and maintenance

- The reply is the only copy of a removed item; a lost reply loses it. An order-id request to fix that is open on the fork side (S: fork-requests 2026-11-28, D1).

## Completeness

Built and tested in the fork; running on the sandboxes as part of the `--item-verbs` / `--vault-verbs` build (S). The order-id safety is not built (U).

## Offer, not request

Not recommended for upstream.
