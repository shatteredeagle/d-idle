---
id: vault-tabs
goal: rule
status: in-force
enforced_by: prose
---
# vault-tabs contract

## Purpose
How the vault becomes a set of tabs with physical grid space, where a drop goes (the placement chains), what happens to an item with nowhere to go, how identical items stay safe through a crash (invariant P1), when the shop, affinity and filter are revealed, and which filter fields exist. Source: `docs/design/vault-tabs-2026-11-28.md` (card lootspec2, TASK-1186; user decisions B1 to B6 of 2026-11-28, the answers to its questions 1, 2, 4, 5 and 8 as defaults) and `docs/design/loot-vault-player-agency-2026-11-28.md` (v1, where v2 does not replace it).

> status: in force. The knob `loot.vaultTabs` graduated and is retired (2026-12-05, card vaultgrad): the vault always works in tabs (`internal/env/retired_loot_vaultTabs.go` exists, V by file listing). The rules were agreed by the user on 2026-11-28; `enforced_by` stays prose until the tests are listed (UNVERIFIED); each card adds its test paths to the header as it lands. Geometry, prices, tiers and caps are placeholders owned by the user and live in `data/vault/tabs.json` (card tabplace); they are not copied here.

## Requirements

### Requirement: Capacity is cells and shape
A tab SHALL be a grid of cells and an item SHALL occupy its real footprint (width by height from the game's item table for its base code, stored in the log line at placement so a replay needs no game tables). Capacity MUST NOT be an item count (always; the knob `loot.vaultTabs` is retired). Only gems and runes stack, at most 5 units per cell and only units of one content hash; every unit stays its own record with its own state machine. Source: user decisions B1 and B3, 2026-11-28; design sections 4.2 and 4.3.

#### Scenario: A 2 by 3 armor and scattered free cells
- **WHEN** the main tab has 5 free cells with no free 2 by 3 rectangle and every other tab is full
- **THEN** the armor is not placed, a `miss` with reason `nowhere` is written, and the message names the shape, never a percentage

#### Scenario: Stack depth
- **WHEN** a sixth identical chipped sapphire arrives and the only stack of that content holds 5 units
- **THEN** it joins no stack and takes the next free cell, or is missed when none is free

### Requirement: The placement chain for a drop
For a recorded drop the bot SHALL decide the place by one chain, evaluated as a dry run before it walks: (1) CLAIMERS, every tab whose affinity matches the item plus a currency tab of its kind, in the player's tab order, the first that can take it places it; (2) THE MAIN TAB DOOR, the filter; (3) the main tab, then each plain tab in the player's order (question 1 default: plain tabs also catch the overflow); (4) NOWHERE. An item taken by a claimer SHALL never meet the filter. Inside a grid tab the item joins the first stack with room, else takes the first free rectangle of its size in reading order; the bot SHALL NOT rotate the item or move what is already placed. Source: user decision B2, 2026-11-28; design section 5.1 and the answer to question 1.

#### Scenario: Order decides between two matching tabs
- **WHEN** the tabs in the player's order are `Rares` (affinity rare) then `Gloves` (rare, set, unique gloves) and a rare pair of gloves drops
- **THEN** it is placed in `Rares`; if `Rares` has no free 2 by 2 hole it falls through to `Gloves`, then the main tab door, `Main` and the plain tabs

#### Scenario: The same input gives the same place
- **WHEN** the same item meets the same tabs and the same occupancy twice
- **THEN** the same tab and cell are chosen

### Requirement: Player-entered items are never filtered and never lost
An item that enters by the player's own action (the piece that comes off on Equip, a cube result, an import, a Carry or Keep that is taken back) SHALL go through the player chain: claimers, main, plain tabs, then any grid tab with room, then the shelf as an unplaced record. It MUST NOT be filtered and MUST NOT be dropped for want of room. Source: design section 5.2.

#### Scenario: Equip with everything full
- **WHEN** the helm that came off on Equip finds no free rectangle in any tab
- **THEN** it becomes an unplaced record on the shelf and the page says one item is on the shelf

### Requirement: Nowhere is a counted miss; the unplaced rule
An item with no taker SHALL be left on the ground, not walked to, and counted: one `miss` event with reason `nowhere` per floor unit. The vault MUST NOT sell, trim or discard anything by itself (user decision B2; `loot.vaultAutoTrim` has no effect while tabs are on). A record with no `at` is UNPLACED: it counts as live, it keeps every pin, queue and flag, and it shows on the shelf. On replay a bad position (outside the grid, overlapping an earlier record, a stack over depth or of mixed content, an unknown tab) SHALL make the LATER record unplaced and count an anomaly; nothing is lost and the result is deterministic. Source: user decisions B1 and B2, 2026-11-28; design sections 4.4, 5.1 and 6.

#### Scenario: Overlap in a log
- **WHEN** two `add` lines place records on the same cell
- **THEN** replay keeps the first where it is, the second becomes unplaced on the shelf, and one anomaly is counted

#### Scenario: Old vault on the first start
- **WHEN** the first start with tabs on reads a log with live records that have no `at`
- **THEN** every one is unplaced on the shelf ("Old vault"), the tabs are empty, and queued or in-flight records are untouched

### Requirement: The shelf is remove-only
Exactly one shelf SHALL exist and be shown only while it holds a record. It SHALL accept nothing by drag or by drop (a drop on it is refused with "Items on the Old vault shelf can only be moved to a tab"); only a record without a position is on it (also an item taken out of the cube when no tab has room), and the player may sell, keep, reveal or drag a shelf record into a tab. The shelf is not capacity. Source: design sections 4.1 and 6; user answer to question 4 (default yes), 2026-11-28; refusal text and the cube exception: user decision 2026-11-29 (card vaultglue).

#### Scenario: The shelf empties
- **WHEN** the last shelf record is placed into a tab or sold
- **THEN** the shelf is no longer shown

### Requirement: The cube is a place the vault knows
An item put into the Horadric Cube SHALL free its vault cell, as in the game: while inside it has the position `cube` (a fixed 3 by 4 grid, no stacks, no overlap) and no tab cell, so the freed cell takes other items. The cube is not a tab: it is not in the tab list, the tab order, the placement chains or the shop, and a tab MUST NOT use its id. An item leaves the cube to a free place the player picks (a drag to a tab cell or a tab label) or, on Take, through the player chain; with no room anywhere it goes to the shelf and is never lost. A Combine result SHALL go to the first free cube cells and only past them through the player chain. A refusal of a cube change is typed (stale, overlap, outside, full, footprint, busy). The cube position is vault-side only like every other position (invariant P1): it never enters the bytes, the hash or a compare, so the keep marks and the twin rule hold unchanged. An older binary reads the cube position as an unknown tab and puts the item on the shelf with a finding. Source: user decision 2026-11-29 (card vaultglue).

#### Scenario: A sword into the cube
- **WHEN** the player drags a 1 by 3 sword from the main tab into the cube
- **THEN** its three main tab cells are free at once, the cube shows it, and the Old vault does not

#### Scenario: Take with everything full
- **WHEN** the player takes an item out of the cube and no tab has room for it
- **THEN** it goes to the shelf, nothing is lost, and the page says where it went

### Requirement: Moves are all or none against a version
Every player move SHALL be one `move` log line carrying the store version it was planned against; a stale version or an occupied target MUST be refused and nothing is written. The player may drag to any free place of any grid tab whatever its affinity (affinity routes drops, it does not police the player). Source: design sections 4.4 and 5.4.

#### Scenario: Stale move
- **WHEN** the recorder placed an item after the page read the store and the page then moves another item to that cell
- **THEN** the move is refused (409), the page redraws, and no line is written

### Requirement: Twin safety, invariant P1
Every pack item that is the player's SHALL carry the keep mark; an unmarked pack item is the bot's twin and MUST be subtracted before any byte compare in a recovery. Recoveries SHALL count by content (marked copies of content H on the hero against records of H already counted as kept or created), so units of a stack are interchangeable and a recovery completes as many as the count explains and retries the rest. A position is vault-side only: it MUST NOT enter the item bytes, the hash, the create key or any compare. A rule of doubt applies: resolve toward the player having the item. Source: v1 section 3.4 and design section 7 (invariant P1).

#### Scenario: Bot gem and a Keep of the same bytes
- **WHEN** the bot carries an unmarked chipped sapphire to sell and a Keep of a vault chipped sapphire with the same bytes is in flight when the process is killed
- **THEN** recovery subtracts the unmarked gem, so the unmarked gem never satisfies the Keep, and the Keep is retried rather than counted done

### Requirement: Reveal triggers and their one-sentence explanations
The shop, affinity control and filter SHALL stay hidden until the first `miss` with reason `nowhere` (event `seen: vault_nowhere`) or the first Andariel kill, whichever comes first, and then open together as three ladder entries (`vaultshop`, `vaultaffinity`, `lootfilter`, group `ui`, teaser `???`). Each trigger has one sentence of word of mouth that SHALL be shown in the unlocks list and behind the `[?]` of the shop sheet, the affinity editor and the filter panel: "It unlocks the first time your vault has no room for a drop, or when you kill Andariel." The reveal SHALL be a card over the gameplay window of the dashboard; it MUST NOT pause the bot, take focus or close a sheet the player has open, and it stays until acknowledged. Before the reveal the page shows tabs, the shelf and drag, and no shop button, affinity control, funnel or price. The cube panel keeps its own entry and trigger ("The cube panel unlocks when your hero finds the Horadric Cube."). Source: user decision B4, 2026-11-28; design section 10.

#### Scenario: Nowhere
- **WHEN** the first drop with nowhere to go is missed
- **THEN** the three entries open together and the overlay card shows the stub text

#### Scenario: Andariel with room left
- **WHEN** Andariel dies and the vault has never missed a drop
- **THEN** the same three entries open, with the Andariel variant of the first sentence pair

### Requirement: The reveal animation and the miss payload
Before the card of a reveal overlay that carries `anim` (data/unlocks/ladder.json: the vault rows and the cube) the dashboard SHALL play a short animation in a layer ABOVE the video toolbar that takes no pointer events: the picture freezes (dims and desaturates), the item that had nowhere to go lifts off its ground position on an arc, hangs with a bob, a short refusal shake and a red mark, and the card fades in at about 3.2 to 3.6 s. Show me flies the item to the target control (the Vault link) and then outlines the controls of the row; Later shrinks it into the `[?]`. A generic variant (an emblem instead of the item) serves the other rows. `prefers-reduced-motion: reduce` replaces all motion by a crossfade of about 0.55 s; a hidden tab skips the intro; Esc during the animation skips to the finished card and Esc on the card is Later. Several pending reveals play one after another (the item lifts for the first, the emblem follows). The animation MUST NOT block input beyond the card, MUST NOT time out the card, never repeats once acknowledged, and a replay from the `[?]` list saves nothing. The intro (freeze, lift, hang) SHALL play AT MOST ONCE per reveal, acknowledged or not: the moment it starts the dashboard records it in the browser (`localStorage`, per reveal id, every access in try/catch) and posts `POST /api/reveals/ack {id, kind: "seen"}`, which marks every open entry of the overlay as intro-seen in the hero's unlock file (`intro_seen`, additive, file version unchanged) WITHOUT acknowledging it (`marked` counts newly marked entries, 0 when repeated; 404 unknown overlay, 409 nothing open, 400 unknown kind; a body without `kind` is the acknowledgement as before) and shows as `intro_seen: true` on the card of `GET /api/reveals`. A still pending reveal whose intro was seen (leaving and re-entering the Live screen, reload, a poll returning it again, tab visibility, resize or rotation, another device, a bot restart) shows only the card and the `[?]`, never the freeze or the flight; Show me and Later still acknowledge it; Replay from the `[?]` list is an explicit action and records nothing. Only one overlay animation runs at a time. A page older than this change never sends `seen` (its ack stays an ack); a bot older than this change would read `seen` as an acknowledgement, so the page checks the reply's `kind`. Source: user bug report 2026-11-30 (card revealonce). Each ladder row has its own overlay by default; the data flag `group_reveals` (data/unlocks/ladder.json, default false) shows the three vault rows as one grouped overlay `vault` instead. The first nowhere miss SHALL send its seen event with a versioned `miss` payload (`v` 1: item name, quality word, footprint `w` x `h` in cells, ground position `x`,`y` and the hero position `heroX`,`heroY` in map subtiles, `hasPos`), stored with the opened rows and shown as `miss` on each pending card of `GET /api/reveals`; the fields are additive, a reader ignores a version it does not know, an older bot sends none and then the item fades in at the hang spot instead of lifting. Source: user approval of the interactive wireframe, 2026-11-29 (card revealanim); the picture projection of the ground spot is U.

#### Scenario: Miss payload
- **WHEN** the first drop with nowhere to go is missed
- **THEN** the pending cards carry `miss` with the item name, quality, footprint and positions, and a bot that sends none leaves the key out

#### Scenario: Separate or grouped
- **WHEN** `group_reveals` is false (the shipped value)
- **THEN** the three rows show as three cards, each acknowledged on its own; with true they show as one card and one acknowledgement

### Requirement: The main-tab filter and its field allowlist
The filter SHALL screen only the main tab's door (chain step 2). One toggle turns the whole filter on or off; OFF keeps the ticks and base choices and passes everything, and the state before the reveal and after it is OFF until the player turns it on. A filtered item is ignored: not walked to, not recorded, not counted as missed, including the spill of a full claimer (question 8 default). The fields the filter MAY use are exactly the allowlist: the item type by rarity grid (gems as a type by grade sub-grid, runes as one row), the BASE ITEM LIST, and the real quality read from the ground without walking (unknown quality passes). The base item list SHALL be grouped slot, weapon family (1-hand, 2-hand, one family per class that has class items), bottom-level type, then Normal, Exceptional and Elite, and every base SHALL carry one state per hero: Default, Keep or Skip, stored in the hero's filter document, which is versioned (version 2). Names and codes come from the item tables the bot loaded, never from a list in code. A group SHALL show the one state of its bases or the word Mixed and carry bulk Keep all, Skip all and Default; the list SHALL collapse and have a search box. An item is kept only when its base row AND its rarity box both say keep, and Default counts as keep. The filter MUST NOT use affix, item level, socket, ethereal, usability or true-name fields, and the editor MUST NOT show any number computed from vault contents or a usability hint. The Always and Never name lists of version 1 are removed: a stored version 1 filter SHALL be migrated on load with its names dropped (never mapped to bases) and the dropped names recorded in a one-time note that the player's next save clears. The compiled rule order is fixed and invisible: skipped bases, unticked cells, default record. Gems and runes (the currency kinds) have no base rows. Source: user decisions B2 and B4, 2026-11-28; the approved wireframe of 2026-11-29 (card vaultfilterbase); design section 8 and section 2 non-goals.

#### Scenario: Unticked magic boots
- **WHEN** the filter is on with "Boots, magic" unticked and a magic pair of boots drops with no claimer
- **THEN** the boots are ignored: no walk, no record, no miss

#### Scenario: Filter off
- **WHEN** the same boots drop with the filter off
- **THEN** they go to the main tab, else to the plain tabs

#### Scenario: A skipped base blocks a rarity that is ticked
- **WHEN** the filter is on with one base set to Skip and "Weapons, magic" ticked, and a magic item of that base drops
- **THEN** it is ignored, whichever class the hero is

#### Scenario: Default and Keep with a ticked rarity
- **WHEN** a base is Default or Keep and its rarity box is ticked
- **THEN** the item is let in; and a Keep base with its rarity box unticked is still ignored

#### Scenario: An old filter with name lists
- **WHEN** the first start reads a version 1 filter with Always and Never names
- **THEN** the names are dropped, the rows, gems and toggle stay, the filter is version 2, and `filter.migrated` lists the dropped names until the next save

#### Scenario: The page and an older bot
- **WHEN** the filter route sends no `bases` (a bot without item tables or an older bot)
- **THEN** the panel shows the grids and the toggle without a base list and still saves

#### Scenario: Refusals
- **WHEN** a PUT names an unknown base, a state other than keep or skip, the removed name lists or filter version 1
- **THEN** it is refused with 400 and typed errors by path and nothing is written

### Requirement: The vault shop spends stash gold only
Tabs, affinity tiers and currency tabs SHALL be bought with the hero's stash gold as player-ordered payments (one `debug paygold` per order, journal first, the `tab` line after payment); prices come from `data/vault/tabs.json`, never from the page, and nothing bought is refundable. This needs the ADR 0029 paragraph (design question 6) before the shop card ships. Source: user decisions B1 to B3, 2026-11-28; design section 9; ADR 0029.

#### Scenario: Restart after payment
- **WHEN** the process dies after the gold was paid and before the `tab` line was written
- **THEN** the journal finishes the order on restart without a second payment

### Requirement: ETHER capacity steps are retired
With tabs on, the vault capacity of `data/vault/capacity.json` (base 400 and its steps) SHALL NOT be read, no step SHALL be sold, and a step a hero already owns SHALL be refunded in full through the existing refund path (`Downgrade`, `docs/ether.md`); ETHER itself stays for meta unlocks (deeper stacks, finer filter fields). This card documents the retirement; no `internal/ether` code changes here. Source: user decision 2026-11-28 on design question 5; design section 6.

#### Scenario: A hero owns two steps
- **WHEN** tabs are switched on for a hero that bought two capacity steps
- **THEN** both are refunded in full, the count capacity is no longer applied and the shelf holds the old records
