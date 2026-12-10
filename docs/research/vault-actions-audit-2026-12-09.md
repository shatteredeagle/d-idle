# Vault page actions and flows: audit and refinement ranking (2026-12-09)

> status: current research (card vaultaudit). Docs only: nothing was run live, no code changed. Scope chosen by the owner 2026-12-09: ACTIONS AND FLOWS of the Vault page. Target: classic 1.14d.
> Tags: V = read in the repo at the file:line named (offline code reading, not run live), U = unverified or inferred. Paths are relative to the repo root. Line numbers are those of origin/main f8358d198.

## 0. Summary

The page has 25 distinct player actions. The mechanics are mostly sound (idempotent order ids, version checks, one confirm above a gold threshold). What is weak is (1) the sentences on refusal, which often name a cause in developer words (knob names, d2d flags) and rarely the fix; (2) the page has no single "your order" strip: gold orders show steps, sell and equip orders show toasts, Keep shows a queue count; (3) the page knows nothing about the hero being parked or away; (4) four loose ends in the numbers and words (stale "next town visit" text on the sell prompt, the "at least" sell price, silently dropped property lines, an Identify all message that cannot tell its causes apart). Two owner suggestions (per-tab Identify/Sell all, Tidy) are in sections 5 and 6; both fit ADR 0036 as manual Orders.

## 1. Facts that shape everything

