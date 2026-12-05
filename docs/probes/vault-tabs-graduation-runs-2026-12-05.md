# loot.vaultTabs graduation: scenario runs on the Mac lab (2026-12-05)

Cards vaultscfix, vaultnowhere, vaultverbs, vaultgrad (status doc: docs/probes/vault-tabs-graduation-2026-12-05.md). Tags V (run), S (source), U (unverified).

## Setup (V)
- Host: the M4 mini of the Mac lab (`tools/labmac.sh run`, one slot at a time; disk 16 GB free before launching, nothing deleted), engine commit d7e6d7769 of the lab line `rebase-20261130` (the line whose `item full` answers `#-1`; docs/probes/vault-verbs-itemfull-2026-12-05.md).
- Matrix: Paladin and Sorceress, seeds 11 and 3, 20 virtual minutes each (about one minute of wall time on the Mac). Retries: a job refused at admission (exit 75) was started again with backoff.
- Setup writes (CHEATED, mechanics only, declared in each row): level, gold, stash gold by stat verbs; potions, vault records, ground items and tab fill by the item verbs. After the start the runner wrote nothing: `no_writes` is an assertion of each row and every result carries `writes after start: 0`.
- Every row also asserts `vault_check`: `d2bot ops vault check` logic (vaultkeep.Check, CheckShop, vault.InspectFindings) over the hero's vault directory after the bot ended: 0 findings.

## Result (V)
| row | Paladin 11 | Paladin 3 | Sorceress 11 | Sorceress 3 |
|---|---|---|---|---|
| vault.tabs-place | GREEN | GREEN | GREEN | GREEN |
| vault.tabs-nowhere | GREEN | GREEN | GREEN | GREEN |
| loot.filter-reveal | GREEN | GREEN | GREEN | GREEN |
| vault.tabs-move | GREEN | GREEN | GREEN | GREEN |

12 of 12 on the build with the knob set by the row, and again 12 of 12 on the graduated build (knob deleted, rows without `loot.vaultTabs`), with the two added assertions.

## What the first matrix showed (V) and what changed
- 10 of 12 GREEN the first time. Two REDs were the scenario, not the vault: the hero walked to town for potions first and left the drops lying (vault.tabs-nowhere Paladin 3: 0 missed; vault.tabs-place Sorceress 3: 5 Main cells, below the floor of 9). Fix: the rows start the hero with a belt and a pack of potions.
- `vault_missed` was RED on every clean run: GET /api/vault omits `missed` while nothing was missed. Now absent means zero (an unsampled page stays UNOBSERVED).
- The 383 mixed fillers of loot.filter-reveal had no positions, so the tabs stayed empty and nothing was ever missed. `pre.vault_records.tab_fill` stores copies of one real 1 by 1 item, one per cell.
- Reads at fixed wall seconds missed on a fast host (the hero can die or finish early). `trigger.api` calls take `until`, `until_equals`, `within_s` and wait for the reveal.
- vault.tabs-move: the calls named no footprint; the real handler answers 400 `footprint` unless w by h is the game's size (caps 2 by 2, armor 2 by 3). Added to the calls: GREEN 4 of 4 on the Mac lab (graduated build).
- Counts that a field start cannot hold exactly (3 recorded, 9 cells) became floors.

## Other rows
The rest of `vaulttabs.json` (loot.copy-and-sell, loot.filter-reveal-andariel, vault.tabs-move, vault.tabs-affinity, vault.gemtab-cap, vault.shop-buy, vault.shop-reserve, cube.gems-from-tab) and the graduation verdict are in docs/probes/vault-tabs-graduation-result-2026-12-05.md (card vaultgrad).
