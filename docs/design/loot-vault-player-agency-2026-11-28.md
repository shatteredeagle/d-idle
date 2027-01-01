# Loot, vault and player agency: the bot's pack, the player's vault, the loot filter and the UI cube

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md; the bot rules live in docs/lootrules.md (U).

> status: DESIGN, 2026-11-28 (card lootspec, TASK-1171). Nothing here is built. Docs only; no game ran. It amends `docs/design/loot-vault-2026-11-16.md` (the vault design) and `docs/lootrules.md` section 5 (unlock design) where they disagree; those files are not edited by this card. Source of the direction: the user's brainstorm decisions of 2026-11-28 (eight numbered decisions in the brief, quoted as D1 to D8 below). Tags: V = read in this repo's code or the private fork's source today (file named), S = secondary (a doc, a web page, inference), U = unverified or a proposal number. Fork facts name files of the private fork, never hashes. Author: agent lootspec (Claude).

> status: REVISED TO v2 the same day (card lootspec2, TASK-1186) after the user's answers to section 14 and the vault restructure direction (stash tabs). The vault half is now specified in [vault-tabs-design.md](vault-tabs-design.md), which WINS wherever this page disagrees. Still current here: sections 2, 3.1, 3.2, 3.4, 3.5, 4, 5.1, 5.2, 6, 8, 9. Superseded, kept for the record and marked with a `> v2:` line: 3.3 (counts), 5.3 to 5.5 in part (editor count line, name completion, reveal trigger), 7 (pacing by item count), 10 steps 1 and 6, 11 (cards), 12 in part, 14 (answered). The table below is the map.

## v2 change map (2026-11-28 evening; decisions B1 to B6 of the tabs page)

| v1 said | v2 says | Where now |
|---|---|---|
| The vault holds a COUNT of records (base 400, ETHER steps) | Tabs with physical grid space; capacity is cells and shape; tabs are bought with gold | tabs page 4, 9 |
| Identical bytes become one record with a count, any item, no stack limit (3.3, question 7) | Every drop is its own record; only gems and runes stack, 5 per cell, as a placement fact | tabs page 4.3 |
| One filter decides what is recorded (5) | Affinity tabs claim first in the player's tab order; the filter sits on the main tab, screens the rest and has an ON/OFF toggle; gem type and grade ticks | tabs page 5, 8 |
| The editor shows "N of 400 would not have been recorded"; names complete from vault history (5.4) | No count, no completion from vault contents (user) | tabs page 8 |
| Reveal when the count reaches the limit (5.5) | Reveal at the first drop with NOWHERE TO GO, or the first Andariel kill; it opens the tab shop, affinity and the filter together, as an overlay on the gameplay window | tabs page 10 |
| Pacing = capacity / records per hour (7) | Pacing in cells per hour and free cells; tab purchases feed back into the wealth band | tabs page 11 |
| Migration step 1 (counts), step 6 (reveal at once when already full) (10) | No data migration: old records sit on a remove-only shelf; nobody reveals by accident | tabs page 6 |
| Cards 1 to 12 (11) | New list of 19 cards; v1's twinsafe, filterscope, appetite, forkcube, porterground, porterpack, cubeback, cubeui carry over | tabs page 14 |
| Question 1: drop `ground take`? | KEEP it in the plan, unused (it may serve culling or performance later) | user |
| Questions 2, 3, 5, 6 | All as proposed: explanation findable; names match the ground label only; Loot Rules sheet operator-only; the honest cube message | user |
| Question 4 (the count line) | Removed | user |
| Question 7 (stacks, cube per hero) | Stacks: see above. Cube per hero: still open, tabs page question 10 | - |
| (new) | META provenance tag for results beyond vanilla | tabs page 15 |

## 0. Summary

- Two inventories, two owners. The BOT works from its own pack: it picks up what it needs and, while it is short of money, what sells; it sells everything it does not need; it keeps nothing of its own. The VAULT is the player's inventory: a record of every drop the player's filter lets in, whether or not the bot also picked the thing up and sold it. A copy in the vault and gold from the bot's sale of the same item is accepted (D4).
- The vault is ALREADY a read-only capture. The code never calls `ground take`: it peeks the floor item, records it and leaves it lying (section 2). So the change is small on the capture side (record AND pick up the same unit) and larger on the pack side (the bot stops stashing "keepers" and stops selling by value judgment).
- One rules engine. The player's loot filter is a new scope `vault` in the same `lootrules/1` rule set; the bot's own behaviour is a preset in the existing scopes; the wealth band is one context field (section 4).
- The filter editor is a grid (item type by rarity) plus two name lists. No rule order to learn in the first version (section 5).
- The wealth band replaces the two gold thresholds of today's poor and low-gold modes with one hysteresis band measured in upkeep cycles (section 6).
- The UI cube is feasible for deterministic recipes with ONE new read-only fork verb; the fork already holds a port of the transmute logic. Random-roll recipes are not identical to the game today and stay out (section 8).
- Seven points needed the user (section 14); all but one are answered (change map above). The open ones are now in the tabs page, section 17.

## 1. Goals and non-goals

Goals
1. The player's agency over loot is the vault and its filter; the bot's looting is autonomous and self-funding (D4, D5).
2. Early play needs no loot decisions: everything is recorded, junk fills the vault, and clearing it (sell, bulk identify) is the first chore (D3).
3. The filter appears when it starts to matter, with one sentence anyone can repeat (D1).
4. Game knowledge is earned: the product never tells the player what an item is good for (D2).
5. Cubing is the player's, in a panel, with the game's own results (D7).
6. One engine decides every item question (D8).

Non-goals
- Affix, item level, socket, ethereal or usability filters (D2). The data model leaves room for a later meta unlock; nothing of it is built or shown.
- A player control for the bot's appetite (D5). Gold sinks (D5).
- Random-roll cube recipes (crafting, rerolls) and the recreation of cube results in the game before Keep (D7).
- Game.exe (Wine) backend: no item verbs there, so no vault, no filter and no UI cube; the classic pickit decides (V `docs/design/loot-vault-2026-11-16.md` 3.7).
- Measured runs: unchanged, the vault is forced off under `D2BOT_RUN` (V `internal/loot/vault.go` `measuredRun`).

## 2. How the bot gets physical items today (established from code)

The brief describes today's vault as "single place: the bot never picks the item up, ground take, create on Keep". The first and third parts are true; the second is not built.