| Fact | Tag | Source |
|---|---|---|
| Instant orders (gold reveal, instant sale, direct equip) run INSIDE the POST: the reply carries the result; no town visit. | V | `internal/vaultkeep/gold.go:304-330` (settleGold called inline), `sale.go:462-479` (settleSale inline), knobs `loot.vaultSellInstant` 1 and `loot.vaultDirectEquip` 1 in `docs/knobs.md:234-235` |
| Only Keep (take out), free Reveal (scrolls), the legacy queued Sell and the queued Equip wait for the next safe moment in town (`Keeper.Run`, "Call it only at a safe moment in town"). | V | `internal/vaultkeep/keep.go:411-413`, `cmd/d2bot/vaultkeep.go:49-66` (Ready: dead, not in town, panel open, item on cursor) |
| App preset (`d.idle` app) turns `loot.vaultRevealGold`, `loot.vaultEquip`, `loot.vaultSellPrompt` on and starts d2d with `--vault-pay`. Lab and plain `d2bot` runs keep `loot.vaultRevealGold` 0. | V | `internal/apppreset/apppreset.go:9-34`, `docs/knobs.md:233` |
| `loot.vaultRevealMethods` default 4 = Gold only; the free (scroll) route is hidden from the page. So with the gold knob off, the page offers NO way to identify at all. | V | `docs/knobs.md:238`, `internal/watch/web/vault-logic.js:306-327` |
| `bot.lootShadow` default 1: the loot-rules shadow is STILL ON in the app, log only ("loot shadow: ..." lines, `/api/lootrules/shadow`); it never changes what the bot does. | V | `internal/env/tuning_bot.go:255-257`, `cmd/d2bot/lootshadowwire.go:8-20` |
| Offline finding of the shadow: the SELL stage disagrees with the rules engine on 250 of 840 decisions (rules say keep, today's code sells). Not measured live. | V (doc) / U (live) | `docs/lootrules.md:242` |
| Any successful (status < 400) non-GET request counts as a player action and unparks the hero (play-time cap); only onboarding, policy preview and reveals-ack are quiet. A vault POST (including the read-only `sellquote`) therefore unparks. | V | `internal/watch/playcapapi.go:20-22, 81-103` |
| The vault code (`internal/vaultkeep`, `internal/watch/vault*.go`, `vault*.js`, `vault.json`) has no reference to `playcap`, "parked" or "Resume". | V | grep, no hit |

## 2. The action table

Taps count from the Vault page with the item list showing. "Sheet" = a modal confirm. States shown = what the page draws while the order runs.

| # | Action | Entry | Taps / screens | Confirms | States shown | Failure messages (where from) | Issues |
|---|---|---|---|---|---|---|---|
| 1 | Reveal one (gold) | item sheet "Identify for N gold"; bar | 2 (item, button); 3 if cost >= `loot.vaultRevealGoldConfirm` (2,000 gold) | arm-twice button text "Pay N gold? Press again" (`vault.js:1270-1277`) or bar confirm "Yes, pay it" (`vault.js:1279-1285`) | order chip with steps Queued, Paid, Identified, Partial, Failed, Cancelled (`vault.json:509-540`, `vault.js:444-470`); shown 8 s after end then dismissable | server sentences in `gold.go:87-90, 168, 287-289, 300`, e.g. "reveal paid in gold is off (loot.vaultRevealGold is 0)", "this d2d build cannot take the gold (start it with --vault-pay)", "short of gold: one reveal costs X gold, the stash holds Y" | Knob and flag names in player text; two different confirm UIs for the same step (item button arms twice, bar uses Yes/Back); "short of gold" gives the gap only in the first (V `gold.go:168`) |
| 2 | Reveal selected / Reveal filtered (bar) | select mode then bar; or filter then bar | 3 | as 1 | as 1; "{n} skipped" list with a reason each (`bar.go:158-177`) | `refusals` in `vault.json:210-246`; bar `why` lines | Per-filter works already (title says "in this filter"); a filter over 150 sealed items is capped at 150 per order (`bar.go:21`) with the rest only in the "skipped" fold |
| 3 | Identify all | always visible button, confirm sheet, then one order `scope all_unrevealed` | 2 (button, "Identify K") | sheet shows count, cost, stash after (`vault.js:1241-1256`) | same order chip; toast `identifyAllSkipped` for undecodable | `identifyAllOff` "Identify all is not available: paying for reveals in gold is switched off." (`vault.json:550`); `identifyAllBar`; `identifyAllRunning`; `goldShort` | Message cannot tell its causes apart (section 4, item 1); cap 150 not applied to the scope order (V `gold.go:208`, `!all`), so one tap may pay thousands of gold: the sheet is the only guard |
| 4 | Reveal by scroll / Ether | hidden unless `loot.vaultRevealMethods` has bit 1 or 2 | 2-3 | none | queued flag on the row; "queued for next town visit" | `ReasonNoScroll` "no scroll; buy on request" (`reveal.go:39`); `identifyAllBar` "reveals with scrolls, not gold" | Dead path in the default setup; "buy on request" has no Buy button in the same view (the inventory page has `buyB`, `vault.js:1330-1334`) |
| 5 | Equip (one item) | item sheet Equip; compare chip | 1 if the slot is empty; 2 for a swap or ring (the sheet is the confirm) (`vault.js:1396-1420`) | sheet only for swap/ring | worn-per-piece toast words `equipWornWords` (`vault-logic.js:496-519`); queued legacy order shows "waiting for town" + "Do it now" + Cancel (`vault.js:1471-1481`, `equip.go:533`) | `ReasonEqReveal` "Reveal it first (Gold): the game will not wear an unidentified item", `ReasonEqOff` "one-tap Equip is switched off (loot.vaultEquip 0, ...)" (`equip.go:36`), `ReasonNoRoom` (`equip.go:116`), `ReasonMercOff` "needs the fork build with item merc-equip" (`equipmerc.go:34`) | Equip of an unidentified item is refused after the tap; the button could say "Identify first" up front. Jargon in `ReasonEqOff`, `ReasonMercOff`. Fight/away: direct equip needs no town (V `equipdirect.go`, knob `loot.vaultDirectEquip` text says "the hero may be fighting") but a fight-time swap of armor mid-combat is U for safety |
| 6 | Wear set (2 to 12 pieces) | select mode, Wear set | 2 | one confirm in the sheet (`vault.js:135, 1291`) | per-piece result toast | `wearSetMax` when over 12 | Result says how many refused, the first reason only (`vault.js:1146-1149`) |
| 7 | Sell (instant, selection) | select, Sell; or item sheet | 2; 3 (sheet) at `loot.vaultSellConfirm` 2,000 gold or more | quote first (`/api/vault/sellquote`), sheet "Sell N for G gold. Stash after" (`vault.js:1186-1240`) | toast "Sold N items for G gold. Stash gold: S", partial adds "k not sold: why" (`vault.json:458-459`) | `sellWhyWords` list (`vault.json:439-449`): queued, selling, pinned, state, gone, missing, busy, price, room; server `ReasonSaleOff`, `ReasonSaleNoFlag` (`sale.go:42-45`) | The quote call itself unparks the hero (section 1). "do not fit in the stash" gives no number or fix (stash cap 2,500,000 is in `sellInstantRoom` but not in `room`). Item sold at once with no undo (see Undo below) |
| 8 | Sell all | always visible, two taps; arm text "Tap again to sell N items for G gold (stash S -> A)" (`vault.json:563-566`) | 2, no sheet | arm-twice | button states armed, busy; toast; an idempotent order id per press (`vault.js:595`) | `sellAllNothing`; refusal `scope` | "queue for your next town visit" variant still exists for old d2d (`sellAllArmQueue`); a whole-vault sale has no per-tab form (section 5) |
| 9 | Sell prompt (Needs you row) | Glance row "Short by N gold ... sell M vault items?" `[Sell them] [Not now]` (`cmd/d2bot/vaultkeep.go:257-267`) | 1 | none | none: the row vanishes | any refusal is lost (a Needs-you verb has no toast) | Body is `{"ids","confirm":true}` with no `ack`: when the offered sale is worth `loot.vaultSellConfirm` (2,000) or more, `SellNow` answers `confirm` "this adds N gold to your stash: confirm it" (V `sale.go:459-464`) and the row did nothing visible. Sub text still says "the hero sells them at the vendor on the next town visit" (stale since instant sale, V `vaultkeep.go:261`) |
| 10 | Keep (take out), now or queued | item sheet, bar, selection | 1-2 | none | row flags queued, creating, done; "Keep now" asks for a trip (`vault.js:1180, 1315-1320`) | Keep refusals use the server sentence (`REAL` route list, `vault.js:1105, 1143`): "the stash is full: free space or upgrade", "the backpack is full", "the hero is dead", `ReasonTwin` (`keep.go:636`), "this d2d build has no vault verbs (start it with --vault-verbs)" | Waiting reason shown in the Needs row only (`k.NeedsText()`); not on the item row. `ReasonTwin` contradicts ADR 0036 item 8 (a hero that picked up and holds the twin blocks the player's Keep; section 4 item 7) |
| 11 | Pin / Unpin | item sheet, selection | 1 | none | pin flag | `pincap` "The pin limit is reached; unpin something first." | Good: cause and fix in one sentence |
| 12 | Discard (trash) | selection, Discard | 2 sheets-worth: one sheet; typed count above 10 items (`vault.js:1317-1337`) | sheet with count; typed number above ten | toast "Discarded N. The archive keeps a copy." | `confirm`, `ids` | OK. No restore button for the archive (U: archive is on disk only) |
| 13 | Cancel queued (reveal/sell/keep) | row "Cancel" | 1 | none | toast | `state` "That item is no longer in the vault list." | Cause only |
| 14 | Carry / Stow charm | item sheet | 1 | none | toast; "Carried" chips | `ReasonCarry*` (`carry.go:27-30`): "Reveal it first (Gold)...", "carrying is off: the vault is off, this is a measured run, or the bot has no hand" | Three causes in one sentence; no way to tell which applies |
| 15 | Move between tabs, reorder tabs | drag, keyboard `keyReorder` | 1 gesture | none | server answer redrawn | `stale`, `overlap`, `tab_full`, `slot`, `footprint`, `shelf` (`vault.json:238-248`) | Messages are specific and mostly say what to do: the best set on the page. `shelf` has no final full stop (V `vault.json:244`) |
| 16 | Cube Combine / recipes | cube tab, recipe book (`vault-cube.js`, `vault-recipes.js`) | 2-3 | Combine press | pending line "press Combine again to see the result" | `nocube` "The cube unlocks when your hero finds the Horadric Cube.", `cannot_yet` "The cube cannot do this one yet" (no reason), `norecipe` "Nothing happens." | `cannot_yet` and `norecipe` name nothing. Not audited deeper (U) |
| 17 | Vault shop (tabs, affinities, currency tabs, caps) | shop sheet (`vault-shop.js`) | 2 + "Tap again to confirm the price" | arm-twice | "Paying from the stash...", `pending` ("press the same button again ... never pays twice") | `broke`, `reserve` "The stash must keep the bot's gold for potions, repairs and the merc.", `measured`, `locked` (`vault.json:639-662`) | `broke`/`reserve` give no number (how much is missing, how much is reserved). `locked` "not open yet" names no condition |
| 18 | Main-tab filter | shop sheet panel | 3+ | none | `lootfilter` help | `invalid`, `seq` | OK |
| 19 | Capacity Ether steps | Ether sheets | 2 | sheet | read-back | `insufficient`, `in-use` "discard {over} first" | Retired by the tabs design (`docs/vault.md` banner); dead UI unless tabs off (U) |
| 20 | Compare chip | item sheet | 1 | none | blocks or `cmpMercNo` words | `cmpNoData` "Could not read what is worn right now." | cause only, no fix |
| 21 | Buy scroll | `buyB` (inventory route) | 1 | none | toast | `okBuy` | Not in the default vault view |
| 22 | Open the item detail | tap | 1 | none | tooltip (`inventory-tip.js`) | none | tooltip issues in section 4 (a) (b) |
| 23 | Cancel gold order | order chip "Cancel (before it is paid)" | 1 | none | `cancelled` | `r.error` | Only before the payment; the order mostly runs inside the POST, so the window is tiny (V section 1) |
| 24 | Dismiss ended order chip | chip "x" | 1 | none | gone | none | fine |
| 25 | Restore from vault ("Take out") | = Keep (#10) | | | | | There is no separate restore verb; the loadout words (Wear set) use Equip |

Undo: none of Sell, Discard, Keep, Equip, Reveal has an undo; Discard keeps an archive copy on disk (V `vault.json:208`), sold records leave the vault and the gold is in the stash. The page says so for Discard only. Double tap: Sell all carries an idempotent `orderId` (V `vault.js:595`); instant Sell uses a reserved quote version so a repeat finds the records gone (V `sale.go:483-504`); Reveal gold: a repeat press during an active order settles it (V `gold.go:211-214`); Keep: `Already` result (V `keep.go:261-266`). The page disables the button on press for the sheets (V `vault.js:1237, 1337`) but not for the arm-twice buttons (second tap is the confirm by design).

Away from town / in a fight: instant reveal, sale and equip need only the game connection, not town (V section 1); Keep and legacy orders wait. The page does not say which of its orders wait for town and which do not (see item 2 below).

## 3. Failure map: the refusal codes you listed

| Case | Where it comes from | What the player reads | Cause named | Fix named |
|---|---|---|---|---|
| unsupported (old d2d) | `ReasonVerbs` `keep.go:35`; `ReasonGoldNoFlag` `gold.go:90`; `ReasonSaleNoFlag` `sale.go:44` | "this d2d build has no vault verbs (start it with --vault-verbs)" | yes, in developer words | flag name only, no "restart the launcher" for the app user |
| not in town | `keepReady` "not in town" (`vaultkeep.go:58`) | Keep: the item queues, nothing refuses (V `keep.go:247-249`). Needs row only when stuck | yes | no (and "will arrive at your next town visit" is on the row) |
| stash short (gold reveal) | `gold.go:168, 287, 289` | "short of gold: one reveal costs X gold, the stash holds Y" | yes with numbers | no ("earn Z more or select fewer") |
| stash full (Keep) | `ReasonStashFull` | "the stash is full: free space or upgrade" | yes | yes (generic) |
| sealed (nosealed) | `ReasonNoSealed` `reveal.go:43` | "the vault holds no affixes for this item and the game could not decode them just now: try again in game" | yes, but "sealed" itself is never explained | yes ("try again in game"), vague |
| measured run | `ReasonGoldMeasured`, `ReasonSaleMeasured`, equip off text | "never done in a measured run" | yes (lab word) | n/a: a player never sees a measured run; a lab operator does |
| needs --vault-pay | `ReasonGoldNoFlag` | quoted above | yes | yes for a lab operator; wrong audience for the app |
| order timeout | no timeout: unanswered payment stays `queued` and "is tried again at the next step" (`gold.go:405`) | order chip stays on "Queued" with the note | partly | no deadline, no "Check again" button, no age on the chip |
| hero dead | `ReasonDead` (Keep) | "the hero is dead; Keep works again once it is alive and in town" | yes | yes. Gold reveal, sale and direct equip do not test death at all (V `gold.go:196-215`: no Ready call) so they may run on a dead hero (U whether the verbs refuse) |
| hero parked by the play-time cap | nothing | silence | no | no. The hero idles in town (V `playcap.go:1-3`), so Keep orders can run (U that `Run` is not skipped while parked); a successful tap unparks (V `playcapapi.go:81-103`), so the page never needs a "Resume" button, but it never says the tap just resumed the hero either |

## 4. Findings against today's data (a), (b), (c) and loose ends

1. **Identify all "not available: switched off" (owner complaint).** `identifyAllPlan` (`vault-logic.js:326`) falls through to `T.identifyAllOff` whenever `g.on` is false with no `g.why`. `GoldFacts.On` is `goldOn() && !measured()` (V `gold.go:517`), so three different causes (knob 0, a measured run, no payer wired) show the identical sentence, and none says what to do. In the default lab setup (`loot.vaultRevealGold` 0 and `loot.vaultRevealMethods` 4) the page offers no identify route at all: this is the whole page's most visible dead end. The app preset fixes it for the app only.
2. **Jargon in refusal text (V).** Knob and flag names appear in player-facing sentences: `gold.go:87` (loot.vaultRevealGold), `gold.go:90` and `sale.go:44` (--vault-pay, devp20), `equip.go:36` (loot.vaultEquip), `keep.go:35, 41`, `carry.go:30`. They reach the page unchanged (`vault.js:1143`, `say()` prefers `x.error`).
3. **Route-guard style refusals on Keep:** `vault.js:1105, 1143` shows the server sentence verbatim for keep, reveal, sell, cancel, equip; the other routes use the short table. So the best-worded set (tabs, `vault.json`) is not used for the worst-worded (vaultkeep reasons).
4. **(a) Tooltip lines.** `+0 to Life` was fixed (#2611) by dropping `val == 0` stats (V `internal/data/statdesc.go:40-43`). The same `StatLines` path still has these properties, read from the code only (no real item run, so U on game wording):
   - Per level (descfuncs 6-10): printed as "+0.125 per level" style text built here (`statdesc.go:166-178`). The game shows the value computed for the hero's level with "(Based on Character Level)"; the page cannot know the level of a vaulted item's owner, and the file comment says "U: the game multiplies by the character level". The words differ from the game.
   - Descfuncs the switch does not know return "" and the line vanishes with no mark: 11 (repair durability per N seconds), 17-18, 22-23 (versus monster type), 25, 26, 29. A magic item with only such lines shows an incomplete tooltip that looks complete; the page's "Magic properties are not read on this backend" note (`inventory-tip.js:54-56`) appears only when there are NO lines at all.
   - Class skills (13), skill tabs (14): string keys are U in the code comment (`statdesc.go:17, 158-166`).
   - Negative values choose the negative string but still print the sign (`statLine`, `signedInt(val)`), so a negative-string stat can read twice negative (U, depends on the table text).
   - Charges (24) use `val&255` and `val>>8`: correct per the 1.14 packing (I know this layout from the stat tables, U in this repo).
   - Aura (16) and chance-to-cast (15): shapes match the usual strings; U.
   - A zero-valued stat that carries its meaning in the PARAM (for instance a skill-granting stat whose value is a level) would be dropped by the `val == 0` filter: U, no instance found.
5. **(b) "Sells for at least 530 gold" on a rare Hard Leather Armor ilvl 6.** The page's number is `ItemBase.SellPrice` with `Defence` unset and no affix cost (V `cmd/d2bot/vaulttip.go:46-48`, `internal/data/price.go:1-8, 45-70`). The engine's rule, verified against game.exe on 100,000 cases (`docs/research/price-trace.md`, V there): sell = cost / 2, times 1/4 if ethereal, times 1/4 for a class-restricted item, plus, only when identified, the quality extras (affix cost for magic, rare, crafted; set and unique multipliers), capped at the vendor max buy. So 530 = half the base cost, i.e. a base cost of 1,060 (U that 1,060 is the items.txt cost; `docs/sme/economy-data.md:62` lists 1,060 for the item). Two real problems: (i) `Defence` 0 means "base maximum is taken", so an armor rolled below the maximum defence is priced too high by up to the roll gap: "at least" is not always a lower bound (V `price.go:6`, `priceBase` lines 29-36); (ii) "Sells for N" is shown as exact for normal and superior, and for any unidentified item, but a superior item carries enhanced defence, so it is exact only at maximum roll (U). The accurate number exists: the instant sale asks the engine's own price (`/api/vault/sellquote`), so the tooltip and the Sell confirm can disagree, by thousands for a rare. Fix: show "Base price only, N" on identified rare, set, unique and crafted; or fetch the quote for the open item.
6. **(c) "Resume"/parked state.** No vault code names it (section 1). Vault orders do not stall while parked, but the page shows no parked banner, and a vault tap unparks the hero without telling the player so. `sellquote` (read-only) unparks too; adding it to `playCapQuiet` is one line but changes the owner's definition of "player action" (owner question).
7. **Hero's own pickup vs the vault (ADR 0036 item 8).** Shadow mode is ON and log only, so today's bot code decides what the hero picks up and sells. The ADR says the hero may pick up and sell its copy of a vault-recorded drop. I found no code that stops that, so nothing keeps the hero from selling wearable boots that the vault holds as "keep" for the player (consistent with the ADR). The cost is in Keep: `ReasonTwin` (V `keep.go:636`) refuses the player's take-out "an identical item is already on your hero", and the sentence says to check the stash first, which is the opposite of the ADR's intent. U: how often this fires; the lines `rules=keep today=sell` are in the bot log of a run, not in the repo, so I did not count them.
8. **Needs-you sell prompt** (section 2 #9): stale sub text and the missing `ack` above 2,000 gold.
9. **Gold orders and a dead or absent game.** `EnqueueRevealGold` tests knob, measured, store and ids, not the game or the hero's life (V `gold.go:197-215`). With the game down the order stays `queued` ("the payment is not confirmed yet; it is settled again at the next step", `gold.go:319`) and the page keeps the Cancel button: a quiet stall with no age shown.

## 5. Owner suggestions folded in

### 5.1 Per-tab Identify all and Sell all

| Piece | State | Tag |
|---|---|---|
| Reveal bar | already filter-scoped: its count, cost and ids are "the filtered records" (`vaultapi_gold.go:53`, `vault.json:509`); an open tab is a filter value (U that the tab id is a filter field; the "All tabs" chip and per-tab `used` counts suggest it, `vault.json:` tabs block) | V / U |
| Gold order scopes | `ids` (max 150, `bulkid.GoldMax`) or `all_unrevealed` (whole vault); no tab scope (`vaultapi.go:1096, 1210`) | V |
| Sell scopes | `ids` or `all_sellable` (whole vault); no tab scope (`vaultapi.go:1096, 1300`) | V |
| Page | Identify all and Sell all are always the whole vault ("the filter, search and selection never matter", `vault-logic.js:309-312, 340-343`) | V |

Design: add `scope: "tab"` with `tab: <id>` to both routes; the bot lists the records of that tab itself at run time, as it does for the whole vault. The buttons read "Identify all in Main (N)" and "Sell all in Gems (N)" while a tab is open, and the whole-vault versions stay under the "All tabs" view. Both stay player Orders (ADR 0036 item 2). Size M (two server scopes, two plan functions, string table, DOM goldens `vault_identall`, `vault_sellall`). It also removes the 150 cap surprise: the scope order lists records itself.

### 5.2 Tidy (sweep, resort) and the ADR 0036 constraint

What exists (V):
- Tabs: `data/vault/tabs.json`: 8 by 12 grid, start tabs Main plus 3 plain, rows `weapons, body, helms, shields, gloves, boots, belts, rings, amulets, charms, jewels, gems, runes, other` and rarity map; gems and runes stack (depth 5).
- Placement at record time: the chain claimers (affinity tabs, currency tabs), then the main-tab filter door, then main and plain tabs in the player's order, else NOWHERE (a counted miss, nothing sold or trimmed) (`docs/contracts/vault-tabs.md:27-50`).
- A move verb: `POST /api/vault/move` with the page's version, 1 to 40 moves per call, all or none, error `stale` on a changed vault (`vault.json:238-247`, `vaultapi_tabs.go:273`, `vault-logic.js:574`). So items in the wrong tab CAN be moved today, by hand.
- Sort keys exist for the list only: Newest, Oldest, Quality, Item level, Value, Name (`vault.json:37-45`); the grid has no sort.
- The placer is deterministic ("the same input gives the same place", V contract line 34), so the planner can be dry-run.

What a one-tap Tidy would need (not built): a server planner that for each record decides its claimer tab by the same chain, orders by (tab kind, type, quality, ilvl, name), packs by footprint with the existing placer into the 8 by 12 grids, and returns a move plan; the page sends it in chunks of 40 against one version (a stale answer restarts the plan); a preview sheet "Moves N items; nothing is sold or discarded"; a toast with the count; an undo is the same plan in reverse (the plan keeps old `at`). The "Old vault" shelf can only be drained into a tab (V `shelf` refusal), so Tidy places shelf items first. Risks: a Tidy with no room anywhere leaves items put; pinned and queued records keep their pins (V contract "keeps every pin, queue and flag").

Size: S for a "send to matching tab" button (only claimer routing, no resort); M for Tidy with resort and pack; L if it also repacks stacks. Manual Tidy and per-tab actions are the player's Orders and are allowed now. An AUTOMATIC sweep (the vault tidying itself) is an earned automation under ADR 0036 ("vault auto-sort and auto-sell", off in player runs until unlocked). Where it would sit: `data/unlocks/automations.json` (schema `unlock.automations/1`, today two rows `auto_equip`, `auto_quests`, each with a `feat` and `knobs`). Proposed row, not decided: `auto_vault_tidy`, title "Vault tidy", knob `vault.tidyAuto` 1, feat for the owner to pick, for example `{"kind":"boss_killed","boss":"andariel","difficulty":0}` (a first-act clear) or a hero-level feat. Owner question 1 below.

## 6. Top 10 refinements, ranked by player impact

Impact = how many players hit it and how bad. Size: S under 40 lines, M under 200, L more.

| Rank | Refinement | Fixes | Size |
|---|---|---|---|
| 1 | Cause plus fix for every refusal, in plain words, one table; strip knob and flag names from player-facing text; split the Identify all "switched off" sentence by cause (knob off, lab run, no payer) | complaint about cause-only messages; findings 1, 2, 3 | M |
| 2 | One "Your orders" strip for every order kind (Keep, legacy Sell, Equip, gold reveal, sale) with the five states queued, running, done, failed, waiting-for-town, each with the reason it waits and an age | section 2 states column; finding 9 | M |
| 3 | Parked and away awareness: a banner "The hero is parked / out of town: these orders wait, these do not" and the sentence "this tap resumes the hero"; decide whether `sellquote` counts as an action | finding 6, section 3 | S/M |
| 4 | Per-tab Identify all and Sell all (scope `tab`) | owner suggestion 1 | M |
| 5 | Manual Tidy (route items to the tab they belong in, resort, pack) as a previewed Order; automatic sweep as an unlock row | owner suggestion 2 | M (manual), S (unlock row) |
| 6 | Fix the Sell prompt Needs row: send `ack` or open the quote sheet, update the stale "next town visit" text, show the refusal | section 2 #9 | S |
| 7 | Sell price honesty: "Base price only" on identified rare+ and a quote on open; use real defence for armor | finding 5 | S/M |
| 8 | Tooltip: mark skipped property lines ("n more lines not shown") instead of dropping silently; reword per-level lines to the game's "(Based on Character Level)" | finding 4 (a) | M |
| 9 | `ReasonTwin` versus ADR 0036 item 8: let Keep proceed when the twin is the hero's own pickup, or say what to do ("sell or stash the other one first") | finding 7 | S/M |
| 10 | Undo and same-flow confirms: one confirm UI for gold reveal (today arm-twice on the item, Yes/Back on the bar), numbers on "stash short" and "do not fit", Cancel only while it can still cancel | table rows 1, 7, 17, 23 | S |

### Fix cards (at most four, all ship ON)

| Card | Title | Owns | Size | Covers |
|---|---|---|---|---|
| A (vaultwords) | Vault refusals say cause and fix in plain words | `internal/watch/web/vault.json`, `internal/watch/web/vault-logic.js`, `internal/vaultkeep/{gold,sale,equip,carry,keep}.go` (reason constants), DOM goldens `internal/watch/testdata/itemactions/*`, `vault_identall.mjs`, `vault_sell.mjs` | M | ranks 1, 6, 10 |
| B (vaultorders) | Vault orders strip and parked/away banner | `internal/watch/web/vault.js`, `vault-logic.js`, `vault.json`, `internal/watch/vaultapi.go` (order view), `cmd/d2bot/vaultkeep.go` | M | ranks 2, 3 |
| C (vaulttab) | Per-tab Identify all and Sell all, manual Tidy | `internal/watch/vaultapi*.go`, `internal/vaultkeep/{gold,sellall}.go`, `internal/bulkid/bar.go`, `internal/vault/tabs.go` (planner), `vault.js`, goldens | M to L (split Tidy if over 400 lines) | ranks 4, 5 |
| D (vaulttip) | Honest sell price and tooltip lines | `cmd/d2bot/vaulttip.go`, `internal/data/statdesc.go`, `internal/data/statdesc_test.go`, `inventory-tip.js`, `vaulttip` goldens | M | ranks 7, 8; rank 9 goes in A or the owner's call |

## 7. Quick wins (one-line string or logic fixes)

1. `vault.json:550` `identifyAllOff`: replace with a per-cause table keyed by a `why` code from `GoldFacts` (knob / lab / no payer). Minimal: "Identify all is off in this setup. In the d.idle app it is on; in a lab run set loot.vaultRevealGold to 1." (one line; names the fix for the person who sees it).
2. `gold.go:87-90`, `sale.go:42-45`, `equip.go:36`, `keep.go:35` (V): add a plain version to each reason (cause and fix) and keep the knob text for the log line only.
3. `cmd/d2bot/vaultkeep.go:261`: change the Sub text "the hero sells them at the vendor on the next town visit" to "the stash gets the gold now"; add `"ack": true` to the row's body when the quote was shown there (one line).
4. `vault.json` `sellWhyWords.room`: "{n} do not fit in the stash" to "{n} do not fit: the stash holds at most 2,500,000 gold" (the number is already in `sellInstantRoom`).
5. `vault.json` `tabs`/`shelf` refusal: add the final full stop (`vault.json:244`).
6. `vault.json` cube `norecipe` "Nothing happens." to "These items make nothing together: check the recipe book."; `cannot_yet` add the reason (U which reason).
7. `vault.json:418` `revealNote`, `goldShort` and the shop `broke`/`reserve`: add the gap ("N more gold needed", "the stash keeps N for potions, repairs and the merc"): the number is already known where the message is built (`gold.go:168`).
8. `inventory-tip.js:62`: "Sells for at least" to "Base price N gold (affixes add to it)" for identified magic and above (one condition; the `exact` test already exists).
9. `playCapQuiet` (`playcapapi.go:22`): add `/api/vault/sellquote` if the owner agrees a quote is not a player action (one string).

## 8. Questions for the owner (max 5)

1. **Tidy and sweep.** Ship the manual Tidy (an Order) now and put the automatic sweep behind an unlock row `auto_vault_tidy` (ADR 0036). Options: (a) manual now, auto behind a boss feat (recommended; the shape matches `auto_equip`); (b) manual only, no auto sweep; (c) both off until a later wave. Which feat opens the auto sweep?
2. **Identify all when gold is off.** In the d.idle app the preset turns gold reveal on; in lab and plain runs the page has no identify route. Options: (a) keep as is, only fix the sentence (recommended, quick win 1); (b) also show the free scroll route in lab runs; (c) make the page default `loot.vaultRevealGold` on outside measured runs.
3. **Does a vault tap unpark the hero?** Today every successful vault POST does, including the read-only Sell quote. Options: (a) keep, and say so on the page (recommended); (b) quotes and other reads do not unpark; (c) only orders unpark.
4. **Twin refusal on Keep.** The hero may pick up and sell its own copy (ADR 0036 item 8), but Keep refuses when an identical item is on the hero. Options: (a) allow Keep and accept two copies (recommended, fits "double gold is accepted"); (b) keep the refusal but say "put the other one in the stash first"; (c) leave.
5. **Sell price on the tooltip.** Options: (a) "Base price only" label for rare and better (recommended, quick win 8); (b) fetch the engine quote on open and show the real number; (c) hide the price on rare and better until sale time.

## 9. What I could not check

- No live run: every V above is a code or doc read, not a run. How the sell stage's 250 of 840 disagreements show in a live bot log (the `rules=keep today=sell` lines) is U: the log is not in the repo.
- The game wording of per-level lines, class-skill and skill-tab keys, and the exact items.txt cost of Hard Leather Armor (the 1,060 figure) need a real tables read on the worker host.
- Whether `Keeper.Run` is skipped while the hero is parked is U (the play-time cap parks the bot; the vault step was not traced).
- Whether the tab id is part of the Reveal bar filter (per-tab Identify already working through the bar) needs a page read in a browser; DOM goldens were not run.
