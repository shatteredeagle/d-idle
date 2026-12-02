# Mercenary revive cost, gold budget and merc choice, Normal clvl 10 to 30 (card mercecon, 2026-12-02)

> status: research, docs only, nothing applied. Consumer: the Sorceress stall follow-up ([sorceress-stall-diagnosis-2026-12-02.md](sorceress-stall-diagnosis-2026-12-02.md), finding that the free Rogue is dead on 693 of 898 zone entries at clvl 14+ because a revive costs 1080). Target classic 1.14d offline, Normal. D2R-only facts are flagged `[D2R]`.

Tags: V = read by me in the repo file named, or in a page I fetched this run (URL given); S = secondary (a repo doc that cites a source, or a number copied from another doc and not re-measured here); I = inference or arithmetic of mine; U = unverified or from memory. I ran no log pass and no game: every run number below (898, 693, 205, 9 revives, 191 skips, 1080, 160 vs 61 xp per minute) is copied from the stall diagnosis, tag S. The Amazon Basin wiki returned no page to curl this run; its claims below come through `docs/sme/mercenary.md` (S).

## 1. Short answer

1. The revive price is a pure function of the merc's OWN level: `(L x L / 2) x 15`, cap 50,000, gold only (V, section 2). It does not depend on the hero's level, the act, the difficulty or the hire cost. It grows with the square of the level: 1080 at merc level 12, 1920 at 16, 3000 at 20, 6750 at 30.
2. The game offers a second option next to "Resurrect": hire a new merc, which retires the dead one and its gear (V Arreat Summit, section 3; V `docs/research/hire-window-trace.md`: a "Resurrect" line sits before "hire" when a merc is dead). The hire price is nearly flat in the level (Act 1 Cold Rogue 285..375 at clvl 14; Act 2 Normal Desert 350 flat to merc level 25, V `docs/research/merc2-trace.md`). Above merc level 5 or 6 the rehire is cheaper than the revive, and at the stall's level 12 it is 3 times cheaper (section 4). I found no source that a human does this on purpose (U); it is a game option, not a trick, so the default-to-game-behaviour tiebreaker allows it.
3. The bot has no rehire rule: `ShouldHire` returns `ReasonOwned` for any owned merc, dead included (V `internal/merc/policy.go:159`). Its only answer to a dead merc is revive when carried plus stash gold covers the quote plus a 50 gold reserve (section 5).
4. Ranked proposal (section 6): (1) a rehire rule with a knob, expected to cut merc gold cost by about two thirds at the same offered level; (2) `merc.potionLifePct` 50 to 70, knob only; (3) `merc.reviveReserveHigh` 50 to 250, knob only, needs the user because it touches the 2026-11-06 SME rule.
5. Switching the Sorceress default to the Act 2 Desert merc is already the default and needs no change: `merc.replaceAtAct2` is 1 and class independent (V knobs.md); the Sorceress simply never reaches Lut Gholein inside the stalled run. Do not hire a Desert merc "earlier": there is none to hire in Act 1 (section 7).

## 2. The revive formula (V, repo)

