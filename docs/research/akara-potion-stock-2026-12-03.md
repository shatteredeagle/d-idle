# Akara potion stock by character level (2026-12-03)

> status: current. Card `potionstock`. Answers the open question of docs/research/town-thrash-analysis-2026-12-03.md (potion-tier). Offline, tables only; not verified live at clvl 15 in this run (see "Live").

Tags: V = read this run from the 1.14d tables (`go run ./cmd/mpqcat /tmp/d2mpq 'data\global\excel\Misc.txt' name code cost AkaraMin AkaraMax ...`, the user's own MPQs on the worker host); S = another doc; U = unverified.

## The rule (V)
Misc.txt carries per-vendor columns `<Vendor>Min` / `<Vendor>Max` (fixed stock count) and `<Vendor>MagicMin/Max/Lvl` (random magic items). For potions the whole vendor rule is the Min/Max pair:

| Code | Potion | Gold | Vendors with Max set |
|---|---|---|---|
| hp1 / mp1 | Minor (Lesser) Healing / Mana | 30 / 60 | Akara, Lysander, Drognan, Ormus, Malah, Jamella |
| hp2 / mp2 | Light | 75 / 150 | Lysander, Drognan, Ormus, Malah, Jamella |
| hp3 / mp3 | Healing / Mana | 125 / 300 | Ormus, Malah, Jamella |
| hp4 / mp4 | Strong (Greater in game text) | 250 / 500 | Malah, Jamella |
| hp5 / mp5 | Greater (Super) | 500 / 1000 | nobody (drops only) |

Every potion row has `level` 0 and `levelreq` 0, and there is no per-difficulty or per-character-level column for potions: the stock does not scale with character level. Akara therefore stocks exactly hp1 and mp1 (1 each, restocked as a normal vendor stack), plus stamina, antidote, thawing, scrolls, tomes, keys. (V, same table; agrees with S docs/sme/economy-data.md.) The "level cap that scales with clvl" does exist for magic/rare gear (ilvl of the shop), not for these fixed rows.

## Tiers Akara can stock
| clvl | healing | mana |
|---|---|---|
| 5 | Minor (30) | Minor (60) |
| 10 | Minor | Minor |
| 15 | Minor | Minor |
| 20 | Minor | Minor |
| 25 | Minor | Minor |

Same in Nightmare and Hell (the columns are not difficulty-specific, V). Better tiers need another vendor: Light in Act 2 (Drognan, Lysander), Healing in Act 3 (Ormus), Strong in Act 5 (Malah). Our `internal/town/acts.go` uses the act's shop NPC (Act 2: Drognan, who stocks Light, V table), so the bot does move up when it shops in Act 2.

## What our reader sees and buys (V code and logs, S)
- `internal/town/shop.go` `pickPotion` takes the best tier of the kind that is at most the band cap (`internal/town/belt/plan.json`: clvl 13-30 cap 4) and affordable; with Akara's stock that is hp1. The logged `shop: potion stock ... Minor Healing Potion/30` (maxHPTier 4) in the thrash analysis is exactly the game table, so the reader misses nothing and the choice is right (no Minor-when-Light-offered case: Light is never offered by Akara).
- Earlier live read of the real game: Akara's trade window held 52 items and the Minor potions bought at the listed 30 (docs/probes/tools-trade-2026-11-22.md, S).

## Verdict
True game stock, not a bug in the reader or in the potion choice. A real clvl 15 Act 1 player has the same shop; what differs is play: humans carry Light potions from Act 2, rejuvenation and potion drops, and avoid Catacombs 3 with Minors.

## Proposal (not implemented; per default to game behaviour no knob is added to the shop)
1. Route guard (internal/bot/earlyroute.go, povertyfarm.go): in Act 1 the healing count it compares with `Kit.Healing` is Minor-strength. Add the potion strength to the check, in the plan/route data: a road whose objective level exceeds what N Minor potions (45 life each over about 8 s, V docs/probes/fid/fid-potions.md: hp1 30 base times the class factor) can cover is not entered with a Minor-only belt; the hero goes on to Act 2 for Light (75 gold, 60 base) first. Data per road, per build.
2. Belt size: a 4-column belt is 16 slots; the early belt plan keeps the column mix, so the lever is the Kit.Healing floor per road, not the shop.
3. Drop-in of drops: pick up and drink hp2..hp4 and rejuvenation drops; check the pickup filter keeps them (U, not read).
4. Trips: the 60 percent potion-driven trips fall with (1); no change in the shop code.

## Live
Not run: the answer is a static table and the reader/logs already show Minor only, so a clvl 15 staging run would repeat it. A one-visit live read at clvl 15 remains an optional confirmation (U for the lab d2d shop versus game.exe; S the 2026-11-22 probe on the real game).
