# Barbarian G1: the trip and poverty loop, and one fix (2026-12-29)

> status: research note, card barbloop. Builds on `docs/research/barb-andariel-safety-portal-2026-12-28.md` (card barbsafety). No play code changed, no live game. Tags: V = counted by me from the arm logs, J = my reading, U = not verified.
> Data: `~/.cache/andyrecert/exp-g1-bar-2026-12-27/level.fresh-andariel-bar-b-<seed>/out/*.bot.log.zst`, seeds 129359 to 129362 (pin d07a200e9c, `bot.potionBurstN` 5), decompressed with `zstdcat` and counted with a small python script over the JSON lines (`town trip`, `town budget`, `shop: bought`, `merc: revived`). The arms are fresh heroes (clvl 1 to 19-21, 3300 to 4000 minutes), not a mid-game character.

## 1. What drives about 500 trips and the poverty loop (ranked)

Trip reasons, arm 129361 (496 trips, V; the other arms look alike per the barbsafety note):

| rank | cause | trips (129361) | tag |
|---|---|---|---|
| 1 | Potion starvation: "recovery restock: no healing potion" 164, "heal below the resume line" 72, "[heal]" 46, "N healing potions heal" 38, "N healing potions" 24, free heal 8 | about 350 (70 percent) | V count, J that starvation is the root |
| 2 | Poverty trips ("poverty: items to sell, gold, pack full") | 55 | V |
| 3 | Housekeeping: pack full 22, durability 13, no town portal scroll 21 | about 56 | V |
| 4 | Burst-rule portals (not a separate trip reason: it fires inside the fight, then one of the reasons above follows) | 162 portals in this arm, 175 to 282 in the others | V count, J that each is followed by a trip |

Why starvation repeats (V unless marked):
- The shop sells only Minor Healing Potions at 30 gold in all 2244 logged "shop: potion stock" reads, though `maxHPTier` reads 4 (204 reads read 2). The hero buys 2300 to 3800 minors per arm and drinks about 2650. J: a minor potion is a small share of a clvl 19 life bar, so the burst rule (5 drinks in 20 s) trips early and every fight burns the belt. U: whether the stock is the town's real stock or a filter of the shop reader; not checked.
- "town: leaving without healing potion" 147 times in 129361: the visit ended with gold 20-25 and no potion. Median gold at a trip start is 35 to 61 (V, barbsafety), but that is the gold left AFTER the previous visit spent it all, not a poor hero: the scroll purchases happen at a median of 609 to 655 gold left (V, 887 and 1264 scrolls in 129361 and 129359; only 30 percent of buys happen with under 300 left).
- A town trip costs a scroll before it buys a potion. J: that is the loop: low potions -> trip (1 to 2 scrolls) -> gold spent on scrolls, merc and potions -> back to the field with a few minors -> burst rule -> trip.

## 2. Gold flow (V, four arms, `town budget` byChore, `shop: bought`, `merc: revived`)

Arm 129361 (3335 minutes, clvl 19), gold in and out:

| line | gold | share of spending |
|---|---|---|
| Income: gear sold | 204 000 | (ground gold ledger 217 000 is the pickup count, partly the same loot value; do not add) |
| Spend: Scroll of Town Portal (887 bought, 90-100 each) | 80 000 | 36 percent |
| Spend: Minor Healing Potion (2358) | 64 000 | 29 percent |
| Spend: merc revive (86 revives, 40 to 86 per arm) | 57 000 | 26 percent |
| Spend: Antidote (286, the Andariel kit, `bot.antidotes`) | 10 000 | 5 percent |
| Spend: repair | 9 000 | 4 percent |
| Banked to stash (not lost) | 41 000 | n/a |

Other arms: scrolls 102k to 116k, potions 84k to 103k, antidotes 12k to 29k, merc 35k to 59k (V, same method). Income and spending balance, so the hero is structurally at zero: it does not hoard, it spends all it sells. Portal scrolls (the cost of the trip loop) are the single biggest line, ahead of potions. "merc: revive skipped (gold)" 396 times in 129361 (V): the merc competes for the same purse.

## 3. The one proposed fix

Name: Barbarian potions-first purse, data row `potionsFirstGold` (exists, `internal/town/supplypolicy.json`, value 300) raised to 700 and given its own dark knob.

- What exists (V, read in code): `town.PotionsFirstGold` (`internal/town/supplypolicy.go`) and the check in `internal/town/shop.go` (about line 654) cap the portal scroll target at 1 when gold is under the class row. It is reachable only through `town.classSupply`, which also switches `beltTrigger` to 0 and `tripMinHPPotions` to 4 (more trips, J). The arm config shows `town.classSupply` 0 in these arms (V, effcfg), so the row never ran. The only proof cards that touch it (baregoldproof TASK-75805, doorlevers TASK-75916) bundle it with `combat.noPotionHomePct 70`, which opens more portals; the effect of the purse rule alone has not been measured.
- Change, data vs code:
  - Code (small, hero lane, `owns` below): a new dark knob `town.potionsFirst` (0/1, default 0, `[dark-launch]` row `data/darklaunch/town.potionsFirst.json`) so `PotionsFirstGold` reads it instead of `ClassSupply`. `SupplyPolicy` and the trip thresholds stay behind `town.classSupply`. No class literal in Go: the class rows stay in the JSON.
  - Data: `supplypolicy.json` Barbarian `potionsFirstGold` 300 -> 700 (J: the observed purse at scroll time is a median of about 610 to 655, so 700 caps most buys at one scroll; it is a first guess, the arm should read 300 and 700 as two cells if nights allow). The Amazon and Necromancer rows keep their current values (no field), which is a second class test for the unit test (the build-flexibility two-class rule).
