# loot.vaultTabs graduation status (card vaultstatus, 2026-12-05)

Owner question: does the current release still use the old vault? Read from code and the ledger; no scenario was run (reason in section 4). Tags: V verified by reading or a command, S secondary, U unverified.

## 1. What a player sees in 0.1.4
V: at tag `didle-v0.1.4` and on main the knob `loot.vaultTabs` (`internal/env/tuning_loot.go`) defaults to 0. The Vault page is the item-count vault: one list, a capacity meter, dedupe of identical drops, trim and the pin cap. No tabs, no grid, no shop, no tab filter, no cube desk. The tab model is fully built and merged but dark (cards tabstore 1204, tabplace 1205, tabwire 1211, tabapi 1210, tabui 1212, tabshop 1216/1219/1220, vaultclear 1328; all Done except 1328 in Verify).

What the tab vault adds with the knob on (docs/vault.md, Tabs): an 8 by 12 grid per tab with item footprints, a main tab plus plain, affinity and currency (gem, rune) tabs, unit records instead of dedupe (no count capacity), drag to move, the "Old vault" shelf for unplaced records, the tab shop paid with stash gold, the vault cube desk. Both sandboxes already run it (see 3).

## 2. Why the ledger check passes today
V: `data/darklaunch/loot.vaultTabs.json` has `status: enabled` (git word: on in the sandbox after a clean window, default still 0). `tools/darklaunch/check.py` flags only `dark` and `trial` rows past `review_by`; an `enabled` row carries `graduate_by` instead, here 2026-12-10. So the past `review_by` 2026-12-01 is not an error; the real date is 2026-12-10.

## 3. What is done
- V (docs/probes/vaultflip-2026-11-29.md): clean 2 h windows on both sandboxes with `--clear-vault` (old vault archived, not migrated): questy 20:03 to 22:03 EST and doofer 22:07 to 00:07 EST on 2026-11-29/30; 0 restarts, 0 ERROR or SAVE FAILED, `ops vault check` 0 findings at every check, 0 hard breaches. `loot.vaultTabs` stays 1 in both tuning files. Criterion "no hard invariant breach in the 2 h window and `ops vault check` clean" is MET.
- V (docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md section 3): `go test ./internal/vault ./internal/vaultplace ./internal/advisor` green (replay both directions, torn lines, occupancy). Criterion "go test green" MET. Lab runs with tabs on and real drops: `ops vault check` 0 findings, no hard invariant hit.
- V: all feature cards are merged; cards Done with synthetic proof (ADR 0031), the UI is NOT seen live by anyone but the owner's sandbox page (U).

## 4. What is open (blocks graduation as the row words it)
The row's criterion needs the scenarios `vault.tabs-place` and `vault.tabs-nowhere` GREEN. Neither is:
1. `vault.tabs-nowhere` does not exist as a scenario id (V: `grep` finds it only in the design doc, the notes of `loot.filter-reveal` and card 1337's evidence text).
2. All rows of `tools/provingground/scenarios/vaulttabs.json` are `pending` (never run in the record). The 12-03 scratch run (CHEATED setup, mechanics only) was RED on every row for scenario faults: exact counts (3 recorded, 9 cells) cannot hold in a field start; `missed.count` absent when nothing is missed; `vault.tabs-place` ground gem `gcb` lacks a `quality`. The knob's own assertions held (no spill into plain tabs, filler on the shelf, positions stored).
3. The scenarios need a d2d with the vault verbs. The `rebase-20261130` image line answers `item full` with a `#-1` unit that `d2dctl.ParseVaultLine` rejects (6 of 6 blocked at seeding; U which side is wrong). Only the older `qdbin/d2d-forkcaps-bd214085` ran them.
4. I could not run them here: `tools/labmac.sh` does not exist in this checkout (V: `ls tools`; only macdeploy, macsign, macsoak, which run on a Mac), and the Mac lab has no vault-verbs d2d recorded (U). Without item 2 and 3 fixed a run would only reproduce the REDs, so I did not spend lab slots. No graduation branch was built.

## 5. Migration safety (V, docs/vault.md Tabs)
- Old log read by the tab build: unchanged; every live record is unplaced and sits on the Old vault shelf with its id, pins and queues (`TestOldLogBecomesTheShelf`, committed v1 fixture).
- Tab log read by an older binary (rollback): safe, nothing is lost or corrupted. `TestNewLogReadByTheOldReader`: it ignores `at` and `unit`, skips `move`, `tab`, `tabs` as anomalies, and its dedupe collapses identical stacked units into one record (the other units stay in the log). What the old binary writes reads back as shelf records. Index snapshot is version 2 and each binary loads only its own version. Export v2 is refused by an older import (version check). U: one rollback path, an id clash, makes the newer binary skip an older binary's record (logged `idclash`).
- The 0.1.4 default-0 build reads a hero vault written with tabs on (positions ignored): V by the knob description and the old-reader test.
- The sandbox flips CLEARED the old vault (archived beside it), because the owner chose not to migrate. For real players graduating means the existing item-count vault turns into the shelf, "Old vault", on first read: no clear needed, but the player must move records into tabs by hand or by drag (S: design 4.4 import through the placer).

## 6. Exact steps to graduate (when 4.1 to 4.3 are green)
1. Branch `agent/vaultgrad`, card `vaultgrad`. In `internal/env/tuning_loot.go` set the default of `loot.vaultTabs` to 1 and delete the knob; replace every `Knob("loot.vaultTabs")` read (`grep -rn vaultTabs --include=*.go`) by the tabs-on path and delete the knob-off branches (the item-count capacity, dedupe and trim stay only where the shelf still needs them).
2. Add `internal/env/retired_loot_vaultTabs.go` with `func init() { retire("loot.vaultTabs") }` (docs/process/dark-launch.md) so old tuning files load.
3. Set the row `data/darklaunch/loot.vaultTabs.json` to `default-on`; regenerate docs/knobs.md with `tools/knobdump`; mirror card TASK-1268 closes.
4. Tests: `go test -p 1 ./internal/vault ./internal/vaulttabs ./internal/loot ./internal/env ./internal/gclock ./internal/watch`; scenario goldens that set `loot.vaultTabs` (vaulttabs.json) drop the knob; two-class tests (Paladin, Sorceress) already exist for the keeper and cube.
5. Release note: the item-count vault becomes the Old vault shelf; downgrading is safe (section 5).