| Fact | Tag |
|---|---|
| For a ground item the Vault preset answers `vault`, `Looter.vaultOne` walks next to it, calls `GroundFull`, builds a `vault.Item` from the fork's bytes and calls `Store.Add`. It sends no pickup click. | V `internal/loot/vault.go` |
| `ground take` is never called by the bot. The only Go references are the client method, the interface and the fake. The recorded item STAYS ON THE FLOOR and despawns with the game. | V `grep GroundTake` over non-test Go: `internal/d2dctl/vault_verbs.go`, `vault_fake.go` only |
| A recorded unit is remembered by unit id and spot and never walked to again in that game. | V `vaultSeen`, `keyOf` |
| The bot physically picks up only what the Vault preset leaves as `pickup`: gold, potions, scrolls, keys, tomes, the gem rules, quest items, and (poor mode) gear worth `loot.poorMinSell` while purse gold is under `loot.poorGoldBelow` (300). | V `internal/lootrules/vaultpreset.go`, `vaultPoorPick`; knob values `docs/knobs.md` |
| Plain, low and superior gear and chipped or flawed gems are `ignore` (neither recorded nor picked) unless `loot.vaultAll` is 1. | V `vaultpreset.go` |
| A full vault records nothing new; the drop stays on the floor, is not picked up and counts as missed. Nothing leaves the vault on its own. | V `vaultOne` (`ErrFull` branch), `docs/vault.md` "Decision 2026-11-21" |
| Identical bytes collapse: a second item with the same bytes as a live record answers `ErrDuplicate` and is counted, not stored. d2d items carry seed 0, so identity is the content hash. | V `docs/vault.md` "Identity and dedupe", `vaultOne` |
| Keep, Equip, Carry and the queued Sell create the item from the record with `item create`; the record is the source. The instant Sell credits the engine's price to the stash gold and creates nothing. | V `docs/vault.md` Keep and "Sell is instant" |
| Every crash recovery of those flows asks `ItemFull(-1)` (all items of the hero) and compares BYTES to decide whether a create already happened. | V `internal/vaultkeep/keep.go`, `sell.go`, `equip.go`, `carry.go`, `equipmerc.go` |
| With `D2BOT_RUN` set, or without the fork verbs, the classic pickit decides and nothing is recorded. | V `vaultOn`, `vaultCheck` |

Consequences for this design
- "Read-only capture variant" is what exists. Nothing new is needed from the fork for capture.
- Today an item is in at most one place the hero owns (the vault record; the floor copy is lost). D4 makes two places normal: the record and the bot's pack. The byte-compare recoveries then see a bot-held twin as "already created". This is the main technical risk of the change (section 3.4).
- The dedupe rule already loses real drops (two identical white items, two chipped gems). With "junk fills the vault" (D3) and a cube that needs three of a gem (D7) it must become a count (section 3.3).

## 3. The model

### 3.1 Two decisions per ground item

Every ground item gets two independent answers from the same engine pass:

| Question | Who decides | Default before the reveal |
|---|---|---|
| RECORD it in the vault? | scope `vault`: the player's filter | record everything except gold and supplies (potions, scrolls, keys, ammunition, tomes) |
| PICK IT UP into the bot's pack? | scope `ground`: the bot preset (working name Porter) with the appetite field | supplies by need, gold, quest items; sellable items only while Hungry |

Order for one unit when both say yes: walk, peek, record durably, then the pickup click. Record first, so a crash can only lose the bot's copy, never the player's. When only the bot says yes the walk and click are today's pickup. When only the filter says yes it is today's `vaultOne`. When both say no the unit is not walked to: this is where a strict filter buys farming speed later (D3: the value arrives with target farming).

### 3.2 What is recorded when

| Event | Vault | Bot pack | Gold |
|---|---|---|---|
| Drop, filter yes, bot no | `add` (or count +1) | nothing | none |
| Drop, filter yes, bot yes | `add`, then pickup | item enters the pack | none |
| Drop, filter no, bot yes | nothing | item enters the pack | none |
| Drop, vault full | `miss` (as today) | pickup still allowed when Hungry | none |
| Bot sells at the vendor | unchanged: the record stays | item leaves | purse + vendor price |
| Player Sell (instant) | record archived, `soldnow` | untouched | stash + engine price (double dip accepted, D4) |
| Player Keep | `kept`; `item create` into the stash | a twin still in the pack is sold as usual | none |
| Player Combine in the UI cube | inputs archived, output `add` (section 8) | nothing | none |

Rule of doubt (new, follows from D4): when a recovery cannot tell whether the player already has the item, it resolves toward the player HAVING it. A duplicate is accepted; a lost Keep is not.

### 3.3 Counts instead of duplicates

> v2: SUPERSEDED. No count records and no `inc`/`dec` events. Every drop is its own record (the dedupe goes away); gems and runes stack 5 to a cell as a placement fact. See the tabs page, 4.3. In 3.2 read "`add` (or count +1)" as "`add` with a position", "Drop, vault full" as "nothing can take it (tabs page 5.1)", and the cube row's "inputs archived, output `add`" as placed by the player chain (tabs page 5.2).

Identical bytes become one record with a count `n` (new events `inc` and `dec`; Keep, Sell and Combine take one unit). One record is one capacity slot whatever its count (S: the capacity unit is already "one item or one stack", `docs/design/loot-vault-2026-11-16.md` 2.4). U: whether stacked junk slows the fill too much; the pacing measure of section 7 answers it. This is a vault store change (lane: section 11).

### 3.4 Twins: the bot's copy must never look like the player's

Invariant P1: every item in the pack that belongs to the player carries the keep mark. That is already the practice for created items (V `internal/vaultkeep/equip.go` "Protect", `carry.go`); this spec makes it the rule for Keep to the backpack too (U whether Keep with target `inv` marks today: the card checks). The stash is the player's entirely: the bot puts nothing of its own there and sells nothing from it (U for "sells nothing from the stash" today: the card adds the test).

With P1 a bot twin is exactly "a pack item without the keep mark". Every byte-compare recovery (`ItemFull(-1)` users, section 2) subtracts unmarked pack items before it counts. The one ambiguous window (created into the pack, mark not yet written, then a restart) resolves by the rule of doubt: create again.

`d2bot ops vault check` reports "item bytes on the hero equal to a live record" as a `duplicate` finding today (V `docs/vault.md` card vault2). Under D4 that is normal for unmarked pack items; the finding stays only for marked or stashed twins of a LIVE record that no flow explains.

### 3.5 What the bot keeps and sells

