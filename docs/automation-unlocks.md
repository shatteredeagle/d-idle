# Earned automation (ADR 0036, 0.1.6)

> status: current. Decision record: [ADR 0036](adr/0036-idle-vs-play-balance.md) item 5.

The packaged app starts every hero with the player's choices manual. Four automations are earned (ADR 0046: three grant rows and one buy row); all ship in the build and wait behind an unlock (owner decisions 2026-12-09); a fourth, Mercenary care, was added 2026-12-10.

| Automation (id) | Knobs it lays | Hero unlock | Account unlock |
|---|---|---|---|
| Auto-equip (`auto_equip`) | `resource.gearDecisions` (1) | Baal killed on Nightmare | the same feat counting 3 (softcore hero 1, hardcore hero 2) |
| Quest auto-start (`auto_quests`) | `quests.autoAll` (1), `quests.autoGapMin` (10), `quests.autoDayCap` (24) | Andariel killed on Normal (ADR 0040 accepted, owner 2026-12-27; data changed by card andyquest, was Baal on Normal) | the same feat counting 3 (softcore hero 1, hardcore hero 2) |
| Vault tidy (`auto_vault_tidy`) | `loot.vaultTidyAuto` (1) | a BUY row (ADR 0046 item 5): Andariel killed on Normal opens it for every hero; it is on after a purchase (gold for the hero, Ether for the account; spenders are card ladderspend, prices are placeholders) | opened by the same feat counting 3 |
| Mercenary care (`auto_merc`) | `merc.auto` (1), `merc.revivePursePct` (50) | Andariel killed on Normal (U: the quest word, see below) | the same feat counting 3 (softcore hero 1, hardcore hero 2) |

One exception to "quest Start is the player's" (owner 2026-12-10, ADR 0036 item 2): the Act 3 to 4 hop (`act3_done`, "Take the red portal to Act 4") is automatic after the character's first Mephisto kill (policy `firstKill`), shown on the board, never taken while farming Mephisto. It needs no unlock; all other hops and Start taps stay the player's unless `auto_quests` is earned.

Points from the plan or the class default plan (`resource.pointsDecisions`), vault gold and the other "always automatic" items of ADR 0036 item 1 stay in the app preset. Once unlocked, each automation is a per-hero switch in Settings, Automation, default On.

## Where things live
- Catalog (data): `data/unlocks/automations.json`; engine `internal/automation`. N (3) is `account_heroes` there.
- Account ledger: `<data dir>/account-feats.jsonl`, one JSON line per hero and feat, append-only, written by the bot the first time it sees the feat (live quest words, and a scan of every `.d2s` in the save dir every 30 s). A deleted hero stays in the ledger. A hardcore hero counts `hardcore_weight` (2, in the catalog) toward N and a softcore hero 1, so one hardcore plus one softcore hero unlock the account; the hero's own unlock is unaffected. The line records `hardcore: true` for a hardcore hero; a line without the field (written before this rule) counts as softcore. The options text reads "2 of 3 (hardcore counts double)".
- Per-hero switches: `<instance state dir>/automation.json` (the list of switched-off ids).
- Feat detection: `quest.BaalDead` (the Eve of Destruction word per difficulty) on save or memory evidence, never a proxy. U: not checked against a character that really killed Baal (docs/diffready.md names the same live check).
- Lab, Proving Ground and measured runs (`D2BOT_RUN`, `D2BOT_GEAR=bot`) never use the gate; they keep their own stand-in knobs (row `app.preset-fresh-andariel` lays the preset plus every unlock).
- `DIDLE_DEV=1` unlocks every automation for the process and writes nothing to the ledger.
- `release/features.json` marks the three features `unlock`; `effcfg --app` lists them as locked by default.

## Vault tidy (card vaulttab)
The player's own Tidy button on the Vault page is an Order and needs no unlock: one press plans (`POST /api/vault/tidy`, only to get the version; owner decision 2026-12-10, no preview or confirm step), moves every item to the tab the record-time placement chain would give it, sorts each tab (type row, rarity with unique first, item level high first, name) and commits ONE all-or-none move batch against the previewed version (a changed vault answers `stale` and moves nothing). It never sells, discards or reveals; a second run moves nothing; an item with no room stays where it is and is listed. The automatic version (`loot.vaultTidyAuto`) runs the same plan from `Keeper.Run` at a safe town visit, only when the vault changed since the last plan, never in a fight and never in a measured run (`D2BOT_RUN`).

