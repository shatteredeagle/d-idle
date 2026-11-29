# Draft (local, NOT posted): "Vault gold: pay and credit stash gold, read an item's sell price" (fork feature F11, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe: gold changes outside play. The fork's doc says "NEVER upstream without the user's go"; recommended to keep fork-only. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: --vault-pay: debug paygold, debug creditgold (stash only, once per order id), item price (read-only)`

## What it is and why

d.idle's vault shop is paid in the hero's stash gold and sells vault items for gold. `debug paygold <amount> <orderid>` takes the amount from the stash gold only (never the purse), once per order id (the last 256 ids are remembered; a repeat answers the first result); `debug creditgold` adds stash gold the same way; `item price <id> [npc]` answers the engine's own sell price for an item at a vendor, read-only. Refused in a measured run.

Others: hardly any outside d.idle; perhaps a mod with a gold sink.

## Interface

Flag `--vault-pay` (default off, not implied by `--lab-verbs`); `item price` needs `--vault-verbs`. `caps` lists the paygold name when on.

## Tests

`tests/paygold_d2d.py`, `tests/creditgold_d2d.py`, `tests/itemprice_d2d.py`. On the integration binary `paygold_d2d` went fail, pass, pass; the failing line carried only the stash gold, the flake shape seen on two earlier binaries (V that it failed once; U that it is a flake, not a bug).

## Files touched

`apps/d2d/devctl/debug_hero.cpp`, `components/rules/items/item_price.hpp` (read only), `apps/d2d/main.cpp`, tests. About 650 lines with tests.

## Commits (pushed)

`ee5d28811`, `384c0ffd9` (paygold); `de0aef2b5`, `63b1cecde` (creditgold, item price).

## Risk and maintenance

- A gold write by design; the order id makes a resend safe, not a misuse.
- The paygold flake is open (above).

## Completeness

Built, tested (one flaky test, U), running on the d.idle sandboxes (S: they start d2d with `--vault-pay`).

## Offer, not request

Recommended to stay fork-only; listed for completeness.
