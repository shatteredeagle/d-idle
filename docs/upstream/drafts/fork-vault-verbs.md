# Draft (local, NOT posted): "Vault verbs: whole item records out of and into the game" (fork feature F10, offer)

> status: 2026-11-29 (card upstreamindex, TASK-1243). Draft only: an offer, not a request. Nothing pushed or posted. Beyond game.exe: items leave or enter the game outside play. The fork's doc says "NEVER upstream without the user's go": this draft is how the owner decides; recommended to keep it fork-only unless the maintainer asks. Commits on the private remote, branch `didle/integrate-20261129` (tip `1475e4828`). Tags: V, S, U. Index: [../MAINTAINER-INDEX.md](../MAINTAINER-INDEX.md).

PR title (if wanted): `devctl: --vault-verbs: ground full, item full, item create, item vault, ground take, item decode, vault stats`

## What it is and why

d.idle keeps an out-of-game item store (the vault) across heroes. These verbs move whole item records between the game and that store, as the bytes the save writer produces: `ground full` / `item full` list items with their raw record and a normalised record (place cleared, the key to compare copies); `ground take` / `item vault` answer the record, then remove the item; `item create <hex> [stash|inv] [col row] [key=..] [identified=0|1]` puts a record back (a key makes a repeat answer the first result instead of making a copy); `item decode <hex>` reads a record without making it; `vault stats` is the ledger; `item purge` is drill housekeeping. Every create, take and vault logs a line. A dead hero, a joined game and a measured run are refused. `caps` lists the vault names.

One engine fix rides with it: an item made by `item create` carries an id, and the world's item counter is moved past the carried ids so a later pick-up never takes the same id (it did: a worn cap moved to the cursor).

Others: a shared stash or "mule" tool for offline players, save editors, test fixtures (a test that needs a specific item creates it from a record).

## Interface

Flag `--vault-verbs` (default off, not implied by `--lab-verbs`). Without it each verb answers `err vault verbs off`.

## Tests

`tests/vault_verbs_d2d.py`, `tests/itemdecode_d2d.py`, `tests/item_create_identified_d2d.py` (V for `vault_verbs_d2d`: passed on the integration binary; a headless `caps`, `item full`, `item decode`, `item vault` then `item create` round trip gave the same normalised record, bot-side check in the fork-integration doc).

## Files touched

`apps/d2d/devctl/vault_verbs.hpp` (new, about 270 lines), `apps/d2d/devctl/verbs.hpp`, `components/game/world/setup.cpp` (the id counter), `apps/d2d/main.cpp`, tests.

## Commits (pushed)

`d631b60d7`, `4b9af3b9a`, `6f9cd9140`, `e61f87e8d`, `5126e7f1d`, `b192c3fd9`, `f32837d84`, `373b93e83`, `611fc53b3`, `2aba9a52a`, `35ee5eaf9` (the id counter), `09cfe8eb6`; item decode `0efbf3be4`, `bfb30e63c`, `600013898`, `dac505d64`.

## Risk and maintenance

- With the flag on, items can be created: a cheat surface by nature. The key and the refusals limit duplication by accident, not by intent.
- The record format is the save writer's; a writer change upstream changes the records (the normalised compare catches it).

## Completeness

Built, tested, running on the d.idle sandboxes (S: they start d2d with `--vault-verbs`). Live-verified on d2d only.

## Offer, not request

Recommended to stay fork-only; listed so the maintainer sees everything the fork carries.
