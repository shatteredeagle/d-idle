# Pack buffer: spare potions beside the belt (cards packbuffer 1901 and roadmanasupply 1792)

> status: implemented 2026-12-05, branch agent/packbuffer. Tags: V = read from code or a run file, S = from code reading, U = unverified or judgment. The idea comes from the SoloLeveling read (`docs/research/sololeveling-deep-read-2026-12-05.md`, idea 1); no code or numbers are copied, the table below is our own judgment (U).

## 1. Problem

The Sorceress at clvl 16 carries one mana potion, the Monastery road closes when it is used, and the next shop visit comes late (diagnosis in card 1792 and `docs/probes/mana-kit-fit-2026-12-04.md`): the shop bought the guard minimum plus 1, the pool is 35 mana, the fixture starts with 0 gold, and nothing sends the hero home before the road closes. The same gap exists for healing: the belt is the only store a hero fills on purpose.

## 2. What the code already did (V, read in this branch)

- The road guard counts belt plus pack for healing and for mana (`fillKit`, `supplyCount`, rule I8; tests `TestFillKitStages`, `TestTaskWorldCountsPackMana`). So a spare potion in the pack keeps the road open; no change to the guard was needed, and `kitgate.go` minimums are untouched.
- Pack potions reach the belt through the belt fill (`internal/town/beltfill.go`, `beltFillStep`) for all three kinds, so a spare is drinkable once a belt box frees up.
- The visit bought `guard minimum + 1` mana and `minimum + 2` healing (`kitManaBuffer`, `kitHealingBuffer`); those stay as part of the minimum.
- `loot.potionBuffer` (4 healing, 2 mana) only decides which dropped potions are picked up; it is not a shopping target.

## 3. Design

Data first. `internal/d2/classtraits.json` gets a `packBuffer` list per class: rows `{fromClvl, hp, mpBarPct, mpMin, mpMax}`; the last row not above the character level applies. Healing is a count. Mana scales to the pool: spare mana potions that restore `mpBarPct` percent of max mana together, rounded up to whole potions, clamped to `mpMin..mpMax` (potion size is the Minor Mana Potion, 30, the same constant the road kit uses). `d2.PackBufferFor(class, clvl, maxMana, restore)` returns `(hp, mp)`; an unknown class is an error that names it. No class is named in Go.

| class | rows (U, judgment) |
|---|---|
| Sorceress, Necromancer, Druid | none since 2026-12-05 (the first table had hp 1 to 2 and mana 200 percent of max mana, 2 to 8 potions; removed after the lab showed more deaths at the Monastery Gate, probe doc section 'Second check'). The mana code path stays and is tested with a synthetic row |
| Paladin, Amazon, Assassin | clvl 6: hp 2; clvl 15: hp 4; no spare mana |
| Barbarian | clvl 6: hp 3; clvl 15: hp 5; no spare mana |

Examples: Paladin clvl 16: 4 healing. The removed Sorceress row gave 3 spare mana at 35 max mana and 5 at 65.

Knobs (ship ON, safe defaults, `resource.packBuffer*`): `packBufferPct` 100 (scales the table, 0 = off), `packBufferGold` 250 (gold that must stay in the purse after a spare is bought), `packBufferKeepCells` 8 (free pack cells kept), `packBufferLowPct` 50 (trip mark, 0 = no buffer trip).

Buying (`internal/town/packbuffer.go`). Priority order in one visit: kit and belt plan first (unchanged), first town portal scroll, scrolls, antidotes, then the spares. Target per kind = `max(kit minimum, belt plan capacity of that kind) + buffer`, counted over belt plus pack, so a full belt never makes the buffer smaller. Each spare is picked with budget `gold - packBufferGold`, so the buffer never eats the kit, a scroll or a repair. A recovery visit (`PotionFloor`) and a poverty visit (`potionCap`) buy none. A build whose belt plan has no column of that kind buys no spares of it. The shop chore also runs when only the buffer is short and the gold allows one potion above the floor, so a visit made for another reason tops the spares up.

Pack cells. Potions are 1x1 and do not stack, one cell each until the belt fill moves them. The want is capped by `free cells - packBufferKeepCells`, read from the pack occupancy of the snapshot (the same `Occupancy` the sell and tidy chores use), so Horadric cube, scroll and loot space is never taken by the buffer beyond the keep line. (U: the bot does not reserve named cells for the cube or charms; the keep line is the only reservation, as for pickups.)

Timing (the road guard). `resource.Input` carries `HaveHP/HaveMP` (belt plus pack) and low-water marks `LowHP/LowMP`; `TownTripTrigger` returns a trip "pack buffer low (mana 2/3)" when nothing else wants one. Marks are set in `bot.fillLowWater` only from the kit gate level, only while the gold covers a refill above the gold floor (a trip that cannot buy is the futile trip the policy already refuses, and the `futileStep` latch stops repeats), mana only for a class with mana need 2. Mark = spares times `packBufferLowPct` plus a floor (mana: 1; healing: `kitMinHP`). For the 35-mana Sorceress: buffer 3, mark 3, so she leaves for town at 2 potions, before the guard (floor 1 at 35 mana) closes at 0.

Build flexibility. No class literal in Go; table in `classtraits.json`; an unknown class is logged once and gets no buffer. Tests use Sorceress (mana) and Paladin (healing) in `internal/d2`, `internal/town`, `internal/bot`, `internal/resource`.

## 4. Not done / open

- The numbers are judgment. The Mac lab rows below measure trips, deaths and blocks, not whether the sizes are right (U).
- Tier: spares are the best tier the vendor sells up to the belt plan's tier cap, within the budget.
- Healing mark `kitMinHP + half the buffer` may send a Paladin home more often; the Paladin row reports trips (section 5).

## 5. Results

See `docs/probes/pack-buffer-2026-12-05.md`.
