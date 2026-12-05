# loot.vaultTabs graduation: result (card vaultgrad, 2026-12-05)

Tags V (run or command), S (source), U (unverified). Run table and method: docs/probes/vault-tabs-graduation-runs-2026-12-05.md. The `#-1` seeding fix: docs/probes/vault-verbs-itemfull-2026-12-05.md.

## Verdict
The enable criteria of the dark-launch row are met (V):
- `go test` of the vault family green (internal/vault, vaulttabs, vaultplace, vaultkeep, loot, watch, env, d2dctl, scenario, d2scenario, gclock, cmd/d2bot) and the whole repo (`go vet ./...`, `go test -short`) on the worker host.
- Scenarios `vault.tabs-place`, `vault.tabs-nowhere` and `loot.filter-reveal`: GREEN 12 of 12 on the Mac lab (Paladin and Sorceress, seeds 11 and 3), on the build with the knob and again on the graduated build, writes after start 0, `d2bot ops vault check` logic over the vault after each run: 0 findings. `vault.tabs-move` 4 of 4.
- No hard invariant breach in the 2 h windows on both sandboxes (docs/probes/vaultflip-2026-11-29.md, 0 findings at every check).
So the knob graduates: code default on, knob and field deleted, `retired_loot_vaultTabs.go`, row `default-on`, docs/knobs.md regenerated.

## What the graduation changes (S, V)
- The vault always works in tabs for a hero's own play. A measured run (`D2BOT_RUN` set) keeps the item-count store as before (`tabsEnabled` in cmd/d2bot/vaultkeep.go); this is unchanged behaviour, only the knob is gone.
- A tuning file or config that still names `loot.vaultTabs` loads (retired key, ignored).
- A player's existing item-count vault becomes the "Old vault" shelf on first read (docs/vault.md, Tabs; `TestOldLogBecomesTheShelf`); downgrading to 0.1.4 is safe (docs/probes/vault-tabs-graduation-2026-12-05.md section 5).
- Class and build: the vault is per hero and reads no class table, so nothing here is class specific; the scenarios ran on a Paladin and a Sorceress.

## The other rows of vaulttabs.json (Paladin 11, one run each, Mac lab, CHEATED setup; these are not graduation criteria)
| row | result | why |
|---|---|---|
| vault.tabs-move | GREEN 4 of 4 | fixed: the calls name the footprint (done in card vaultscfix) |
| loot.copy-and-sell | RED | 22 live records (the field start records more than the 10 seeded); no `kept` line: the Keep order is posted at 600 s wall and the Mac plays the 20 minutes in about a minute; shelf 10, not 9. Needs the order at a state, not a clock (`until` is GET only) |
| vault.tabs-affinity | RED | `tabs.tabs.1.used` 6, wanted 2: the row assumes two tabs with an affinity bought before the start and no seed for that exists (its notes say so) |
| vault.gemtab-cap | BLOCKED | seeding 30 identical chipped sapphires: the seed store refuses identical bytes (it runs with tabs off); needs the seeder to open the store in tabs for `n` copies of a plain item, and a bought gem tab |
| cube.gems-from-tab | BLOCKED | same seeding refusal (3 identical gcb) |
| loot.filter-reveal-andariel | BLOCKED | the second read never came: there is no lab verb that feeds the unlock engine an Andariel kill (the row's own note) |
| vault.shop-buy, vault.shop-reserve | NOT RUN | unmeasured real-time rows (`--vault-pay`): the run of shop-buy was still playing at 18 minutes when I cancelled it to keep my slot free; U |
They stay `pending` in the file with their reasons; none of them blocks the graduation (the shop, the affinity and the gem tab are covered by unit tests in internal/vaultkeep, internal/vaultplace and internal/watch; the cube desk by internal/vaultcube).

## For the owner
- Release note: with this change the item-count vault turns into the Old vault shelf and the tabs are the vault; the player moves records into tabs by drag. Downgrade is safe.
- Not done: no live look at the page by anyone but the owner's sandbox (U, ADR 0031 synthetic proof).
