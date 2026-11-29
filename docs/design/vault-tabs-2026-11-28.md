# Vault tabs: physical grid space, a gold tab shop, affinity, currency tabs and the main-tab filter (loot/vault spec v2)

> status: DESIGN, 2026-11-28 (card lootspec2, TASK-1186). Nothing here is built. Docs only; no game ran; no Go changed. This is v2 of the vault half of `docs/design/loot-vault-player-agency-2026-11-28.md` (v1, card lootspec): it REPLACES the item-count vault, the count-at-capacity reveal and the stand-alone filter grid of v1. The bot-side half of v1 (the bot's own pack, the wealth band, the UI cube) stands and is only cross-referenced here; v1 carries a banner and per-section notes saying what is superseded. Source of the direction: the user's decisions of 2026-11-28 evening, quoted below as B1 to B6 (the six numbered decisions of the lootspec2 brief). Tags: V = read in this repo today (file named), S = secondary (another doc, a web page, inference from code not re-read), U = unverified or a proposal number. Every number in a table headed "placeholder" is U and belongs to the user. The private fork was NOT re-read for this revision: every fork fact is S through v1 or through `docs/research/d2d-item-generator-gaps-2026-11-28.md`. Author: agent lootspec2 (Claude).

## 0. Summary

- The vault becomes a set of TABS. A tab is a grid of cells; an item occupies its real footprint (width by height from the game's item table, read at runtime). Capacity is cells and shape, no longer an item count (B1).
- The bot auto-places every recorded drop; the player may rearrange freely. One placement chain decides where a drop goes: affinity tabs in the player's tab order, then the main tab behind its filter, then (recommended, question 1) the player's plain tabs. If nothing takes it the drop is lost and counted: the missed event (B2).
- Tabs, affinity upgrades and currency tabs are bought with the hero's stash gold: the gold sink (B1, B2, B3).
- Gems and runes stack up to 5 per cell in a grid tab (a vault rule, not the game's). A currency tab has one named slot per kind and a per-type cap that a gold upgrade raises (B3).
- The shop, affinity and the filter are hidden until the first drop that has nowhere to go, or the first Andariel kill. The reveal is an overlay on the gameplay window; the bot keeps playing (B4).
- Store design in one line: a record gains an optional position; a record WITHOUT a position is legal and lives on a remove-only shelf. That one rule gives the migration (old records are simply unplaced), the crash net (nothing is ever lost for want of a cell) and the rollback (an old binary ignores positions).
- Ten points need the user (section 17). None blocks the first wave.

## 1. The binding decisions (user, 2026-11-28; they win over v1)

| Id | Decision (short) |
|---|---|
| B1 | Stash tabs in the Path of Exile manner: items drawn as in the game's stash, taking physical grid space; more tabs are bought with gold; the bot auto-places, the player may rearrange. |
| B2 | Affinity: a tab is upgraded with gold to take only certain items (by rarity, by item type, by type plus rarity). Affinity tabs claim first, in the player's tab order. The main tab hosts the filter, which screens what no tab claimed (item type, name, rarity, plus gem type and grade; no affix fields, no "can't use" fields, no hints from vault contents; names match the ground label or base type only) and has one ON/OFF toggle. A full tab falls through to the next match, then the main tab. Nothing can take it: lost (the missed event). A full tab never sells on its own (`loot.vaultAutoTrim` stays 0). No ignore tab. No "N would not have been recorded" count. |
| B3 | Currency tabs (gems, runes, other) are unlocked with gold. Gems and runes stack up to 5 per cell in v1. A per-type cap per currency tab, whatever the grade, forces combining in the cube; the cap follows the tab's gold upgrade tier and is generous early (gems drop before the hero owns the cube). Runes likewise. |
| B4 | Reveal: shop, affinity and filter appear together the first time an item has nowhere to go; a dashboard overlay over the gameplay window, not in the game; the bot keeps running; stub text now, the bounce animation later; the explanation stays findable (`[?]` and the unlocks list). Second trigger: first Andariel kill. Every trigger is one sentence by word of mouth. |
| B5 | Still standing from v1 and its answers: the bot works from its own pack and keeps nothing but player-added and quest items; appetite is a band on wealth (stash gold minus upcoming costs), shown as a status line only; the vault may hold copies of what the bot sold; `ground take` stays in the plan, unused; the Loot Rules sheet is operator-only; random cube recipes answer "The cube cannot do this one yet" until the fork's item generator matches game.exe (fork cards G0a to G6, `docs/research/d2d-item-generator-gaps-2026-11-28.md`); the UI cube reveals when the hero gains the Horadric Cube; `bot.cubeJobs` is retired; synthetic proof first (ADR 0031); 2 h flip windows, never 24 h waits. |
| B6 | Vanilla correctness is the baseline; the endgame is deliberate progression beyond vanilla through meta unlocks. A META provenance tag, distinct from CHEATED, marks results beyond vanilla (section 15). |

## 2. Goals and non-goals

Goals
1. Storage is physical and visible: the player sees why something does not fit.
2. Gold has a lasting use: tabs, affinity tiers, currency tabs and their caps.
3. Sorting is something the player buys and arranges (tab order, affinity), not something the product does for free.
4. The filter is one small thing in one place (the main tab) and can be switched off whole.
5. No drop and no player item is ever lost by a crash, a rollback or a full tab that a player action runs into. Only DROPS can be lost, and only by "nowhere to go".
6. Every piece is provable without a person looking (section 13).

Non-goals (v2)
- Affix, item level, socket, ethereal, usability or true-name filter fields; hints computed from vault contents (B2). The field allowlist of v1 section 4 keeps the door for a meta unlock.
- Automatic selling, trimming or discarding of anything in a tab (B2). The `loot.vaultAutoTrim` 1 path is NOT ported to tabs: with tabs on, the store ignores it. U: whether to retire that knob; coordinator's call.
- Item rotation, a swap on drop, stack depth above 5, tab row upgrades, a quad tab, tab folders, per-tab colours, shared (account) tabs. Later levers; the schema leaves room.
- Supplies in the vault: potions, scrolls, keys, ammunition and tomes are never recorded (v1 default, unchanged). Gold never.
- Game.exe (Wine) backend and measured runs: no vault at all, as today (V `docs/vault.md`, `D2BOT_RUN` forces it off).

## 3. What exists today (the facts this builds on)

| Fact | Tag |
|---|---|
| The vault is per hero: `<root>/<hero>/vault/` with `log.jsonl` (append-only truth, fsync per event), `index.json` (a cache, rebuilt by replay) and `archive.jsonl`. | V `docs/vault.md` "Layout" |
| Capacity is an item count read through `Options.Capacity`; steps are bought with ETHER (`data/vault/capacity.json`: base 400, max 2400, placeholder numbers). | V that file, `docs/vault.md` "Wallet" |
| Identical bytes collapse: while a record with the same bytes is live, `Add` answers `ErrDuplicate`. A re-record after the first finished gets `v-<hash16>~<generation>`. | V `docs/vault.md` "Identity and dedupe" |
| A complete line the binary does not understand is skipped and counted as an anomaly; that is how an older binary reads the `hold` and `release` events. | V `docs/vault.md` (card vault2), `internal/vault/store.go` (`unknown event`) |
| A full vault records nothing new and removes nothing; the drop is counted by a `miss` event. | V `docs/vault.md` "Decision 2026-11-21" |
| Item footprints are already read from the game's item table at runtime (`data.Item.Width`, `Height`); container grids (stash, cube) from the game's layout table. | V `internal/data/items.go`, `internal/data/layout.go` |
| The inventory page already draws a footprint grid with drag (`inventory-canvas.js`, `inventory-drag.js`). The vault page draws SLOTS, not footprints. | V files exist in `internal/watch/web`; `docs/vault.md` "Cells are slots, not footprints" |
| Gold moves by player order through two fork verbs: `debug paygold` (stash pays) and `debug creditgold` (stash is credited), each ledgered first, idempotent by order id, refused in a measured run. The stash holds at most 2,500,000. | V `docs/vault.md`, `docs/adr/0029-vault-gold-payment.md` |
| A compare-and-set reservation (`Store.Reserve`, events `hold` and `release`) protects records during a sale. | V `docs/vault.md` (card vault2) |
| Keep, Equip, Carry, Sell and Reveal recover from a crash by asking the hero for its items and comparing BYTES; Keep counts copies against kept records of the same bytes. | V `docs/vault.md` "Keep", v1 section 2 |
| The unlock ladder has triggers with alternatives (`alt`), the kind `seen` and boss kills. | V `internal/unlock/ladder.go`, `engine.go`, `data/unlocks/ladder.json` |
| The gameplay window of the dashboard is the video panel. One transient overlay is open at a time (`overlay.js`). | V `internal/watch/web/panels/video/panel.js`, `docs/ui-overlays.md` |
| Path of Exile: a basic tab is 12 by 12 cells, a new account has four; an affinity routes an item class to a tab; a currency tab has a designated slot per kind with a deep stack. Last Epoch: tabs are bought with gold, the price rising by a fixed step per tab. | S web, section "Sources" |

## 4. The tab model

### 4.1 Kinds of tab

| Kind | How many | Shape | Takes |
|---|---|---|---|
| main | exactly one, cannot be sold or closed | grid | whatever no affinity tab claimed and the filter lets in |
| plain | the free starters, then bought | grid | what the player drags in; recommended: also the main tab's overflow (question 1) |
| affinity | a plain tab with an affinity tier bought | grid | drops that match its affinity, before the main tab |
| gems, runes, other | at most one each, bought | named slots | only its kinds; a per-type cap |
| shelf ("Old vault") | exactly one, shown only while it holds something | list, remove-only | nothing new by drag or by drop: only records without a position (section 6) |

### 4.2 Geometry (placeholder)

| Value | Proposal | Why | Tag |
|---|---|---|---|
| tab grid | 8 columns by 12 rows (96 cells) | 8 columns is the widest grid whose 1-cell items are still a 44 px target at 360 px width, the fit rule of the vault page (V rule: `docs/vault.md` "targets are at least 44 px"); 12 rows fit a window without scrolling | U |
| free tabs at the start | the main tab plus 3 plain tabs | Path of Exile precedent (S); with section 11's rate this is about one to one and a half hours of early play to the first "nowhere to go" | U |
| item footprint | the game's width and height for the item's base code | read at runtime (V `internal/data/items.go`); stored in the log line at placement so a replay needs no game tables | decision |
| rotation | none | the game has none | S |
| stack depth | 5 units per cell, gems and runes only | B3 | decision (user) |

Geometry, prices, tiers, caps and the stackable type list live in ONE new data file, `data/vault/tabs.json` (our product data; item sizes and type membership are NOT in it, they come from the game tables at runtime through the type tree, `data.DB.IsA`, V). `data/vault/capacity.json` stops being read when tabs are on (question 5).

### 4.3 Units, stacks and identity

- Every drop is its own record again: with tabs on, `ErrDuplicate` is gone. A second item with the same bytes gets the next generation id (`v-<hash16>~<n>`, the scheme that already exists for re-records, V). This supersedes v1 section 3.3 (one record with a count and `inc`/`dec`).
- A STACK is a placement fact, not a record: one cell may hold up to 5 records when all have the same content hash and their base code's type is in the stackable list. Each unit keeps its own id and its own state machine, so Keep, Sell, hold and every recovery work on a unit exactly as they do on a record today. This is the reason for unit records: no flow has to learn "one of five".
- Two identical swords are two records in two places. Only gems and runes stack (B3).
- Cost: more records (a full gem and rune tab is several hundred units). The store was measured at 10,000 and 50,000 records (V `docs/vault.md` "Measured"), so this is not a concern.

### 4.4 Schema

Log (`log.jsonl`), additions only; old lines replay unchanged:

```
{"seq":n,"ev":"add","id":"v-..","item":{...},"at":{"tab":"t1","x":0,"y":3,"w":2,"h":3}}     grid tab
{"seq":n,"ev":"add","id":"v-..","item":{...},"at":{"tab":"gems","slot":"<base code>"}}      currency tab
{"seq":n,"ev":"add","id":"v-..","item":{...}}                                               no position: shelf
{"seq":n,"ev":"move","moves":[{"id":"v-..","at":{...}}, ...]}                               one line, all or none
{"seq":n,"ev":"tab","tab":{"id":"t5","kind":"plain","name":"","order":4,"aff":null,"afftier":0,"captier":0},"reason":"order <id>"}
{"seq":n,"ev":"tabs","order":["t2","t3","gems","main","t5"]}                                player reorder
{"seq":n,"ev":"miss","item":{...},"reason":"nowhere"}                                       as today plus the reason
```

- `at` absent means UNPLACED. `w` and `h` are stored so that occupancy can be rebuilt without the game tables (`d2bot ops vault check` replays without a socket, V `docs/vault.md`).
- Final states (kept, sold, discarded, trimmed) hold no cell: the cell is freed by the same event that ends the record, derived on replay. Live states (recorded, keepq, sellq) and held records keep their cell, so a failed Keep or a released sale is back exactly where it was with nothing to re-place.
- Replay rule for a bad position (outside the grid, overlapping an earlier record, a stack over depth or of mixed content, an unknown tab): the LATER record becomes unplaced and an anomaly is counted. Deterministic, loses nothing.
- Affinity object: `{"v":1,"cells":{"<row id>":["plain","magic","rare","set","unique"]}}`, the same row ids and rarity words as the filter grid (section 8). The tier limits the shape (section 9).
- `index.json` gains the tab list and per-tab occupancy. It stays a cache.
- Not in the log: prices and geometry (data file), the filter (the hero's rule file, v1 section 4), shop orders in flight (a journal file, section 9.3).
- Export/import (`Store.Export`, V): version 2 adds tabs and positions; importing places through the chain without the filter, else unplaced.
- Pins stay a flag. The pin cap (a percent of the count capacity, V) has no meaning without auto-trim; U: drop it when tabs are on.

### 4.5 What an older binary sees (rollback)

`add` with an extra `at` field: U whether the decoder ignores unknown fields (the card checks; no `DisallowUnknownFields` appears in `internal/vault`, V grep). `move`, `tab`, `tabs`: skipped as anomalies (V behaviour). So an old binary sees every live record, counts them against the old capacity and writes plain `add` lines, which the new binary reads as unplaced. Nothing is corrupted in either direction. One difference to say in the card: an old binary still refuses identical bytes, so it sees a 5-stack of gems as 5 records but will not add a sixth identical one.

## 5. Placement and the overflow chain

### 5.1 The chain for a DROP

Input: the ground item as `ground full` reports it without walking (real quality, base code, label; S v1 section 5.1), and the tabs in the player's order.

1. CLAIMERS: every tab whose affinity matches the item, plus a currency tab of its kind, in the player's tab order. Try each: a currency tab takes it unless the type cap is reached; a grid tab takes it if a stack can be joined or a free rectangle exists. The first that can, places it. An item taken by a claimer never meets the filter.
2. THE MAIN TAB DOOR: the filter. OFF (the state before the reveal and the default after it): pass. ON and the item is unticked or on the Never list: the item is IGNORED: not walked to, not recorded, not counted as missed. This holds for an unclaimed item and equally for the spill of a full claimer (question 8).
3. MAIN, then POOL: the main tab, then, if question 1 is answered yes, each plain tab in the player's order.
4. NOWHERE: a `miss` event with reason `nowhere`, one per floor unit, the unit is not walked to (today's full-vault behaviour, V). The first one ever fires the reveal (section 10).

The whole chain is evaluated as a dry run BEFORE the bot walks, so an item nothing will take costs no steps. The result is then committed after the peek with the same compare-and-set version the reservation uses (V `Store.Reserve` pattern); a lost race re-runs the chain once.

Inside one grid tab: join the first stack (reading order: rows top to bottom, cells left to right) of the same content with fewer than 5 units; else the first free rectangle of the item's size in the same reading order. No rotation, no shuffling of other items: the bot never moves what is already placed (the player's arrangement is the player's).

### 5.2 The chain for a PLAYER action

Items that enter by the player's own action (the piece that comes off on Equip, a cube result, an import, a Carry or Keep that is taken back) are never filtered and never lost: claimers, main, plain tabs, then ANY grid tab with room, then the shelf (unplaced). A full vault therefore refuses nothing after the fact; the existing pre-check refusal `room` (V `docs/vault.md` Equip v2) stays as the polite path, and the shelf is the net under it.

### 5.3 Examples

Tabs in the player's order: `Rares` (affinity: rare, any type), `Gloves` (affinity: gloves in rare, set, unique), `Gems` (currency), `Main`, `Spare` (plain). Filter ON with "Boots, magic" unticked and "Sapphire, chipped" unticked.

| # | Drop | What happens |
|---|---|---|
| 1 | rare gloves | `Rares` is first in order and matches: placed there. To send gloves to `Gloves` the player drags that tab in front. |
| 2 | rare gloves, `Rares` has no 2 by 2 hole | falls through to `Gloves` (next match); if that is full too, to the main tab door, then `Main`, then `Spare`; if none has a 2 by 2 hole: missed, reason `nowhere` |
| 3 | magic boots | no claimer; the filter says no: ignored, not walked to, no count |
| 4 | chipped sapphire, sapphire cap not reached | `Gems`, slot of that gem |
| 5 | chipped sapphire, sapphire cap reached | no other claimer; main tab door: unticked, so ignored. Had it been ticked: `Main`, joining a stack of chipped sapphires there if one has room, else a free cell |
| 6 | a 2 by 3 armor, `Main` has 5 free cells scattered, `Spare` full | missed, reason `nowhere`, although cells are free. The message names the shape ("no room for a 2 by 3 item"), never a percentage |
| 7 | filter OFF, magic boots | `Main` (or `Spare`) |
| 8 | the helm that came off on Equip, everything full | the shelf; the page shows "1 item on the shelf: make room and drag it in" |

### 5.4 What the player may do

Drag an item to any free place of any grid tab, whatever that tab's affinity (affinity routes drops, it does not police the player; S Path of Exile). Drop onto a stack of the same content to join it. Drag onto a tab label to send it there (first fit). A long press or shift-drag takes one unit off a stack. Currency tabs accept only their kinds and enforce the cap on a drag too. The shelf gives, never takes. No swap in v2: the target must be free. Every move is one `move` line with the store version it was planned against; a stale version is refused and the page redraws (the recorder may have placed something in between).

## 6. Migration: existing records and the shelf

There is no data migration. On the first start with tabs on, the old log replays as it is: every existing live record has no `at`, so it is unplaced and shows on the shelf, a remove-only list titled "Old vault" that IS today's vault page (search, chips, Select, Sell, Reveal, Keep, Equip all work on it, V they exist). The tabs start empty. The player drags what matters into tabs and sells the rest; when the shelf is empty it disappears. Path of Exile handles a league migration the same way (remove-only tabs, S).

Why not "pack the old records into tab 1" (the brief's wording): a 96-cell tab holds a few dozen items and today's vaults hold hundreds, so most could not fit; packing the main tab full would also make the very first new drop a miss on the day of the release. The shelf keeps every record, every pin, every queued order and every id unchanged. Question 4 asks the user to confirm.

- Records in a queue or in flight at the switch: untouched (state and flags are independent of position).
- `ErrOverCapacity` and the count meter do not exist with tabs on; the shelf is not capacity.
- ETHER capacity steps already bought: question 5 (recommended: refund through the existing refund path, V `docs/ether.md` `Downgrade`, and keep ETHER for meta unlocks such as stack depth and finer filter fields).
- Back to tabs off: positions are ignored, the count capacity applies again (section 4.5).

## 7. Twin safety and crash recovery (the twinsafe card)

v1 section 3.4 stands: invariant P1 (every pack item that is the player's carries the keep mark; an unmarked pack item is the bot's twin and is subtracted before any byte compare) and the rule of doubt (resolve toward the player having the item). What tabs add:

| Topic | Rule | Why it is safe |
|---|---|---|
| Position and bytes | A position is vault-side only. It is not in the item bytes, the hash, the create key (`vk-<record id>`) or any compare. | No recovery can be confused by a move. |
| Identical units | Recoveries count by content: marked copies of content H on the hero, against records of H the vault already counts as kept or created. Units of a stack are interchangeable, so when several units of H are in flight the recovery completes as many as the count explains and retries the rest; it never asks which one. | This is today's Keep rule (V `docs/vault.md` "is there more of this item in the hero than kept records of the same bytes") with the units made explicit by unit records. |
| The bot's own gems | A gem the bot carries to sell is unmarked, so it never satisfies a Keep of a vault gem with the same bytes. | P1. Gems are exactly where identical bytes are the normal case, so twinsafe must land before currency tabs and before the bot may hold twins. |
| A cell during a flow | Queued, in-flight and held records keep their cell. `kept`, `sold`, `soldnow`, `discard` free it in the same log line. A retry or a release leaves the record where it was. | Nothing is re-placed in a recovery, so a recovery cannot fail for want of room. |
| An arriving item | Equip's removed piece, a cube result, a taken-back item: section 5.2, with the shelf as the last step. The order file keeps the bytes until the record exists (V Equip v2). | "No room" can delay, never lose. |
| Crash in a move | One line per move batch; a torn last line is cut on open (V). | All or none. |
| Crash in a purchase | Section 9.3: journal, then the idempotent pay verb, then the `tab` line. | The pattern of the gold reveal and the instant sale (V). |
| `d2bot ops vault check` | New findings: `overlap`, `outside`, `stack` (depth or mixed content), `unknown-tab`, `orphan-shop-order`. The `duplicate` finding is narrowed as v1 3.4 says. | Read-only dry run, as today. |

Reveal changes a record's bytes in place (V). An identified item is never stackable and gems are never revealed, so a stack cannot change content under its units.

## 8. The filter on the main tab

v1 sections 5.1 to 5.3 stand for the fields and the data model (grid of item type by rarity, the Always and Never name lists, names match the ground label, real quality read without walking, unknown quality always passes). Changed in v2:

| Point | v2 |
|---|---|
| Where | A panel of the MAIN tab (a funnel button on its tab label and in its header). It screens the main tab's door only (section 5.1 step 2). |
| ON/OFF | One toggle for the whole filter. OFF keeps the ticks and lists and lets everything pass. The state before the reveal is OFF. After the reveal it is still OFF until the player turns it on. |
| Gems | The Gems row opens into a small grid: gem type by grade, one tick each (both read from the item type tree at runtime; S the tree carries a parent per grade and per type; U exact codes, the card verifies with the tables on the worker host). "No chipped anything" is one column title. |
| Runes | One tick for the row plus the name lists ("El Rune"). U: whether a per-rune list is wanted later. |
| The count line | Removed (user). The editor shows no number computed from vault contents. |
| Name completion | Free text only. v1's completion "from names the vault has held" is dropped with the count line: both read vault contents. |
| Ignore tab | None. A filtered item is not recorded anywhere. |
| Effect on the bot | The filter and affinity decide the VAULT only; what the bot picks up for itself is the Porter preset and the wealth band (v1 sections 3.5, 6). A drop nobody wants (no claimer, filtered, bot Sated) is not walked to: that is the farming speed a strict filter buys. |
| Later | The server-held field allowlist (v1 section 4) is where a meta unlock adds finer fields or true-name matching. Nothing of it is shown. |

Compiled rule order, fixed and invisible: Always names, Never names, unticked cells, default record. The toggle is a flag beside the compiled rules; OFF skips the scope.

## 9. The shop: tabs, affinity tiers, currency tabs

### 9.1 What gold buys (placeholder prices; the user owns every number)

| Purchase | Effect | Price, gold | Tag |
|---|---|---|---|
| plain tab number k (k = 1 for the first bought) | one more 8 by 12 grid tab | 1,500 x 1.6^(k-1), rounded: 1,500 / 2,400 / 3,800 / 6,100 / 9,800 / 15,700 / 25,000 / 40,000 / 64,000 / 103,000 / 165,000 / 264,000 / 422,000 / 676,000 / 1,080,000 / 1,730,000; at most 16 | U |
| affinity tier A on one tab: by rarity | whole rarity columns | 5,000 | U |
| tier B: by item type | whole type rows (replaces A's shape limit: rows or columns) | 15,000 more | U |
| tier C: type plus rarity | any cells of the grid ("rare gloves") | 40,000 more | U |
| gem tab | slots for every gem kind; cap tier 1 | 5,000 | U |
| rune tab | slots for every rune; cap tier 1 | 15,000 | U |
| other-currency tab | not in the first build; its item list is U (question 3) | - | U |
| gem cap tier 2, 3 | cap per gem type 30 -> 60 -> 120 units | 20,000 / 100,000 | U |
| rune cap tier 2, 3 | cap per rune 15 -> 30 -> 60 units | 40,000 / 200,000 | U |

Constraints on the curve (not placeholders): a price can never exceed what the stash can hold (2,500,000, V); S: the game's stash gold limit is lower at low character levels, so the first tabs must cost little enough for an Act 1 hero (U exact limits, the card reads them from the engine). Geometric growth because income grows by orders of magnitude from Normal to Hell (S); Last Epoch uses a linear step (S) and had to cut it once.

Changing a tab's affinity within the tier it owns is free and unlimited (S Path of Exile). Several tabs may claim the same class; order decides (B2). Nothing is refundable in v2 (a refund would make tabs a bank). Tabs are per hero and paid from that hero's stash (question 7).

### 9.2 Currency tabs

- Shape: one named slot per kind (each gem kind, each rune), drawn in the fixed order of the game's own tables, each slot showing a picture and a count. No grid, no footprints: this is the Path of Exile currency tab (S). Recommended reading of B3 (question 3): the stack depth of 5 is the rule for GRID tabs; inside a currency tab the limit is the per-type cap.
- Cap: units per gem TYPE across all grades ("30 sapphires, whatever their grade"); per rune for runes. Three chipped combined into one flawed free two units: that is the pressure B3 asks for. Tier 1 is deliberately roomy (U numbers) because a hero finds gems long before the cube.
- Over the cap: the unit falls through the chain (section 5.1): next claimer, then the main tab door.
- Before a currency tab is bought, gems and runes are ordinary 1-cell items that stack to 5 in the grid tabs.
- Buying the tab does not move anything: the player drags existing gems in, or presses "Gather" on the tab (one `move` batch, as far as the caps allow). U: whether Gather is in the first build.

### 9.3 A purchase (order flow)

`POST /api/vault/shop {buy, tab?, orderId, confirm}` on the answer listener. (1) Refusals: tabs off, measured run, no pay capability (`vault.paygold`, V), unknown item, already owned, stash short ("costs 6,100 gold, the stash holds 4,300"). (2) A price at or over `loot.vaultRevealGoldConfirm` (V knob, 2000) needs the second tap; U: one shared confirm knob or its own. (3) Journal `shop.json` (order id, what, price, state `queued`), fsynced. (4) ONE `debug paygold <price> <orderid>`, ledger line first, reason `player vault shop order <id>`. (5) On success the `tab` line is logged (it carries the order id) and the journal ends `done`. A lost reply repeats the verb with the same id (the fork answers `already`, V); a restart after the payment and before the `tab` line finishes from the journal; a refusal ends `failed` with nothing bought.

This is ADR 0029's fifth write purpose (a player-paid vault cost on an explicit order) used for a new cost. The ADR text names only the reveal, so it needs one amending paragraph; proposed text in section 16, question 6. Agents do not write it.

## 10. Reveal and the overlay

- Trigger: the recorder emits `seen: vault_nowhere` at the first `miss` with reason `nowhere`. Alternative: the first Andariel kill (V both kinds exist). This REPLACES v1 section 5.5's "count reaches the limit" (the later decision of the same evening: the first item with nowhere to go).
- Word of mouth: "It unlocks the first time your vault has no room for a drop, or when you kill Andariel."
- What opens together: three ladder entries with the same trigger and alternative, `vaultshop`, `vaultaffinity`, `lootfilter`, group `ui`, teaser `???`. Three entries so that each has its own line in the unlocks list; one overlay presents them together. U: whether the reveal presentation can group entries; if not, one entry with three paragraphs and three `[?]` anchors.
- Before the reveal the page shows tabs, the shelf and drag. It shows no shop button, no affinity control, no funnel and no price.
- Presentation: a card drawn over the gameplay window (the video panel) of the dashboard. It is not in the game and the bot is not paused. It does not take focus and does not close a sheet the player has open: it is a layer of the panel, below the transient overlays of `overlay.js`, announced politely. It stays until acknowledged; if no dashboard was open, it is there at the next load (U: the ladder needs a "revealed, not yet acknowledged" state; the card checks `internal/unlock`).
- Stub text now (under 70 words): "No room. Your hero found something and your vault had nowhere to put it, so it stayed behind. You can now buy more tabs with gold, give a tab an affinity so it collects one kind of item, and set a filter on your main tab. A full tab never sells anything by itself." Button: "Show me" (opens the vault page with the shop open) and "Later". Andariel variant: first sentence pair replaced by "Andariel is dead. From here on you will want more room and more order."
- Later (not now): the animation of the item bouncing off the character. The overlay component takes an optional animation slot; nothing else changes.
- Findable afterwards (user rule for every revealed feature): `[?]` on the shop sheet, on the affinity editor and on the filter panel shows the same text; the three entries stay in the unlocks list.
- Already full on the release day: the shelf is not capacity and the tabs start empty, so no hero reveals by accident at the switch.
- The UI cube keeps its own reveal (v1 section 8.5): "The cube panel unlocks when your hero finds the Horadric Cube."

## 11. Pacing: the sell chore and the wealth band

`FILL TIME = free cells that drops can reach / (recorded drops per hour x mean footprint)`.

| Input | Value | Tag |
|---|---|---|
| ground items per hour, early Act 1 | about 206, of which about 130 are not gold | V measured once, `docs/design/loot-vault-2026-11-16.md` 2.3 (one hero, a short window) |
| of those, recordable (no supplies) | 60 to 90 per hour | U estimate |
| mean footprint of early junk | 3.5 to 4 cells | U estimate (weapons, armor and shields dominate) |
| cells per hour | 250 to 350 | U |
| start (4 tabs, 384 cells) | first "nowhere to go" after about 1.1 to 1.5 hours of early play | U |

- The first build prints an hourly line `vault fill: cells/h, recorded/h, missed/h (nowhere), ignored/h (filter), free cells, hours to full` and puts the same numbers in the status API, so the placeholders of sections 4.2 and 9.1 are tuned from sandbox logs, not from this table. The first pacing review happens after one sandbox day and may change data only.
- Levers, in order: the number of free tabs; the tab price curve; the grid size (changing it after release needs a rule for items that no longer fit: they go to the shelf).
- The chore: Select all by rarity, Reveal, Sell work per tab and on the list view (section 12); "Sell all" gains a scope `tab`. It is still only the player who sells (B2).
- The band (v1 section 6, unchanged): WEALTH = stash gold minus upcoming costs. A vault sale raises it (the bot turns Sated and travels light). A shop purchase lowers it (the bot turns Hungry and gathers to sell). So tabs are paid partly by the bot's hauling, and a player who spends keeps the bot hauling. Nothing explains this; it can be discovered. The shop does not hold back a reserve for the bot: a hero with an empty stash is the state every new hero starts in (S v1 section 6).
- The bot's own vendor sale has no pacing parameter, as in v1.
- Known and accepted (v1 section 13): the double dip (the bot sells the item, the player sells the vault copy) inflates gold. Tabs are the first sink designed against it; the fill line and the shop ledger make the size visible.

## 12. The dashboard, in words and ASCII

Desktop (900 px and wider):

```
+----------------------------------------------------------------------------------+
| < Back   Vault                    Loot: gathering to sell (o)        Gold 12,340 |
+----------------------------------------------------------------------------------+
| [Main 71/96 (Y)] [Spare] [Rares *] [Gloves *] [Gems] [+]      Old vault (212)    |
+-------------------------------------------+--------------------------------------+
|  . . # # . . . .    8 x 12 grid           |  Jagged Short Sword          [Pin]   |
|  . . # # . @ @ .    items drawn at their  |  Magic  -  unidentified              |
|  % % # # . @ @ .    footprint with the    |  found: Cold Plains                  |
|  % % . . 3 . . .    game's picture        |                                      |
|  % % . . . . . .    "3" = a stack count   |  [Keep] [Equip] [Reveal 80g] [Sell]  |
|  ...                                      |                                      |
+-------------------------------------------+--------------------------------------+
|  Search [        ]   View: (Grid) List    Select   Sell all in this tab          |
+----------------------------------------------------------------------------------+
```

- Tab bar: the player's order, drag a label to reorder (this order IS the claim order). `*` marks an affinity, `(Y)` the funnel on the main tab (lit when the filter is ON), `[+]` the shop. Before the reveal there is no `*`, no funnel and no `[+]`. Each label shows used over total cells; a full tab is marked in text, not by colour alone.
- Grid: reuse of the inventory page's footprint drawing and drag (V the files exist; U how much carries over). An item is a button with its full name as the label; arrows move between items; a keyboard move is "pick up, arrow, drop". Search dims what does not match and puts a match count on every tab label (S Path of Exile).
- List view: today's vault list over ALL tabs and the shelf, for bulk work (select by rarity, Reveal, Sell). It is also the fallback when something cannot be drawn.
- Old vault: a chip at the right of the tab bar while the shelf holds anything; it opens today's page as a remove-only list, each row with "Move to a tab".
- Tab menu (on its label): Rename, Affinity (after the reveal; opens the same grid widget as the filter, with rows or columns locked according to the tier, and the price of the next tier), Sell all in this tab.
- Shop sheet (`[+]`): the next plain tab with its price, the currency tabs, the upgrades of the open tab; each line a button with the price and the stash gold after; `[?]` at the top.
- Filter panel (funnel): v1's grid and lists, plus the ON/OFF switch as its first control and the gem sub-grid; no count line.
- Currency tab: rows of named slots with picture, count and, per type, "23 of 30".
- Cube panel (after its own reveal): the cube grid beside the open tab; a tap on an item or a slot sends one unit into the cube (section 12.1).
- Missed drops stay off the page (user decision 2026-11-21, V); the count is in the API for tests and in the fill line.
- Phone (360 px): the 8-column grid at full width (44 px cells), the tab bar scrolls sideways, a tap opens the item sheet from the bottom (as today), a long press picks an item up and the tab labels become drop targets; the shop, the filter and affinity are full sheets.

### 12.1 The UI cube's inputs

v1 section 8 stands (one read-only fork verb `cube make`, deterministic recipes only in the first version, journal, the honest refusal for random recipes). With tabs:
- Inputs come from any tab or slot: one unit per tap; a slot with three or more units of one kind offers "x3". Inputs are reserved with the existing hold (V) and keep their cells until Combine succeeds.
- Outputs enter by the player chain (section 5.2), evaluated AFTER the inputs' cells are counted as free. A gem or rune upgrade always fits (three leave, one arrives; the type cap can only fall). The general rule stays "Combine is refused when the outputs would not fit", with the shelf as the net if the store changed in between.
- The cube therefore is the way to get under a currency cap: that is the loop B3 intends.

## 13. Verification: synthetic first

Policy (user, 2026-11-28; ADR 0031): scripted API calls, scenarios, replays, headless-browser clicks and screenshots are proof. Nothing below waits for a person. Live observation after a deploy is monitoring.

| What | How | Kind |
|---|---|---|
| Placer invariants: no overlap, inside the grid, stacks at most 5 and of one content, caps hold, same input gives the same placement | property test with random items and tabs, plus the table of section 5.3 as cases; two classes' drop fixtures | unit |
| Chain order: claimers by player order, filter only at the main door, spill, nowhere | table tests; every example row of 5.3 is a named case | unit |
| Old log becomes the shelf: same live count, same ids, pins and queues intact; a new log read by the old replay loses nothing | `go test ./internal/vault` with a recorded sandbox log as fixture, both directions | replay |
| Bad positions resolve to unplaced, deterministically | fixture logs with overlap, outside, mixed stack | unit |
| Twins and identical units: Keep 2 of a 5-stack with an unmarked twin in the pack, process killed after every game call | the existing "dies after N calls" tests of `internal/vaultkeep` (V they exist) extended; Sorceress and Paladin | unit |
| Shop order: lost reply, restart after payment, refusal, double tap | against `d2dctl.PayFake` (V exists), fake clock | unit |
| Fill rate with real drops | replay of the recent-drops ring and recorded loot lines through the chain: cells per hour and time to the first `nowhere` | replay, feeds section 11 |
| Scenario `vault.tabs-place`: seeded drops land where the chain says; read back by `GET /api/vault` | Proving Ground, hidden lab slot (V vault seeding and assertions exist, `internal/scenario`) | scenario |
| Scenario `vault.tabs-nowhere`: tabs seeded full, one drop: `miss` with `nowhere`, the three ladder entries open; variant by an Andariel kill event | Proving Ground plus an API read of the unlock state | scenario |
| Scenario `vault.tabs-affinity` and `vault.gemtab-cap`: order decides between two matching tabs; the unit over the cap spills or is ignored as the filter says | Proving Ground | scenario |
| Scenario `vault.shop-buy`: stash gold set before the run start (setup write: CHEATED, mechanics only), buy a tab, the stash read-back falls by the price, the `tab` line exists, the ledger has the order | Proving Ground, unmeasured run like `vault.reveal-gold` (V pattern) | scenario |
| Scenario `cube.gems-from-tab`: three equal gems in the gem tab, Combine, one higher gem in its slot, the type count fell by two; bytes equal to the in-game transmute (v1 section 8.4) | Proving Ground | scenario, drill |
| Page | node tests on a stub DOM (V pattern `TestVaultLogicJS`); fit pages `vaulttabs-*` at the usual sizes down to 360 by 640 with must-fail defects (an item drawn over another, an item outside the grid, a cell under 44 px, an unnamed item button, a shop button before the reveal); pictures by `tools/uishots.sh --vt` on the worker host | headless browser |
| Clicks | a headless script with a screenshot after each step: drag an item to another tab, reorder two tabs, open the shop and buy, set an affinity, switch the filter on and untick a row, acknowledge the reveal overlay, move a shelf item into a tab | headless browser |
| Chore length | the same script clears a full tab by rarity; the budget is in clicks | headless browser |
| Overlay does not steal focus or close an open sheet | node test plus a click script with a sheet open when the event arrives | headless browser |

Only monitored, because no script can judge it: whether the reveal moment and the prices feel right. The user reports if they do not.

## 14. Cards

Sizes as in `docs/agents/rules-short.md`. Lane per `docs/process/fast-lane.md`: a vault store change, a currency mutation and a change to what is sold are on its ship-dark list. "dark" below means ONE new knob, `loot.vaultTabs`, for the whole tab model (store, wiring, API, page follow it), flipped on a sandbox with a 2 h window as soon as the scenarios are green, then graduated and deleted. A new dark knob needs the owner's word (question 9). This list replaces v1 section 11.

| # | Card | Content | Owns | Size | Lane | After |
|---|---|---|---|---|---|---|
| 1 | tabstore | positions, `move`, `tab`, `tabs`, unit records (no dedupe), occupancy index, unplaced rule, export v2, `vault check` findings | `internal/vault`, `cmd/d2bot` (ops vault check), `docs/vault.md` | L | dark | none |
| 2 | tabplace | the pure placer and both chains, affinity match, caps, dry run; `data/vault/tabs.json` and its loader | new `internal/vaultplace`, `data/vault/tabs.json` | M | on (unused until wired) | none |
| 3 | twinsafe | P1 keep mark, recoveries subtract unmarked pack items, counting by content for identical units | `internal/vaultkeep` (recovery files) | M | on | none |
| 4 | filterscope | scope `vault` as the main-tab door, toggle, gem sub-grid, field allowlist, `/api/lootfilter` GET/PUT (no preview count) | `internal/lootrules`, `internal/watch/lootfilterapi.go`, `docs/lootrules.md` | M | on | none |
| 5 | appetite | v1 card 4 unchanged (band, status light) | `internal/appetite` (new), `internal/town` (cost getters), `internal/watch/appetite.go` | M | on | none |
| 6 | forkcube | v1 card 5 unchanged (read-only verb `cube make`) | private fork (exclusive `fork-branch:<name>`, `d2d-lab-binary`), `internal/d2dctl` | M | on | none |
| 7 | tabwire | the recorder runs the chain: dry run before walking, `add` with position, `miss` reasons, `seen: vault_nowhere`, the `vault fill` line | `internal/loot`, `cmd/d2bot` (vault wiring) | M | dark | 1, 2, 4 |
| 8 | tabapi | `GET /api/vault` with tabs, positions, footprints and stacks; `POST /api/vault/move`, `/tabs`; player-chain adds for Equip and taken-back items | `internal/watch/vaultapi.go`, `internal/vaultkeep` (add paths) | M | dark | 1, 2 |
| 9 | tabui | tab bar, footprint grid, drag, stacks, shelf as the old page, list view over all tabs | `internal/watch/web/vault*` | L | dark (follows the API) | 8 |
| 10 | tabshop | shop order, journal, pay, `tab` line; affinity and cap tiers as purchases | `internal/vaultkeep/shop.go`, `internal/watch/vaultshopapi.go` | M | dark; needs the ADR 0029 paragraph first | 1 |
| 11 | shopui | shop sheet, affinity editor, currency tab view, Gather | `internal/watch/web/vault*` | M | dark | 9, 10 |
| 12 | filterui | filter panel on the main tab | `internal/watch/web/vault*` | M | on | 4, 9 |
| 13 | revealoverlay | three ladder entries, the overlay layer on the video panel with stub text, `[?]` texts, acknowledged state | `internal/watch/web/panels/video`, `data/unlocks/ladder.json`, `internal/unlock` | M | on | 7 |
| 14 | porterground | v1 card 6: two answers per unit, record then pickup | `internal/loot` | M | dark (v1) | 3, 5, 7 |
| 15 | porterpack | v1 card 7: Porter preset, one-time keep marks, knob retirement | `internal/lootrules`, `internal/town`, `internal/tidy`, `internal/env`, `docs/knobs.md` | L | dark (v1) | 14 |
| 16 | cubeback | v1 card 9 with tab inputs and chain outputs; `cubeOwned` | new `internal/vaultcube`, `internal/loot`, `internal/bot` | M | dark | 1, 2, 6 |
| 17 | cubeui | v1 card 10; reveal entry `uicube` | `internal/watch/web`, `data/unlocks/ladder.json` | M | on | 9, 16 |
| 18 | tabs-pg | scenarios and click scripts of section 13; the pacing note after one sandbox day | `tools/provingground/scenarios`, `internal/scenario`, `docs/probes` | M | on | 7 (grows) |
| 19 | tabs-docs | contract page (chains, unplaced rule, P1), banners on `docs/vault.md` and the 2026-11-16 design, META text into `docs/process/test-heroes.md`, ETHER capacity retirement per question 5 | `docs/contracts`, `docs`, `docs/process/test-heroes.md`, `internal/ether` if refunded | S | on | 9 |

- First wave, parallel, no shared files: 1, 2, 3, 4, 5, 6. Cards 4 and 5 both add a file under `internal/watch`; the files are named so they do not collide.
- One owner per wave for `internal/watch/web/vault*` (9, then 11 and 12 one after the other or as one agent) and for `data/unlocks/ladder.json` (13, later 17). `internal/loot` is 7 then 14, never together.
- The interface between 1 and 2 is fixed here so they can run in parallel: the store exposes `Tabs()`, `Occupancy(tab)`, `Place(id, at, ver)`, `Move(moves, ver)`; the placer is pure: `Plan(item, footprint, tabs, occupancy, filter) -> at | ignore | nowhere`.
- SMALLEST SLICE that is worth showing: cards 1, 2, 7, 8, 9. The vault is tabs with physical space, the bot places, the player rearranges, old items sit on the shelf, a drop with nowhere to go is missed. No shop, no affinity, no filter, no currency tab, no cube, no Porter. Second slice: 4, 10, 11, 12, 13 (the reveal and everything it opens). Third: currency tabs (inside 10 and 11) with 16 and 17. The Porter track (3, 5, 14, 15) is independent of the page and can run beside all of it.
- Card 15 is still the only one that changes what is sold; v1's warning stands (one-time keep marks first, canary first).

## 15. META provenance (text proposed for `docs/process/test-heroes.md`; that file is not edited by this card)

Proposed addition to section 3 "Provenance classes", after the item rule:

> **META tag (owner, 2026-11-28).** A result that vanilla Diablo II could not have produced, made by a d.idle meta unlock (an added cube recipe, changed cube odds, an item with extra ordinary stats, a later twist), is tagged `META` with the unlock's id. META is not CHEATED: no setup write made it, it is earned inside the product, and a hero that holds it stays in its provenance class (played stays played). The tag is sticky per hero: once a hero holds or has used a META result, its record lists `meta: [<unlock ids>]`.
> - Rule M1. A META hero or item is valid evidence for d.idle's own behaviour (progression, economy, UI, the unlock itself).
> - Rule M2. It is NEVER evidence about the original game: parity with game.exe, drop rates, cube odds, balance or any vanilla baseline. Parity probes, gates and the item-generator equality tests use heroes and items with an empty `meta` list.
> - Rule M3. The legit audit reports a META item as `meta`, not as `impossible`; an `impossible` finding without a matching unlock id is still an error (E5).
> - Rule M4. Every evidence line that cites a META hero says so: `hero: <kit> <provenance> META(<ids>), writes after start: N`.
> - Not META: vault conveniences that never change an item or the hero (tabs, stacks of 5, caps, the filter). The accepted gold double dip is covered by its own caution: gold and item counts of a vault-on hero are never evidence about the game's economy.

Where the tag lives: a vault record made by a meta unlock carries `prov: "meta:<id>"` (an additive field of `vault.Item`); the hero's state file carries the sticky list. v1 of this design produces no META result: the first producer will be a meta cube recipe, after the fork's generator matches game.exe (B5, B6).

## 16. Risks

| Rank | Risk | Answer |
|---|---|---|
| high | The store change corrupts or hides records of a live vault | positions are additive and optional; a bad position degrades to the shelf; replay fixtures in both directions; dark knob with a 2 h window; the log is append-only and the old binary still reads it |
| high | Identical gem units confuse a byte-compare recovery once the bot also carries gems | twinsafe (card 3) lands before 14 and before currency tabs; counting by content; the kill-after-N-calls tests with twins |
| high | Gold is paid and the tab is not there (or twice) | journal, idempotent order id, the `tab` line carries the order; `vault check` finding `orphan-shop-order`; the crash tests of card 10 |
| high | A bought plain tab that the bot never fills reads as "I paid and my vault is still full" | question 1, recommended: plain tabs take the main tab's overflow |
| medium | The start is too small or too large for the intended chore rhythm; the placeholders are guesses | the fill line from the first sandbox day; every number is data in one file |
| medium | An 8-column grid is narrow on a wide window; a wider grid breaks the 44 px rule on a phone | 8 by 12 is the proposal that satisfies both; the item card and list view use the spare width; question 2 |
| medium | "Nowhere to go" while cells are free (shape) reads as a bug | the message names the shape; a later "Tidy tab" button (one `move` batch) is the remedy, not automatic repacking |
| medium | The player sets a strict filter and a low gem cap and silently loses gems | intended ("player choice", B3); ignored and missed counts are in the fill line; the `[?]` text says a filtered item is not kept anywhere |
| medium | Affinity order is not obvious (first tab in order wins) | the tab bar order is the only order; the affinity help says "the leftmost matching tab gets it first" |
| medium | The shop drains the stash and the bot cannot pay its upkeep | it turns Hungry and gathers, the state a new hero starts in; the purse is untouched; no reserve by design (section 11) |
| medium | ADR 0029 does not name shop purchases | one amending paragraph, user approval (question 6); card 10 waits for it |
| low | Unit records make the log longer; rearranging adds lines; compaction is still not built (V `docs/vault.md` "Not done") | sizes measured to 50,000 records; note for the compaction card |
| low | Reveal overlay fires while the player is in another sheet | it is a layer of the video panel, takes no focus, waits for acknowledgement |
| low | The game tables change (a mod, another version) and footprints differ | `w`, `h` are stored at placement; a new overlap degrades to the shelf |

## 17. Open questions for the user

None blocks the first wave (cards 1 to 6). The default is what the cards assume until answered.

1. PLAIN TABS AND OVERFLOW. B2 names the chain "affinity tabs, then the main tab, then lost". Read literally, a bought tab without affinity is filled only by hand. Recommended default: plain tabs also catch what the main tab cannot fit (after the filter), in the player's order, so a bought tab always helps an unattended hero. It is one data flag.
2. SIZE AND START (placeholders): a tab of 8 by 12 cells; a new hero starts with the main tab and 3 plain tabs. Default: yes, tune after the first sandbox day.
3. CURRENCY TAB SHAPE: named slots with a count (Path of Exile), the cap counted in units per gem type and per rune and RAISED by gold tiers (30, 60, 120 gems per type; 15, 30, 60 per rune); the "5 per cell" rule applies to gems and runes lying in ordinary grid tabs. Default: yes. Also: the "other currency" tab is left out of the first build until its item list is decided. Default: yes.
4. EXISTING ITEMS go to a remove-only "Old vault" shelf and the tabs start empty, instead of being packed into tab 1 (they would not fit). Default: yes.
5. ETHER CAPACITY STEPS (base 400 and the six steps) lose their meaning. Default: refund any owned step in full, stop selling them, keep ETHER for meta unlocks (deeper stacks, finer filter fields).
6. ADR 0029: record that tab, affinity and currency purchases are player-ordered payments from the stash through the same verb and guard rails. Proposed paragraph: "Amended 2026-11-28 (user): the fifth write purpose also covers vault SHOP orders (a tab, an affinity tier, a currency tab or its cap tier): `POST /api/vault/shop`, one `debug paygold` per order, reason `player vault shop order <id>`; guard rails 1 to 7 unchanged; the price comes from `data/vault/tabs.json`, never from the page." Default: yes, the coordinator writes it.
7. TABS ARE PER HERO, paid from that hero's stash (the vault and the gold are per hero today). Default: per hero.
8. SPILL AND THE FILTER: an item a full affinity or currency tab could not take meets the filter at the main tab like any other item, and a filtered item is silent (not counted as missed). Default: yes.
9. One new dark knob `loot.vaultTabs` for the tab model, flipped with a 2 h window and deleted at graduation. Default: yes.
10. Left from v1 question 7: the cube panel is earned per hero. Default: per hero.

Smaller defaults taken without asking (say so if wrong): nothing bought in the shop is refundable; changing an affinity inside its tier is free; no swap on drop and no rotation; the pin cap goes away with tabs; name completion in the filter is dropped together with the count line; `loot.vaultAutoTrim` 1 does nothing with tabs on.

## 18. Dead ends and notes

- One record with a count for a stack (v1 section 3.3): rejected. Every flow would need "one of n" states; unit records keep the state machine as it is.
- Positions in a separate mutable layout file: rejected. Two files that must agree after a crash; the log line that creates a record also places it.
- Packing old records into the main tab: rejected (section 6).
- Auto-repacking a tab to make a drop fit: rejected. The arrangement is the player's; "Tidy tab" is a button for later.
- Reflowing a grid to the window width: impossible with fixed positions; hence one geometry for every screen.
- A per-type cap counted in cells inside a grid-shaped currency tab: workable but opaque (mixed grades waste cells); kept as the alternative of question 3.
- The filter screening affinity tabs too: rejected by B2 (affinity claims first).
- Reading the fork for item sizes: unnecessary, the bot already reads them from the game tables.

## Sources

- Repo (V, read 2026-11-28): `docs/design/loot-vault-player-agency-2026-11-28.md` (v1), `docs/vault.md`, `docs/lootrules.md`, `docs/ether.md`, `docs/adr/0029-vault-gold-payment.md`, `docs/process/fast-lane.md`, `docs/process/dark-launch.md`, `docs/process/test-heroes.md`, `docs/research/d2d-item-generator-gaps-2026-11-28.md`, `docs/ui-overlays.md`, `data/vault/capacity.json`, `data/unlocks/ladder.json`, `internal/vault/types.go`, `internal/vault/store.go`, `internal/data/items.go`, `internal/data/layout.go`, `internal/unlock/ladder.go`, `internal/unlock/engine.go`, the file list of `internal/watch/web`.
- Private fork: not read in this revision (S through v1 and the generator-gaps note). No game code or table is copied here.
- Web (S): Maxroll, "Stash Tabs Explained" (basic tab 12 by 12, four at the start, affinities route an item class to one tab, a tab may hold several): https://maxroll.gg/poe/getting-started/stash-tabs-explained ; poedb, Stash (currency tab: a designated slot per kind, deep stacks): https://poedb.tw/Stash ; Last Epoch forum, "Cost of Stash Tabs" and the 1.0.3 patch notes (tabs cost gold, the price rises by a fixed step per tab, the step was lowered): https://forum.lastepoch.com/t/cost-of-stash-tabs/58342 , https://forum.lastepoch.com/t/last-epoch-patch-1-0-3-patch-notes/68385 . The Path of Exile wiki refused automated reading; what happens there when an affinity tab is full was not confirmed (U).