Bot preset "Porter" (data, built from the Starter like the Vault preset is today):
- ground: supplies by need, gold by the goldprio rules, quest items, the start kit: `pickup` as today. Everything else: `pickup` with fate `sell` only when `appetite` is hungry and the item passes today's value-per-cell floor; otherwise leave.
- pack: supplies, quest items, start kit, player marks: keep. Everything else: sell. No `stash` rows: the bot stashes only gold. No value judgment: a unique sells like a white item (D4: no profit seeking). The player's copy is the vault record, when the filter let it in and there was room.
- identify: none. The bot sells unidentified (the engine pays the base price for those, V `docs/vault.md` "The value").
- floors unchanged: quest items, tomes, scrolls and keys the kit needs are never sold; marks win; no equip action exists.
- `town.sellLowGems`: with Porter the bot sells every gem it carries, so the knob has no bot meaning there. It stays for the Starter (classic and measured path) and reads the single cube-owned flag of section 8.5.

Starter stays byte for byte what it is: the rule set of the classic path (no verbs, Game.exe, measured runs).

## 4. One rules engine (D8)

| Piece | Where it lives | Who edits |
|---|---|---|
| Starter | `internal/lootrules/starter.json`, scopes ground, pack, sell, stash | nobody (today's pickit and tidy as data) |
| Porter | built from the Starter in Go as the Vault preset is (V pattern `VaultPreset`) | nobody; replaces the Vault preset where the vault is active |
| Player filter | rules of the NEW scope `vault` in the hero's own rule file (`state/ladder/lootrules-<profile>.json`, V per-hero store `docs/lootrules.md` 13.3) | the player, through the filter editor only |
| Marks | `invdesk` keep and sell marks on pack items; pins and "marked for sale" on vault records | the player; they are evaluated before any rule (V `docs/lootrules.md` 2.4) |
| Appetite | context field `appetite` (hungry, sated), filled by the wealth band | nobody |

- Scope `vault`: actions `vault` (record) and `ignore` (skip); default `vault`. `onUnknown` is `match` for every rule of this scope and for its default: an unreadable field never drops an item out of the vault (D6). It is asked for ground units only. The ground-scope action `vault` of today (record instead of pickup) is removed with the Vault preset; `Parse` refuses it afterwards.
- Field allowlist: the engine validates scope-`vault` rules against an allowed field set that the server holds per account. Version 1: `type`, `group`, `quality`, `name`. The rule language already has the finer fields (ilvl, sockets, ethereal, stats: V `lootrules.Fields()`); a later meta unlock widens the set and the editor grows a control. Sink rows of kind `filter_field` in the ETHER price table are the hook (S pattern `data/vault/capacity.json`); none is added now.
- `loot.rulesEngine` (ledger row, status dark): stage 1 ships as the Starter with unchanged behaviour, as the row expects. It governs only the classic path. Porter and the filter do not depend on its stages: like `loot.vault` today, the active vault selects the preset for ground, tidy and sell directly (V precedent: "loot.vault 1 makes the Vault preset decide the ground stage (any loot.rulesEngine value)", `docs/lootrules.md` 14). Recommendation to the coordinator: graduate the row at stage 1 when its replay criterion passes and do not carry stages 2 and 3 as separate flips; Porter's own cards carry the pack and sell behaviour.
- The existing Loot Rules sheet (V `internal/watch/web/lootrulesui.js`) lets a player edit the bot's rules and exposes usability fields. That conflicts with D2 and D5. Recommendation: it becomes an operator view (read-only for players); the ladder rows proposed in `docs/lootrules.md` section 5 are not added (V: `data/unlocks/ladder.json` has no `lootrules` entry today). v2: AGREED by the user (operator-only, never offered to players).
- v2: scope `vault` is now the door of the MAIN TAB only: it is asked for a drop no affinity or currency tab took (tabs page 5.1, 8). It gains a whole-filter ON/OFF flag (OFF skips the scope) and the gem type and grade rows.

## 5. The player filter

### 5.1 Rarity on the ground (D6)

- The fork's ground item is a full item record with its real quality (V fork `components/game/loot.hpp` `GroundItem.item`, `components/d2s/d2s_items.hpp` `quality` "1 low .. 8 crafted"). The verb `ground full` returns it and the bot already uses it: for gear, jewelry and charms at classification time (V `internal/d2dloot/peek.go`, one call per pass for the whole floor) and for every recorded item (V `vaultOne` reads `rec.Quality`). S: correct in live sandbox vaults; the docs still mark the classification path "U until a live run" (`docs/d2d-loot.md`).
- So the filter judges the REAL quality, read without walking. The label guess is used only on a build without the verb, where the vault is inert anyway.
- Unknown quality (quality 0: the verb did not answer for the unit) is the engine's UNKNOWN: the item is recorded and a counter `filter_unknown` rises. Never false.
- Reference, not an input: the original game colours ground labels by quality (white normal, grey socketed or ethereal plain items, blue magic, yellow rare, green set, gold unique, orange crafted; S web sources below; U for runes and quest items). The fork's ground item also carries a label colour (V field `rgb` in `GroundItem`; U how it is computed). The filter's rarity columns use the same five words a player sees as colours.

### 5.2 Fields

| Field | What the player picks | What it matches |
|---|---|---|
| TYPE | a row of the grid (and later a sub-row) | the item type tree read from the game tables at runtime (`data.DB.IsA`, V); the rows are a small data file of display name to type codes |
| RARITY | a column: Plain (low, normal, superior), Magic, Rare, Set, Unique | real quality |
| NAME | a word or name in one of two lists | the name as the game shows it on the ground |

NAME is the label, not the identity. An unidentified unique ring is "Ring" on the ground, and the filter sees "Ring". The record does hold the unique's id (V vault design 1.1), and matching on it would let a player filter for a named unique sight unseen: that is exactly the "cheatier" tier D2 reserves for the meta unlock ("true name"). v2: CONFIRMED by the user (names match the ground label or base type only; true names wait for a future meta unlock).

### 5.3 Data model

The editor's state is stored as a small JSON object next to the rules and compiled into scope-`vault` rules; the rules are the truth the engine runs, the object is what the editor reads back.

```
"filter": { "v": 1,
  "grid":  { "<row id>": ["plain","magic","rare","set","unique"], ... },   // ticked = record
  "always": ["Monarch", "Jewel"],                                           // name contains: record, wins over the grid
  "never":  ["Arrows"] }                                                    // name contains: skip, wins over the grid
```

Compiled order, fixed and invisible to the player: `always` names, then `never` names, then one rule per unticked cell (`ignore`), then the default `vault`. A new item type that no row covers falls to the default: recorded. Limits: 40 names per list, 40 characters each (U).

Rows of version 1 (display names; the type codes behind them are data, U final list): Weapons, Body armor, Helms, Shields, Gloves, Boots, Belts, Rings, Amulets, Charms, Jewels, Gems, Runes, Everything else. Gems, Runes and Everything else have one tick (no rarity). A gem grade or a single rune is handled by name ("Chipped", "El Rune").

Per hero, like the rule file. Export and import ride on the existing rule-set export (V `docs/lootrules.md` 13.3).

### 5.4 Editor, first version (in words and ASCII)

> v2: the editor is a panel of the MAIN TAB (a funnel on its label), not a toolbar button of the page. Its first control is the ON/OFF switch. REMOVED: the count line at the bottom of the drawing ("61 of the 400 ...") and the completion of names from vault history (both read vault contents; user). ADDED: the Gems row opens a gem type by grade grid. "Recorded in your vault" now reads "let into your main tab". See the tabs page, 8 and 12.

Entry: a button "Loot filter" in the vault page toolbar, absent until the reveal. It opens a panel (a sheet on a phone).

```
+--------------------------------------------------------------+
| Loot filter                                        [?]  [X]  |
| Ticked drops are recorded in your vault. Unticked are not.   |
|                                                              |
|                 Plain   Magic   Rare    Set    Unique        |
| Weapons          [x]     [x]     [x]    [x]     [x]          |
| Body armor       [ ]     [x]     [x]    [x]     [x]          |
| Helms            [ ]     [x]     [x]    [x]     [x]          |
| ...                                                          |
| Rings                    [x]     [x]    [x]     [x]          |
| Charms                   [x]                                 |
| Gems             [x]                                         |
| Runes            [x]                                         |
| Everything else  [x]                                         |
|                                                              |
| Always record  [ Monarch x ] [ + name ]                      |
| Never record   [ Arrows x ]  [ + name ]                      |
|                                                              |
| 61 of the 400 items in your vault now would not have been    |
| recorded with this filter.                                   |
|                                    [Reset]  [Cancel]  [Save] |
+--------------------------------------------------------------+
```

- A tap toggles a cell; a tap on a row or column title toggles the whole line. Cells that cannot exist are not drawn (no Set column for charms: the cells come from what the game tables allow, read at runtime).
- The name inputs complete only from names the vault has held at some time (earned knowledge); free text is allowed.
- The count line is a dry run of the pending filter over the vault's current records (the pattern of `POST /api/lootrules/preview`, V). It is one number, no breakdown, no suggestion. Open question 4 asks whether even this is too much of a hint.
- Save writes the rule file (seq check, undo through the existing `.bak`). Nothing already in the vault is removed by a filter change.
- The filter never changes what the hero picks up or sells; the first line of the help says so.
- Phone: the grid scrolls sideways under a fixed first column; the lists and buttons stack.
- Not in version 1: rule order, colours or sounds, per-difficulty variants, sub-rows (swords, axes, ...; the data model takes them as more row ids later).

Why a grid and not a rule list: the known confusion of the Last Epoch filter is rule order (hide above or below show; S, forum guide below). A grid has no order. The two name lists have one fixed precedence that can be said in a sentence: "names win over the grid, Always wins over Never".

### 5.5 Reveal (D1)

> v2: SUPERSEDED by the tabs page, 10. The trigger is the first drop with nowhere to go (`seen: vault_nowhere`), not the count reaching a limit; the alternative (Andariel) stays; the reveal opens the tab shop, affinity and the filter together as an overlay on the gameplay window; the explanation stays findable (`[?]` and the unlocks list: agreed by the user as the rule for every revealed feature).

Unlock ladder entry `lootfilter`, group `ui` (V shape: `data/unlocks/ladder.json`, `trigger`, `alt`, `reveal {title, text, teaser}`):
- trigger: `seen` with `what: vault_at_cap`, emitted by the recorder the first time an `add` brings the live count to the current capacity (the count reaching the limit, not the first missed drop; capacity is read at that moment, so an upgraded vault reveals at its own limit).
- alt: `boss_kill` Andariel (V kind exists: entry `pact_andariel_first_kill`).
- Word of mouth: "It unlocks when your vault is full for the first time, or when you kill Andariel."
- teaser: `???` (as the Pacts entries do); nothing about the filter shows before.
- Scope: the entry is account-wide like other ladder firsts (S `docs/design/loot-vault-2026-11-16.md` 2.6); a second hero starts with the filter visible. U: confirm against the ladder's own scoping.

Reveal text (draft, under 60 words): "Loot filter. Your vault records every drop until it is full; after that new drops are not recorded. The loot filter chooses what gets recorded: untick what you do not want, and the room stays free for what you do. It changes your vault only, never what your hero picks up." When the Andariel kill fires first, the first sentence pair is replaced by "Andariel is dead. From here on you may want to choose what your vault records."

Findable afterwards (my default; open question 2): the `[?]` of the panel shows the same text, and the entry stays in the unlock list like every other reveal.

## 6. The wealth band (D5)

Definition: `WEALTH = stash gold - upcoming costs`, with upcoming costs = the repair estimate of the worn gear + the planned shop spend (potions, scrolls) + the mercenary revive price while he is dead.
- V: the three parts exist: `Town.RepairEstimate`, `Town.PlannedSpend`, `merc.ReviveCost` (the revive price is an estimate when the merc's level is unread, U, `docs/sellskip.md` 3). `loot.vaultSellPrompt` already sums the first two.
- Purse gold is left out on purpose (the user's words; the purse is lost on death and is kept small by `town.bankFirst`). U: early heroes bank nothing for a while, so they read as Hungry until the first deposit. That matches D3.

Band, in upkeep cycles so it scales with level and class without a literal: `CYCLE` = a full repair of the worn gear + a full belt and scroll refill + one mercenary revive at the hero's level (all three from the same functions, asked for the worst case instead of the current need).

| Line | Starting value | Tag |
|---|---|---|
| Low line: below it the bot turns Hungry | WEALTH < 2 x CYCLE, and never below 500 gold | U |
| High line: above it the bot turns Sated | WEALTH > 6 x CYCLE, and never below 2,000 gold | U |
| Between the lines | keeps its state (hysteresis) | decision |
| Start of a new hero | Hungry | S (stash is empty) |
| Re-evaluation | at every town visit and after a player sale; not during a fight | U |

States
- Hungry ("Gathering to sell"): picks up everything sellable that passes the value-per-cell floor (today's `loot.poorMinSell`, 20), trips home when the pack is full, as poor mode does today.
- Sated ("Travelling light"): picks up supplies, gold and quest items only; no pack-full trips from loot.

It replaces, where the vault is active, `loot.poorGoldBelow` (300), `loot.lowGoldBelow` (2000), `loot.vaultPoorPickup` and the strictness steps derived from them (V `docs/knobs.md`); the Starter path keeps them. The numbers are two knobs with working defaults (`loot.appetiteLowCycles`, `loot.appetiteHighCycles`) plus the two floors in the same group; net knob count falls when the three vault knobs above are retired (section 10).

Dashboard: one status line with a two-state light on the hero tile and the vault header: "Loot: gathering to sell" or "Loot: travelling light", tooltip "Your hero picks up things to sell when its stash is low on gold." No number, no control, no threshold shown (D5). API: one field `appetite {state, since}` on the existing status payload.

Emergent and intended: a player who sells vault junk raises the stash gold, the hero turns Sated and stops hauling. Nothing explains this to the player; it can be discovered.

Not addressed (D5): unattended play makes WEALTH large and the state permanently Sated. That is the gold-sink problem, later.

Build flexibility: no class or skill enters; the costs come from the hero's own gear, belt and mercenary. Tests run on the Sorceress and the Paladin (a caster with cheap repair, a melee hero with expensive repair) and one hero without a mercenary.

## 7. Sell chore pacing (a deliberate parameter)

> v2: SUPERSEDED by the tabs page, 11 (cells per hour and free cells instead of records and a count; the levers are the free tabs, the price curve and the grid size). The measured drop rate below is still the only evidence.

The player's first chore is clearing a full vault: bulk reveal with gold, bulk sell, pin the few keepers (all three exist: V `docs/vault.md` "Sell is instant", "Reveal paid in gold", scenario files `vaultsell.json`, `vaultsellall.json`, `vaultreveal.json`). How often that chore comes round is a design parameter, not an accident:

`FILL TIME = capacity / records per hour of play`.

- Evidence for the rate: one early Act 1 sandbox window measured about 206 ground items per hour, of which about 130 per hour are non-gold (V measured once, `docs/design/loot-vault-2026-11-16.md` 2.3; one hero, short window, a sizing figure). Supplies are part of the 130 and are not recorded here, so the record-everything rate is somewhat lower (U).
- Target (U, proposal): the base vault (400, `data/vault/capacity.json`) fills in 3 to 5 hours of early play. Reasoning: the filter then reveals within the first day or two of play for most players, before Andariel; a chore every few hours of unattended play is a reason to come back without being a tax.
- Levers, in the order to use them: (1) what the pre-reveal default records (this spec: everything but gold and supplies, which is `loot.vaultAll` behaviour plus gems; today's default records far less: about 25 to 45 per hour, S same source); (2) counts for identical items (3.3) slow the fill; (3) the base capacity (data; a product number the user owns).
- Measure: an hourly log line `vault fill: recorded/h, missed/h, count/capacity, hours to full at this rate`, and the same numbers in the status API, so the parameter is read from sandbox logs, not guessed. The first pacing review happens after one sandbox day; it may only move lever 1 or 2 without the user.
- The chore itself must stay short: a full base vault cleared in a few minutes with Select all by rarity, Reveal, Sell. The headless test of section 12 times the clicks, not a person.

The bot's own vendor sale has no pacing parameter: it sells whenever it is in town with unmarked items.

## 8. The UI cube (D7)

> v2: stands, with three notes. (1) Inputs are units taken from tabs and currency slots, outputs are placed by the player chain: tabs page 12.1. (2) The refusal "The cube cannot do this one yet" for a random-roll recipe is CONFIRMED by the user and holds until the fork's item generator matches game.exe: the gap list and the fork fix cards G0a to G6 are in `docs/research/d2d-item-generator-gaps-2026-11-28.md` (V the page exists; high priority by the user's baseline rule). (3) Beyond-vanilla recipes and odds are a later META matter (tabs page 15), never mixed into the baseline. `bot.cubeJobs` is retired (card cuberetire, TASK-1167).

### 8.1 What the fork has (V, read today)

- `components/rules/cube.hpp`: the recipe table compiled from the game's own cube table at load, the matcher (first enabled row whose inputs the cube holds: `cube_recipe`, `cube_match`) and the maker (`cube_make`), written as a port of the named game.exe functions with a research note (`docs/research/re/cube.md` in the fork). They take a list of item records, not a live inventory.
- The only access today is the in-game path: the devctl verbs `grid ... cube` and `transmute` act on the hero's real cube (V `apps/d2d/devctl/verbs.hpp`). There is no dry-run verb over item bytes.
- Fidelity: one live check of a gem upgrade is noted in the fork's research note (S). Its "Gaps" list says outputs made through the fork's item generator are not game.exe's yet: crafted items, forced prefixes and suffixes, a changed base's stats, mods rolled off a fresh seed (V read). Those are exactly the random-roll recipes.
- Rows marked ladder-only are skipped by the fork's matcher (V comment in `cube_recipe`). S: the original allows the upper rune upgrades for single-player characters (Arreat Summit cube page, below), so the fork may be stricter than the game here. U until checked against the table flags; it is a fork fidelity question, not a UI decision (the user's rule of 2026-11-28: the original game wins, log it as a fork issue).

### 8.2 One new fork verb (proposal)

`cube make <hex> <hex> ... [clvl] [difficulty]` (read-only, gate `--vault-verbs`, cap `cube.make`), the sibling of `item price <hex>` and `item decode <hex>`:
- parses the item bytes with the save codec, runs `cube_recipe` then `cube_make` on a COPY, changes no game state;
- answers `{"ok":true,"recipe":<row>,"deterministic":true|false,"out":[{"hex":..., view...}],"consumed":[indexes]}` or `{"ok":false,"why":"norecipe"}`;
- `deterministic` is true only when every output is made without a random draw (a fixed code with normal quality and no mods: the gem and rune upgrades). The fork decides; the bot holds no recipe list.
- Recipes therefore stay game data read at runtime inside the fork. Nothing of the table is committed here, and the UI cube does NOT use `internal/cubejobs` (its formulas are a hand copy, V header of `cubejobs.go`; it stays for the advisor and sim as the retire card left it).

The verb needs the running d2d (the tables are loaded there). U: whether devctl answers outside a game; if not, the panel says "The cube works while your hero is in a game".

### 8.3 Flow

1. The panel has a small cube grid (the cube's own size, read from the game layout tables at runtime). The player drags or taps vault items into it. A record with a count gives one unit per tap. Pinned and unidentified items are allowed (the game allows them).
2. Combine: `POST /api/vault/cube {ids:[...]}`. The server reserves the inputs (the compare-and-set `Store.Reserve` pattern of the instant sale, V `docs/vault.md` card vault2), writes a journal file `cube.json` (order id, input ids, state `queued`), calls `cube make` with the inputs' bytes, and then in ONE logged batch archives the inputs (reason `cubed: order ID`) and adds the outputs as records with `found: cube`. A restart after the journal and before the batch repeats the verb (it is pure) and finishes; after the batch it only closes the journal.
3. No recipe: the inputs are released and the panel says "Nothing happens", as the game does.
4. A recipe the fork answers with `deterministic: false`: version 1 refuses with "The cube cannot do this one yet" and releases the inputs. This tells the player the combination is real, which is a small piece of knowledge given away; the alternative (answering "Nothing happens") would teach something false. Open question 6.
5. Outputs are ordinary vault records: Keep creates them in the game through the existing path. Nothing is created in the game at Combine. A full vault is not a problem for gem and rune upgrades (outputs are fewer than inputs); the general rule is "Combine is refused when the outputs would not fit".
6. Quest transmutes (the staff, the flail, the cow portal) are not vault business: the bot does them in the game as today (V `internal/quest`, retire card TASK-1167 kept Transmute).

### 8.4 "Identical to the game"

For a deterministic recipe the output bytes come from the same code path as an in-game transmute in the fork (S: same functions; to be proven by the drill of section 12: transmute the same three gems in the game, read the result with `item full`, compare with the verb's bytes). Fidelity to game.exe is the fork's property; the known gaps are all on the non-deterministic side, which version 1 excludes. When the fork closes them, random recipes need one more thing: the seed. A cube result must be rolled once and stored; the verb then takes a seed argument and the journal records it before the call so a retry cannot reroll. Not designed further here.

### 8.5 Reveal and the cube-owned flag

- One per-hero sticky flag `cubeOwned`, set the first time the hero holds the Horadric Cube (V the test exists: `haveCube` in `internal/loot/loot.go`, used by `town.sellLowGems`). It is stored with the hero's state so it survives a hero who later lacks the cube in the snapshot.
- The flag drives (a) the gem rule of the Starter (`town.sellLowGems` reads the flag instead of scanning the pack each time) and (b) the reveal: the bot emits `seen: cube_owned`; ladder entry `uicube`, group `ui`, trigger that event, teaser `???`.
- Word of mouth: "The cube panel unlocks when your hero finds the Horadric Cube."
- Reveal text (draft): "Horadric Cube. Put items from your vault into the cube and press Combine. What comes out is what the game would make. The result is a vault item like any other."
- U: per hero or per account. Recommendation: per hero (each hero earns its cube); open question 7.

## 9. Provenance and the crutch rule (text for the coordinator; this card writes no ADR)

- The vault design's conservation rule ("the verb can only re-create what was taken from the same game earlier", vault design 3.6) no longer holds in quantity: an item can be sold by the bot and created again on Keep, and sold twice for gold. D4 accepts that. What remains true and testable: every record descends from a real drop of this hero, or from a cube transaction whose inputs did, through the engine's own rules.
- Measured runs are untouched (vault, filter, cube and Porter are all off under `D2BOT_RUN`).
- v2: results beyond vanilla (meta unlocks: added cube recipes, changed odds, items with extra ordinary stats) get their own META provenance tag, distinct from CHEATED; the proposed text for `docs/process/test-heroes.md` is in the tabs page, 15. Tab, affinity and currency purchases are player-ordered payments under ADR 0029 and need one amending paragraph there (tabs page 9.3 and question 6).
- A hero that used the vault stays "played" under the user's answer of 2026-11-28 (vault-recalled items leave a hero played, `docs/process/test-heroes.md` is the rule's home). New caution to add there: gold and item counts of a vault-on hero are never evidence about the game's economy or drop rates, because of the accepted double dip.
- Proposed decision line (for `docs/decisions.md`, coordinator or the user's session): "Loot agency (user, 2026-11-28): the bot loots for its own upkeep from its own pack and keeps nothing; the vault is the player's inventory and may hold a copy of what the bot sold; a hidden loot filter (type, name, rarity) and a UI cube reveal when earned; appetite follows a wealth band the player cannot set."

## 10. Migration from today's behaviour

> v2: steps 2, 3, 4, 5 and 7 stand (bot side). Step 1 (counts) is replaced by the tab store, step 6's "a vault already at its limit reveals at once" no longer applies: tabs page 6 and 10. The card order is the tabs page, 14.

Order matters; each step is one card of section 11.

1. Counts in the store (3.3). Old logs replay unchanged; an older binary skips `inc` and `dec` as anomalies (V behaviour for unknown events, `docs/vault.md` card vault2) and undercounts, never corrupts.
2. Twin-safe recoveries and invariant P1 (3.4) BEFORE the bot may hold twins.
3. One-time protection of what the hero already owns: at the first start with Porter, every non-supply item in the pack gets the keep mark and a log line names them. The stash is not touched and nothing is imported into the vault. Without this step Porter would sell the runes, gems and uniques the old tidy chore left in the pack.
4. Scope `vault` with the record-everything default, and "record and pick up" for one unit. From here junk enters the vault.
5. Porter replaces the Vault preset; the tidy chore's stash rows stop applying to unmarked items; the band replaces poor mode. Retire `loot.vaultAll`, `loot.vaultPoorPickup` and the ground action `vault`.
6. Filter editor and reveal. A vault that is ALREADY at its limit when the card ships reveals at once (the trigger is "count at capacity", evaluated at start too).
7. UI cube.

Existing vault records, pins, marks, orders and the ETHER wallet need no change. The Starter and every measured-run path are untouched throughout.

## 11. Cards

> v2: SUPERSEDED. Do not cut cards from this table: the list is the tabs page, 14. Carried over unchanged in content: twinsafe (2), appetite (4), forkcube (5), porterground (6), porterpack (7). Changed: filterscope (3, no preview count, main-tab door, toggle, gem grid), filterui (8), cubeback (9), cubeui (10). Dropped: vaultcount (1).

Sizes S, M, L as in `docs/agents/rules-short.md`. Lane per `docs/process/fast-lane.md`: a vault store change and a change to what is sold are on its ship-dark list; the coordinator decides whether the user's fast-lane goal overrides that for the cards marked "rule says dark". Dark here means the sandbox-first path of `docs/process/dark-launch.md`: one knob per card, a 2 h flip window on a sandbox, then graduation and knob deletion; it is not a long wait.

| # | Card | Content | Owns | Size | Lane | After |
|---|---|---|---|---|---|---|
| 1 | vaultcount | counts for identical bytes, `inc`/`dec`, one unit per Keep, Sell | `internal/vault`, `docs/vault.md` | M | rule says dark | none |
| 2 | twinsafe | P1 keep mark on every created pack item; recoveries ignore unmarked pack items; `vault check` finding narrowed | `internal/vaultkeep`, `cmd/d2bot` (ops vault check) | M | on | none |
| 3 | filterscope | scope `vault`, field allowlist, compile of the grid object, default record-all, unknown records, `/api/lootfilter` GET/PUT with preview count | `internal/lootrules`, `internal/watch` (API), `docs/lootrules.md` | M | on | none |
| 4 | appetite | WEALTH, CYCLE, band with hysteresis, context field, status field and the status light | `internal/resource` (or a new `internal/appetite`), `internal/town` (cost getters), `internal/watch` | M | on | none |
| 5 | forkcube | fork verb `cube make`, cap, fork tests; Go client and fake | private fork (exclusive `fork-branch:<name>`, `d2d-lab-binary`), `internal/d2dctl` | M | on (read-only verb) | none |
| 6 | porterground | two answers per unit, record then pickup, vault-full pickup when Hungry, `vault fill` log line | `internal/loot`, `cmd/d2bot` | M | rule says dark | 1, 2, 3, 4 |
| 7 | porterpack | Porter preset for pack and sell, one-time keep marks, tidy stash rows off for unmarked items, retire the three vault knobs and the Vault preset | `internal/lootrules`, `internal/town`, `internal/tidy`, `internal/env`, `docs/knobs.md` | L | rule says dark | 6 |
| 8 | filterui | editor panel, name completion, reveal entry `lootfilter`, `vault_at_cap` emitter, help text | `internal/watch/web`, `data/unlocks/ladder.json`, `internal/vault` (emitter) | M | on | 3 |
| 9 | cubeback | `/api/vault/cube`, reserve, journal, batch, refusals; `cubeOwned` flag and `seen: cube_owned`; `town.sellLowGems` reads the flag | `internal/vaultkeep` (or a new `internal/vaultcube`), `internal/vault`, `internal/loot`, `internal/bot` | M | rule says dark | 1, 5 |
| 10 | cubeui | cube panel, reveal entry `uicube` | `internal/watch/web`, `data/unlocks/ladder.json` | M | on | 9 |
| 11 | lootagency-pg | Proving Ground scenarios and the headless click runs of section 12; pacing review note after one sandbox day | `tools/provingground/scenarios`, `internal/scenario`, `docs/probes` | M | on | 6 (grows with 7 to 10) |
| 12 | lootagency-docs | contract page for the model (P1, rule of doubt, band), `docs/vault.md` and `docs/lootrules.md` banners, `loot.rulesEngine` row text, proposed ADR lines | `docs/contracts`, `docs`, `data/darklaunch` | S | on | 7 |

First wave (parallel, no shared files): 1, 2, 3, 4, 5. Cards 8 and 10 both edit `data/unlocks/ladder.json`: one owner per wave. Card 7 is the only L and the one that changes what is sold; it should not be split across agents but may be split in time (preset first, knob retirement second).

## 12. Verification: synthetic first

> v2: the rows for the band, Porter, twins, record-then-pickup and the cube identity drill stand. The rows about counts, the count-at-capacity reveal and the editor's count line are replaced by the tabs page, 13.

Policy (user, 2026-11-28): scripted API calls, scenarios, replays, headless-browser clicks and screenshots are proof; nothing below waits for the user to look. Live sandbox observation follows a deploy as monitoring, not as a gate.

| What | How | Kind |
|---|---|---|
| Counts replay, capacity by record, old log unchanged | `go test ./internal/vault` with a recorded sandbox log as fixture | unit, replay |
| Twins never satisfy a recovery | the existing "process dies after N game calls" tests of `internal/vaultkeep` (V they exist) rerun with an unmarked twin in the pack, Sorceress and Paladin | unit |
| Filter compile: grid and names to rules; unknown quality records; allowlist refuses `ilvl` | `go test ./internal/lootrules`; a table test over the fixture drop set, two classes | unit |
| Filter equals record-all by default | replay of the recent-drops ring and of recorded `loot shadow` lines: every non-gold, non-supply drop is recorded | replay |
| Band: hysteresis, level scaling, no flapping at a line | fake-clock table test, three heroes (cheap repair, expensive repair, no merc) | unit |
| Porter sells everything unmarked, never a marked, quest, kit or stash item | town tests with the game tables on the worker host, two classes; the one-time mark step on a fixture pack | unit |
| Record then pickup, crash between | looter test against `d2dctl.VaultFake` | unit |
| Scenario `loot.copy-and-sell`: a drop is recorded AND sold by the bot; the record remains; Keep creates it | Proving Ground (lab d2d, hidden slot), assertions `vault_records_present`, `vault_count`, pack and purse read-back (V the vault assertions and `pre.vault_records` seeding exist: `internal/scenario/vaultassert.go`, `vaultseed.go`) | scenario |
| Scenario `loot.appetite-band`: stash gold set low then high (setup write before the run start, CHEATED setup, mechanics only); pickups of sellable gear happen, then stop | Proving Ground | scenario |
| Scenario `loot.filter-reveal`: vault seeded to capacity minus one, one drop: the ladder entry opens; second variant by an Andariel kill event | Proving Ground plus API read of the unlock state | scenario |
| Scenario `cube.gems`: three equal gems seeded, `POST /api/vault/cube`, one higher gem record, inputs archived; and the in-game transmute of the same three gems gives equal bytes (the identity check of 8.4) | Proving Ground; the comparison is the proof of "identical" for the deterministic set | scenario, drill |
| Editor and cube panel | node tests on a stub DOM (pattern `TestVaultLogicJS`), fit pages and pictures by `tools/uishots.sh --fit` and `--vt` on the worker host, a headless click script: open filter, untick a row, read the count line, Save, reopen; drag three gems, Combine, read the toast | headless browser |
| Chore length | the same click script times "full base vault to empty by rarity"; a budget in clicks, not seconds | headless browser |
| Pacing | the `vault fill` line from one sandbox day | monitoring, feeds section 7 |

Cannot be proven synthetically (and is therefore only monitored): whether the reveal moment feels right, and whether the grid is as undaunting as intended. The user reports if it feels off.

## 13. Risks

| Rank | Risk | Answer |
|---|---|---|
| high | A bot twin satisfies a byte-compare recovery and a Keep, Equip or Sell is wrongly closed as done (the player loses the item) | card 2 before card 6; rule of doubt; the crash tests rerun with twins |
| high | Porter sells the hero's existing runes, gems and uniques on its first town visit | migration step 3 (one-time keep marks) inside card 7, with a fixture test of a real sandbox pack; canary first |
| high | The gold double dip plus instant sale inflates gold fast and pins the band at Sated; the bot then never hauls, and nothing is lost by that, but any later gold sink is designed against an inflated economy | accepted by D4 and D5; the `vault fill` and budget lines make the size visible; noted for the gold-sink work |
| medium | Record-everything fills the base vault within hours and the player meets "vault full" before understanding the vault | intended (D1, D3); the reveal fires at that exact moment; the pacing review can slow lever 1 |
| medium | A sated bot still walks to every recordable drop, so the vault costs pace when the filter is loose | by design it is the filter's later value; the walk is today's cost already (V `vaultOne`) |
| medium | The unique-in-a-full-vault case: the bot (Hungry) picks up and sells a unique the vault could not record | consistent with the 2026-11-21 rule (a full vault is the player's problem); the missed counter exists (not shown on the page by the user's choice) |
| medium | Fork cube fidelity for the ladder-flag rows and any deterministic recipe the port gets wrong | the identity drill compares against the fork's own in-game path; game.exe parity is a fork issue to log |
| medium | "Loot filter" (capture) is confused with the vault page's own search and view chips | the capture filter is the only thing called "filter"; the page's controls are "Search" and "Show" in the card |
| low | A filter change is expected to clean the vault retroactively | the help says it does not; the count line speaks of the past only |
| low | An old binary reads a counted log | anomalies are skipped (undercount), nothing is written back wrongly; rollback note in card 1 |
| low | The name lists become a back door to unearned knowledge through completion | completion only from names the vault has held |

## 14. Open questions for the user

> v2: ANSWERED by the user on 2026-11-28 (evening). 1: no, KEEP `ground take` in the plan, unused. 2: yes, findable. 3: yes, label only. 4: REMOVE the count. 5: agreed, operators only. 6: the honest message. 7: stacks superseded by the tab model (gems and runes, 5 per cell); "cube per hero" is still open. The open questions of v2 are in the tabs page, 17. Of the smaller defaults below, "the stash is not imported" and "WEALTH ignores purse gold" stand; supplies are still never recorded.

None of these blocks the first wave (cards 1 to 5). Defaults are what the cards will assume.

1. CONTRADICTION WITH THE BRIEF, for your information: the vault never took items off the floor (`ground take` is unused); it already is a read-only copy and the floor item was simply lost. So nothing has to be "changed to a capture variant". Do you want `ground take` dropped from the plan for good? Default: yes, never used.
2. The filter explanation stays findable after the reveal (a `[?]` on the panel and the unlock list). Default: yes.
3. NAME filters see what the ground label shows, so an unidentified unique matches only by its base name; matching the real unique or set name is held back for the meta unlock. Default: yes.
4. The editor shows one count ("61 of 400 items would not have been recorded"). Is that an acceptable feedback line or already a hint from vault contents? Default: keep the single number, no breakdown.
5. The existing Loot Rules sheet (edit the bot's own rules, with usability conditions) contradicts D2 and D5. Default: operators only, never offered to players; the ladder rows planned for it are dropped.
6. A real but random-roll cube recipe answers "The cube cannot do this one yet" (confirms the recipe exists) rather than "Nothing happens" (false). Default: the honest message.
7. Counts and the cube: identical items stack into one vault slot (needed so three equal gems can exist at all). Default: yes, one slot per stack, no stack limit. And the cube panel is earned per hero. Default: per hero.

Smaller defaults taken without asking (say so if wrong): supplies (potions, scrolls, keys, ammunition) are never recorded; the stash is not imported into the vault at migration; WEALTH ignores purse gold.

## 15. Dead ends and notes

- Deriving rarity from the label colour: unnecessary, the real quality is in the record (5.1).
- A Go-side recipe table for the gem and rune upgrades: rejected, it would commit game data and disagree with the fork at the edges (`internal/cubejobs` is exactly that hand copy).
- A rule list editor (the Last Epoch shape): rejected for version 1 because rule order is its known stumbling block; the rule language underneath keeps the door open.
- Coupling the vault record to the bot's pickup (record only what is picked up): rejected, it would make the bot's appetite a hidden filter on the player's inventory.
- Claiming the bot's twin on Keep (mark it instead of creating a second item): a possible later saving; not needed since duplication is accepted, and it adds a path where the item can be sold between the click and the mark.

## Sources

- Repo (V): `internal/loot/vault.go`, `internal/loot/pickup.go`, `internal/lootrules/vaultpreset.go`, `internal/d2dloot/peek.go`, `internal/d2dctl/vault_verbs.go`, `internal/vaultkeep/*.go`, `internal/unlock/engine.go`, `data/unlocks/ladder.json`, `data/vault/capacity.json`, `data/darklaunch/loot.rulesEngine.json`, `data/darklaunch/bot.cubeJobs.json`, `docs/vault.md`, `docs/lootrules.md`, `docs/d2d-loot.md`, `docs/sellskip.md`, `docs/knobs.md`, `docs/process/fast-lane.md`.
- Private fork, read-only, no code or tables copied (V): `components/game/loot.hpp`, `components/d2s/d2s_items.hpp`, `components/rules/cube.hpp`, `apps/d2d/devctl/verbs.hpp`, `docs/research/re/cube.md`.
- Web (S): Last Epoch forum, "A Basic Guide on how Loot Filter works" (top to bottom, first match wins, order is the common confusion): https://forum.lastepoch.com/t/a-basic-guide-on-how-loot-filter-works-and-how-to-set-up-your-own-loot-filter/25389 ; Arreat Summit, Horadric Cube (the upper rune upgrades work for single-player, open and ladder characters): https://classic.battle.net/diablo2exp/items/cube.shtml ; Arreat Summit items page and the Project Diablo 2 wiki item-filtering page for the label colours: https://classic.battle.net/diablo2exp/items , https://wiki.projectdiablo2.com/wiki/Translations:Item_Filtering/81/en .