- Expected effect (J, not measured): scroll spend down 25 to 40 percent (about 20k to 30k gold per arm) moves into potions: about 700 to 1000 more minors per arm, fewer visits that end with 0 potions, fewer starvation trips. Metrics to watch: trips per arm (down), "town: leaving without healing potion" (down), trips that started with 0 healing potions (down from 60 to 70 percent), Andariel cancels, deaths, kills.
- Risks (J): (a) more "no town portal scroll" trips (17 to 34 per arm today) and a hero that walks home from a dive; the Andariel kit and the tome keep their own rules and are not touched; (b) the potion is a Minor, so more potions do not fix the burst rule by themselves; (c) the median-gold figure suggests the lever acts on only 30 to 50 percent of buys.
- Not proposed, noted for later nights: antidotes only for the boss run (5 to 12 percent of gold, V), merc revive pricing (26 percent), and buying Light Healing if the shop stocks it (U).

### A/B spec for lane-lab (no collision with `bot.potionBurstN=7`)
One change per night. The burst night keeps its single knob; this night runs only the purse knob.
- Row `level.fresh-andariel-bar-b`, same pin and tree as the barbsafety arms, `bot.potionBurstN` left at 5 (the baseline value), `bot.deathPauseResumeMin=30` as today.
- Control: baseline arms (already counted: 129359 to 129362). Treatment: `town.potionsFirst=1` with `potionsFirstGold` 700. Same seed block as the burst night so the two arms compare to the same baseline; 10 seeds, Earned label (`writes after start: 0`), same stop-loss.
- Read-out per arm (all from `town trip`, `shop: bought`, `town budget`): trips, trips that started with 0 healing potions, scrolls bought, potions bought, gold at trip (median), Andariel cancels, deaths, GREEN or RED.
- Order: if the burst night is still pending, run this one the night after, then a stacked cell (both) only when each wins alone.

## 4. Draft hero-lane card (ready for `new_task.py`)

```
python3 -I tools/backlog/new_task.py "barbpurse: Barbarian potions-first purse as its own dark knob (town.potionsFirst), row potionsFirstGold 700" \
  --card barbpurse --component bot --kind bot-fix -l lane-hero --priority medium --ship dark \
  --knob town.potionsFirst --milestone m-15 --serves player:g1-barbarian \
  --owns internal/town/supplypolicy.go --owns internal/town/supplypolicy.json --owns internal/town/shop.go \
  --owns internal/town/supplypolicy_test.go --owns internal/env/tuning_town.go --owns data/darklaunch/town.potionsFirst.json \
  --ac "town.potionsFirst (default 0, [dark-launch], darklaunch row) reads PotionsFirstGold; town.classSupply no longer gates it; 0 = byte-for-byte today" \
  --ac "Barbarian row potionsFirstGold 700; Amazon (no field) and Barbarian tested: Amazon keeps the global scroll target at the same gold" \
  --ac "unit test in internal/town: knob 1, gold 400, Barbarian caps the portal scroll target at 1; knob 0 does not; gold 800 does not" \
  --ac "go vet and go test -p 1 ./internal/town ./internal/env pass; tools/preflight-local.sh clean; go run ./cmd/leakcheck -mode fail" \
  --ac "result says merged, not verified live; asks the coordinator for the lab arm of section 3 of docs/research/barb-fight-loop-fix-2026-12-29.md" \
  -d "Barbarian G1 arms spend 36 percent of gold on portal scrolls (887 to 1284 per arm) and end visits with 0 potions; the potions-first purse rule exists but is reachable only through town.classSupply (which also changes trip thresholds) and is unmeasured alone. Done when the knob ships dark and the lab arm is queued."
```

Check before creating: `--serves` takes `player:<outcome>`, `evidence`, `infra`, `bot-pilot` or `upstream` (tools/backlog/new_task.py, J: pick the outcome name in use for G1 from the generated board; `player:g1-barbarian` is my placeholder, U). `tripMinHPPotions` and the burst rule stay out of this card: the burst rule is bot lane code (`internal/bot/earlyexit.go`, `bot.potionBurst*` in `internal/env/tuning_bot.go`) and lane-lab's night owns it.

## Not examined / open
- Whether the shop really stocks only Minor Healing Potions (U): the stock line comes from the shop reader; a Light Healing rule would change the whole picture.
- Why merc revives cost 26 percent while "revive skipped (gold)" happens 396 times: the merc may be worth less than potions at this level (J).
- Arms 129358 and 129363 to 129365 not read; sums above are per arm, not pooled.