## Mercenary care (card mercplayer, owner 2026-12-10)
Until the Andariel kill the mercenary is the player's (`merc.auto` 0 in the app preset, `apppreset.DIdleTuning`): the bot does not hire (Acts 2, 3, 5, the Lut Gholein swap, the legacy chore), rehire or revive by itself, and the gold-farm detour for a merc stays off. The player's own Revive button (`POST /api/merc/revive`) works as before and ignores the bot's caps (the share below and the quest spend cap). The free Rogue is a quest reward the hero plays (owner 2026-12-14, amends the 2026-12-10 rule): the bot claims it by itself in the Encampment once Blood Raven is dead on Normal, whatever `merc.auto` says. Until it has, the needs list shows `merc:claim` "Take her" (`POST /api/merc/claim`); the order is still honoured and spent by the claim steps. A hero that already employs a merc keeps him, nothing dismisses him (the game has no dismiss; owner option B, no grandfathering).
`auto_merc` lays `merc.auto` 1 and `merc.revivePursePct` 50: an AUTOMATIC revive is refused while its price is more than that share of the gold held (`ReasonPurse`). Lab and measured runs keep `merc.auto` 1 and the share at 0 (no limit), so the G rows do not change; the row `app.preset-fresh-andariel` lays both. The feat reads `quest.BossDead` (Andariel: the Sisters to the Slaughter word Done or its reward-pending bit, which the kill sets). U: that word was not read against a character that killed Andariel (same live check as the Baal word). The validator takes any boss with a kill word (`quest.BossQuest`: baal, andariel).
Not built (spec cards 2 to 4, 7 and 9): the `merc:dead` and `merc:hire` rows, the player Hire route and the hire window reader, the tapper rows, the buy-best auto hire (`auto_merc_hire`, unlock point is the Duriel kill, a later card). With `merc.auto` 1 the bot's own hire steps run as they always did; the spec's "hire stays manual after the unlock" (section 3.3) needs the `merc.autoHire` card. The claim order does not send the hero home by itself (no errand trip yet): it acts when the hero is in the Rogue Encampment or the campaign step walks there.

auto_merc word check (card mercplayer2): the unlock fires on Done or reward-pending (`quest.BossDead`, internal/quest/baaldone.go), the same predicate as the Act 2 hop: `QuestDone || Stage >= StageCleared` (internal/task/act1.go:343), where Cleared is Started plus the pending bit (cmd/d2bot/task.go:233-234). V read, not run on a saved Andariel kill.

## Rows, kinds and the tree (ADR 0046, card ladderkinds)
Every row of `data/unlocks/automations.json` is a node of the tech tree. New keys per row (all strict: `Parse` rejects what is wrong):
- `kind`: `grant` (the feat turns it on: the hero who did it, or every hero at N feats) or `buy` (the feat only OPENS it for every hero; it is on after a purchase). Required.
- `branch`: `automation` (default) | `cap` | `view`, the tab of the tree. Cap steps and view rows keep their own files (cards ladderplaycap and the ladder rows) and use the same node keys.
- `pos`: `{col, row}`, the grid cell. Absent: the view auto-flows the node. Two nodes of one branch never share a cell. Cells are layout data authored with the rows (column = the boss tier, today), not a game rule; changing one needs no ADR.
- `prereq`: ids of the nodes that lead to it; the edges are derived from it (prereq -> node). Ids must exist in the same file, never the node itself, no cycle. Absent: no line.
- `prices` (buy rows only; a grant row has none): a list of `{currency, amount, scope}`; gold is per hero, Ether per account, so a buy row lists both. `prices_note` says PLACEHOLDER while the owner has not set them (ADR 0046 parks every price).
- `planned` (top-level list): deferred automations of ADR 0046 item 6. A planned node has `id`, `title`, `teaser` (never the text), `feat`, `kind`, `branch`, `pos`, `prereq`, `prices`; it lays no knob, is never unlocked or bought and is not in `Statuses()`. Its real row replaces it with its feature card. A planned feat whose boss has a kill word (Baal today) is still recorded in the account ledger, so the achievement exists when the row ships.

Engine: `Status` gains `kind`, `branch` and `open` (a buy row whose feat is done by any hero of the account). A buy row is `unlocked` only when `Gate.Bought(id)` says so; the spenders (gold, Ether) set that hook (card ladderspend, not built; until it lands a buy row stays off, and `DIDLE_DEV=1` still unlocks everything). Prices are not yet on `Status`: the wire ask of lane-api is `docs/ui-unlock-tree.md` section 4.

The shipped layout (placeholders, V from the data file): column 0 Andariel Normal (`auto_quests` row 0, `auto_merc` row 1, `auto_vault_tidy` row 2); column 1 Duriel Normal (planned `route_picker`, `merc_swap`, `auto_cube`); column 2 Mephisto (`route_rotations`); column 3 Diablo (`auto_gamble`); column 4 Baal Normal (`auto_imbue`, `auto_runewords`); column 5 Baal Nightmare (`auto_equip`). Prereqs chain each row to the row it builds on.