- V `docs/research/merc2-trace.md` Q2 (V run of game.exe's own code, 256 levels, 0 differ from the bot formula; V read of the handler `FUN_00579c00`): price `(L x L / 2) x 15`, unsigned minimum 50,000; L is the merc unit's level stat; paid from carried gold first, then the stash; gold only, no portal, potion or reserve needed; levels 9: 600, 10: 750, 11: 900, 12: 1080, 13: 1260, 15: 1680, 16: 1920, 18: 2430, 20: 3000, 25: 4680, 30: 6750.
- V `internal/merc/formulas.go` `ReviveCost`: `min(level*level/2*15, 50000)` with the integer halving first (level 13: 169 / 2 = 84, 84 x 15 = 1260, matches the table).
- V the bot reads the real quote from the hirer's menu (`merc.quoteMaxAgeHours` 4) and falls back to the formula only before any quote was read (V knobs.md).
- The merc's level is its own: it gains xp from kills only while it is alive and below the owner's level (V `merc2-trace.md` finding 7: a merc earns 2x the award at its own level while under the owner's level; a dead merc earns nothing). Arreat Summit: "Hirelings cannot level past your current Character Level" (V https://web.archive.org/web/2010/http://classic.battle.net/diablo2exp/basics/hirelings.shtml, fetched this run). The stall run's quote said `price=1080 level=12` at clvl 14 to 16 (S stall doc): the dead merc lags the hero by 2 to 4 levels and, being dead 77 percent of the time, never catches up. A revive price that rises as the merc levels is the cost of the merc being alive and useful, so a merc that dies often is the expensive one.

## 3. What a competent human does (sources)

| Practice | Source | Tag |
|---|---|---|
| Keep the merc alive instead of paying: good gear, max resists, healing him during fights, backing away so he does not die; this "saves the resurrection cost". Arreat's own advice. | https://web.archive.org/web/2010/http://classic.battle.net/diablo2exp/basics/hirelings.shtml (fetched) | V |
| Pay to resurrect (keeps level, xp, gear) OR hire a new one (forfeits the departed and his gear). Revive cost "rises with level", capped at 50,000. | same page | V |
| Keep the merc near the hero's level, resurrect quickly so he does not fall behind. | same page ("Always quickly resurrect them so that they don't fall further behind") | V |
| Potions reach a merc by Shift plus belt key or a drag onto his portrait; healing and rejuvenation only; mercs do not drink on their own and never flee. | `docs/sme/mercenary.md` section 3 (S from the same Arreat text) and V `merc2-trace.md` finding 5 (the think and attack functions read no life stat) | V/S |
| The Act 1 Rogue is a decoy: take the free one after Blood Raven, swap to the Act 2 Desert Mercenary on arrival; Desert is cheap (factor 350, 360 seen live at clvl 13) and its aura reaches the party. Defiance or Prayer for a Normal caster; Holy Freeze, Might from Nightmare. | `docs/sme/mercenary.md` sections 2, 5, 6 (S: Arreat, PureDiablo, Amazon Basin) and `docs/research/builds-sorceress-paladin-2026-11-30.md` (S, Arreat Summit class pages: Act 2 hirelings are "great for getting the Sorceress through Normal") | S |
| "Hire a new merc when the revive is dearer than the hire." | I found no page saying this. It follows from the two formulas and I remember forum advice to that effect (U). | I/U |
| Gold budget: gamble and splurge only with enough kept for the merc revive; the Kolbot town order puts "revive merc" after repair and potions. | `docs/sme/play-economy.md` lines 74 and 89 (S: PureDiablo, kolbot) | S |

I fetched no source for "how many gold a human holds at clvl 10 to 30" (U): the player gold curve in Normal is not documented here, so no claim is made about the typical budget. The bot's own curve is in section 5.

## 4. Revive against rehire, by merc level (I, arithmetic on V formulas)

Hire price (V `formulas.go` `HireCost`, V run against game.exe in `merc2-trace.md`): `max(Gold, Gold x (15 d + 100) / 100)`, d = offered level minus the row's base level. Normal Act 1 Rogue base level 3 (V: Fire 190 at level 9 gives d 6), Cold Arrow gold 150, Fire 100; the bot only hires a Cold Rogue (V `policy.go` `coldArrow`). Act 2 Normal Desert Mercenary: flat 350 until level 25 (V `merc2-trace.md`).

| merc level L | revive `7.5 L^2` | Cold Rogue hire | Desert hire | revive / Rogue hire |
|---|---|---|---|---|
| 8 | 480 | 262 | 350 | 1.8 |
| 9 | 600 | 285 | 350 | 2.1 |
| 12 | 1080 | 352 | 350 | 3.1 |
| 13 | 1260 | 375 | 350 | 3.4 |
| 16 | 1920 | 442 | 350 | 4.3 |
| 20 | 3000 | 532 | 350 | 5.6 |
| 25 | 4680 | 645 | 350 | 7.3 |
| 30 | 6750 | 757 | about 350 to 430 (I: flat to 25, then rises) | 8.9 |

The offered level of a new hire is `max(2, clvl - 5 + rand(0..4))` (V `merc2-trace.md`, V run). At clvl 16 a new merc is level 11 to 15 (mean 13), so rehiring a level-12 merc buys the same or a higher level on average. What is lost: the merc's accumulated xp (its level is re-rolled), and any gear it wears; the bot gears no merc today (V `docs/merc-revive.md`: "gear is not possible yet"; `merc.GearBlocksReplace` already exists for the day it does). A rehire resets the revive price: a new level-13 merc is 1260 to revive later, so rehiring always costs less than reviving the same level and the saving grows as the hero levels.

Break-even: Cold Rogue hire is cheaper than revive from merc level 6 (hire 225 vs 270) up; at level 5 revive is 180 vs 195.

## 5. What the bot does today (V, repo)

Decision chain for a dead merc in Normal, in the order the code runs:

1. Claim. At clvl any, Blood Raven dead, no merc ever seen, standing in the Rogue Encampment: take the free Rogue (V `docs/research/sorceress-merc-2026-12-01.md`, `internal/bot/leveling.go` `rogueClaimStep`). It is level `max(2, clvl-5+r)` at the moment of the claim (V `merc2-trace.md` Q1a, step 3: re-rolled with the owner's current level). The stall run claimed at clvl 14 (S).
2. Revive gate, `merc.ShouldRevive` (V `internal/merc/policy.go:222`): refuse when the merc state is unknown or not owned; refuse when `RevivesLastHour >= merc.reviveMaxPerHour` (2); the bar is `ReviveNeed = price x merc.reviveGoldMult (1) + ReviveReserve`, where the reserve is `merc.reviveReserveLow` (0) below clvl `merc.reviveReserveClvl` (13) and `merc.reviveReserveHigh` (50) from it; with more than `merc.stopDeathsPerHour` (3) merc deaths in the last hour the multiple is `merc.stopGoldMult` (5) instead. Gold counted is carried plus stash (V `docs/mercrevive.md`; the game pays the same way). No kit, portal or potion condition since mercrevive2 (V `docs/mercrevive.md`).
3. Order in town: the revive comes before the shop and the repair when a healing potion is carried; with none the shop buys potions first (V `docs/mercrevive.md`; SME rule, user 2026-11-06). `town.mercReserve` 1 holds the revive price back from the tome, spare scrolls and mana potions while the merc is dead (V knobs.md line 181).
4. Gold farm: while the merc is dead or missing and gold cannot pay a revive or hire, a Normal Act 1 hero below clvl `merc.goldFarmMaxLevel` (17) levels only in the early areas, for at most `merc.goldFarmBudgetMin` (40) virtual minutes then a `merc.goldFarmCooldownMin` (60) cooldown (V knobs.md lines 385 to 387). Above clvl 17 the farm is off, which is exactly where the stalled Sorceress sits.
5. Hire: `merc.ShouldHire` refuses when any merc is owned (V `policy.go:159`); a paid Act 1 Rogue only when Blood Raven was skipped for good (or the class trait `EarlyRogue`); price rule `price x merc.hireGoldMult (1) + merc.kitReservePct (100 percent) of the full kit refill` (V `policy.go:60` and knobs.md). `merc.ShouldReplace` swaps a Rogue (or a lower-ranked Desert aura) for a Desert merc only on the first Lut Gholein visit per difficulty with `merc.replaceAtAct2` 1, gold at least `merc.hireGoldMult` times the quote plus the kit reserve, and an acceptable aura: Defiance then Prayer for every class here (V `policy.go` `AuraPrefs`; Holy Freeze or Might only in Nightmare). `merc.freeRogueOnly` 0.
6. Keeping the merc alive: a healing potion is handed over only below `merc.potionLifePct` (50) of the merc's life in a non-trivial fight (V `internal/merc/gear.go` `ShouldGiveHealing`, wired in `internal/combat/mercfield.go`). The stall doc did not count hand-overs (not known which share of deaths it prevents, U).
7. Floors that read the merc: Andariel floors with a living merc 14 (Sorceress and Paladin rows `{14, 13, 11, 10}`, V `internal/plandata/boss_levels.go`), `MercAliveGate` raises a boss floor by 2 when the merc is dead and gold is under 1000 (V `policy.go:288`), `route.monasteryMinLevelMerc` 10, `route.towerMinLevelMerc` 14 (V knobs.md).

What the rule does to the stalled Sorceress (S numbers from the stall doc; I arithmetic): quote 1080; income from selling 31 to 35 gold per minute at clvl 11+ while shop spend runs 36 to 64 per minute; stash 0 from clvl 15. Nine revives (9720 gold) bought 23 percent alive time over roughly the 1200 virtual minutes at clvl 14 to 16, so one revive bought about 30 minutes of a living merc, i.e. 36 gold per minute of alive time, about the whole selling income (I; the 1200 minutes is my estimate from "clvl 14 at about minute 450 to the run end at 1677", not a tallied figure). The merc earns at 160 xp per minute alive against 61 dead in the field (S, confounded), so the 1080 buys about 30 x 99 = 3000 xp, which is large against the xp needed per level at clvl 15 to 17 but is paid from the same purse that buys mana potions (the top town-trip reason, 58 percent, S). The revive is individually worthwhile; the purse cannot afford it often, and the revive reserve of 50 leaves nothing for mana.

## 6. Candidate changes (ranked, not applied)

All are for a follow-up card; the doc owner here has no code.

### Candidate 1: rehire a dead unequipped merc when the revive costs `merc.rehireRatio` times the cheapest acceptable hire (rule plus knob, code card)

Exact diff sketch.
- `internal/merc/policy.go`, `ShouldHire`: replace the early return
  `if s.Known && s.Owned { return no(ReasonOwned) }` with
  `if s.Known && s.Owned && !c.rehireOK(s, o) { return no(ReasonOwned) }`, where `rehireOK` is true when the merc is known dead, `!hasGear(s)` (`GearBlocksReplace` false), `c.Knobs.RehireRatio > 0`, `s.Level >= 1` and `ReviveCost(s.Level) >= RehireRatio x o.Price` (use the dialog quote when read) and the offered level `o.Level >= s.Level - 1` (`HireOffer` has no level field today, V `internal/merc/types.go` not re-read here: add one). The `ReasonFreePending` and `coldArrow` checks stay, so Act 1 still hires a Cold Rogue only after the free one was taken; the free claim was already used, so set `BloodRavenSkipped`-equivalent true for a rehire.
- `internal/env/tuning_merc.go`: new row `{Key: "merc.rehireRatio", Label: "Rehire instead of revive, price ratio", Unit: "x", Default: 3, Min: 0, Max: 20, NoHandicap: true, Desc: "A dead merc without gear is replaced by a new hire when the revive quote is at least this many times the best acceptable hire quote and the offered level is within 1 of his; 0 = off (revive only)."}`, struct field `RehireRatio`, default in the `Knobs` literal beside `ReplaceAtAct2`, and the generated `docs/knobs.md` row.
- Hire order in town: hire in the same visit before the shop, gold test `price x merc.hireGoldMult + reserve` as today with the kit reserve at the `KitFull` rate (`merc.kitReservePctFullKit` 50), because a rehire is the cheaper way to get a merc and the old revive path used no kit reserve.
- Act 2: the same rule hires a Desert merc at 350 whenever the revive quote is 3 times that (merc level 12 and up), so the Paladin and the Sorceress get the same behaviour after Lut Gholein, class independent.

Expected effect (I): at clvl 14 to 16, per death 352 to 442 instead of 1080 to 1920, about 65 to 75 percent less merc gold, so the same merc alive share costs 12 to 15 gold per minute of alive time instead of 36; or about 2.5 times the alive share for the same gold. Risks: (a) the "Resurrect" menu line precedes "hire", so a Hire actor that clicks by row index may hit Resurrect (V `hire-window-trace.md` lines 96 to 97, U for `internal/d2dmerc` row picking; read `d2dmerc` first and test on the fake); (b) ADR 0011 says "keeper mercs always revived": the `!hasGear` clause keeps that true, but a Desert merc that ever wears gear (merc gear is player-only and not built) would need the clause to hold; (c) a repeated-death merc becomes cheap to feed, so keep `merc.reviveMaxPerHour`-style cap for hires (reuse it) and `merc.stopDeathsPerHour`; (d) a rehire resets the merc's xp: it is re-rolled at `clvl - 5 + r`, so at low rolls it can be 3 levels weaker (the `o.Level >= s.Level - 1` clause rejects those and the bot reads another row, up to 10 rows x 8 visible per Kashya window V `hire-window-trace.md`).

Single uncheated seed test: row `loadout.sorceress-example-fresh`, seed 12 (the stall baseline), `D2BOT_RUN` marked, `writes after start: 0`. Flip: `merc: revive` lines at clvl 14 and up fall from 9 to at most 2; new `merc: hired ... price=` lines carry prices of 285 to 442; the merc field of the 898-style `zone entry` lines reads `alive` on at least 50 percent of entries (baseline 23 percent); stash gold at clvl 15 and 16 above 0 (baseline 0); clvl 16 minute at most the baseline 985; deaths at most 2. A Paladin row on its plan seed: the same merc lines and no `merc: revive skipped (gold)` backlog at clvl 14 to 20.

### Candidate 2: keep the merc alive with potions, `merc.potionLifePct` 50 to 70 (knob only)

Diff: `internal/env/tuning_merc.go` default `PotionLifePct: 50` to `70`; knobs.md row regenerated. The merc never drinks and never retreats (V `merc2-trace.md` finding 5), so the hand-over is the one active lever Arreat names for saving the revive (section 3). The Rogue's life is 8 per level (V `docs/sme/mercenary.md`, hireling.tsv: Rogue +8): about 115 life at level 12 (I: 45 at level 3 plus 8 per level), so one Light Healing potion is a large share of her bar and a 50 percent trigger may fire late in one pack. Expected effect: fewer merc deaths per hour, cost one healing potion per trigger (price U: Minor Healing about 30 and Light about 60 gold in `town budget` lines; read them). Break-even against a 1080 revive: about 18 to 36 potions per avoided death (I). Cannot be judged from the stall doc, because hand-overs were not tallied (U). Test: same seed and row as candidate 1 alone, count `merc: gave` style lines (grep the actual line in `internal/merc/logs.go` first), merc deaths per hour (baseline: 9 revives plus 191 skips ~ continuous deaths), and alive share. Passes if alive share rises by at least 10 points at a potion cost under half the revive saved. Risk: the hero's own belt runs short (the hero's life potions share the belt columns).

### Candidate 3: leave potion money after a revive, `merc.reviveReserveHigh` 50 to 250 (knob only, needs the user)

Diff: `internal/env/tuning_merc.go` default `ReviveReserveHigh: 50` to `250`. Reason: a 50 gold reserve is under one mana potion (60 gold), and the stall's top town-trip reason is mana (S, 58 percent of trips); reviving down to 42 gold hand and 0 stash (V stall doc) leaves no mana. 250 is four Minor Mana potions. Counter: the SME rule of 2026-11-06 (user) says revive before potions and repair and "never behind a full kit refill" (V `merc.reviveReserveHigh` description), so 250 is not a kit refill but changes a user rule's constant; do not land without the user saying so. With candidate 1 the revive happens rarely and this matters little; without it the effect is one more revive delayed by about 200 gold (about 6 minutes of income, I). Rank 3 because its measured effect would be inside seed noise; test: same seed, count `merc: revive skipped (gold)` and `mana potions < 2` route-guard blocks (baseline 340, V probe via stall doc).

Not proposed: raising `merc.goldFarmMaxLevel` from 17. The diagnosis says income is selling-bound (31 to 35 gold per minute), the farm is Blood Moor class areas (hero14: 0.26 gold per kill, V `docs/probes/hero14-analysis-2026-11-14.md`) and it lowers the xp rate more than the merc raises it (I). `merc.reviveMaxPerHour` 2 is not binding: 9 revives in about 20 virtual hours.

## 7. Which merc is the default (Paladin and Sorceress)

- Act 1, Normal: the free Rogue after Blood Raven for both classes is right: it costs nothing, is what ADR 0006 decided (V `docs/decisions.md`) and what the guides do (S). The Rogue is Normal-only value (Nightmare Rogue 6,000 to 7,500 gold, Hell 12,500 to 14,000, V `merc2-trace.md`).
- Act 2 Desert Mercenary at the first Lut Gholein visit is already the default for both (`merc.replaceAtAct2` 1; aura Defiance then Prayer; V). Reasons that hold for a caster and for the Paladin: flat 350 gold hire, aura shared with the whole party (V Arreat via `docs/sme/mercenary.md`), more life per level (+10 or more per level against +8, V hireling.tsv rows in `docs/sme/mercenary.md`), melee Jab that tanks at the front. For the Paladin, whether the merc's aura stacks with the Paladin's own auras was not checked (U); Defiance is the survival pick. Prayer (an owner's or a merc's) heals the merc in game.exe, not in d2d (V `merc2-trace.md` finding 7).
- Warranted change for the Sorceress: none to the default; the actual problem is that she never arrives. The Andariel floor with a living merc is 14 (V boss_levels `{14, 13, 11, 10}`) and the dead-merc gate adds 2 at under 1000 gold (V `MercAliveGate`), so a merc dead for 77 percent of the time raises the floor to 16, which is also when the stalled run is still at the Monastery road (S stall doc). Fixing the economy (candidate 1) relieves the floor as well; no separate knob is needed.
- At Nightmare the Desert hire is about 7,900 to 8,500 (U, S) and a level-30 revive 6,750 (V): re-evaluate rehire there, the formula will say whether it pays.

## 8. Open questions

- The actual per-death cost of the Rogue hire in the lab (does the window show 285 to 375 at clvl 14, V run says yes against game.exe's offer code, but no live read).
- Whether the bot's Hire actor handles the extra "Resurrect" line (read `internal/d2dmerc` before landing candidate 1).
- Gold-per-minute from selling and the share of merc deaths prevented by hand-over potions were not tallied from the logs; the lab directory was not read this run.
- The Paladin side has one data point only (hero14, merc level 9, revive 600, V `merc2-trace.md`); no Paladin stall run was read.
- Whether a human actually rehires instead of reviving (no source; section 3).
