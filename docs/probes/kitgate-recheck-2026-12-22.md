# Kitgate pack-mana recheck (2026-12-22)

> status: probe, docs only. Re-checks the draft "what the mana trip buys" (2026-12-21, three Sorceress arms, pin cfb6f20197) against current main (tip 5a8a026f1b), after the merged cards beltmp (TASK-75337, fd1efc760d) and manatripgate (TASK-75268, 5beffe4bf8). Nothing was run live; no log was re-read.

Tags: V = read in code or card on main (source given), stale = true on the old pin, no longer true on main, U = unverified (log-only fact, or needs a live run).

## Claims

| # | Draft claim | Tag | Source and why |
|---|---|---|---|
| 1 | Shop buys about 5 mana potions per visit, stock Minor Mana Potion/60, gold never short | U | Log counts of the old pin; the shop code is unchanged by the two cards. Not a defect. |
| 2a | The belt layout is violated ("no column for mp"), hp columns occupy the belt | U | Log fact. `repairBelt` still logs `belt layout: violated, no column for` (`internal/town/beltrepair.go:72`). |
| 2b | Repair fails: a click on the belt box lifts the worn belt, "could not move a potion out" | stale | beltmp: on d2d `repairBelt` now takes the `beltDrinker` path and drinks the surplus column out (`beltrepair.go:75-87`, `drinkColumn` at `:116`, `townInput.BeltDrink` in `internal/d2dtown/adapter.go`). The click path is only left for inputs without a drink verb. |
| 2c | The same "moved N potions from pack" loop repeats 8 times per visit | stale | `repairBelt` is bounded by `maxRepairColumns = 2` (`beltrepair.go:17`); a failed drink returns at once. Whether the 8x lines came from the belt fill loop is U. |
| 2d | The repair now works in play | U | beltmp is "merged, not verified live" (card `result:`, AC 3 open). Whether the game drinks a potion at full life is U (comment in `beltrepair.go:78`; `drinkColumn` ends the loop if the column did not shrink). |
| 3a | kitRead reads belt mana only, pack mana is not counted | V, still true | `kitRead` sets `MP: in.Belt.MP`; only HP adds pack stock (`internal/bot/kitgate.go:36-48`). `resource.Belt` has `PackHP`, `PackRV`, no pack mana field (`internal/resource/types.go:19-25`). manapack (b9a595e5fb) fixed only the route guard (`routeguard.go fillKit`: `w.ManaPotions = c.Mana()`). |
| 3b | The shop and the guard count pack mana, so the shop says "not needed" | V | `supply.Count.Mana()` is belt plus pack (`internal/supply/count.go:77`), used by the guard, `fillLowWater` (`internal/bot/resource.go:56`) and the town plan (`planshadow.go:99`). So kit gate and shop disagree on main. |
| 3c | Trip fires, shop skipped, trip counted, cap 3 per 10 min refuses the next | V (mechanism) | `kitTripWhy` returns a trip when `k.MP < k.minMP`, refuses with `needs_potions "kit trip cap reached"` once `kitTrips >= KitTripCap` (`kitgate.go:162-169`); default `KitTripCap: 2` in `internal/env/tuning_resource.go:112`, so the draft's "budget 3" is the separate trip budget (`resource.go:167`). Counts of refusals (57/35/59) are U. |
| 4 | 133 of 136 late kitgate trips follow a visit whose shop was skipped; mana sat in the pack | U | Log statistics of the old pin; not re-derivable offline. Consistent with 3a and 3b. |
| 5 | "Group L" (kitRead counts pack mana) treats the trip count, the belt repair is the cause | V, partly stale | The cause (belt repair) is addressed by beltmp (2b). Group L's idea is still not in code (3a). It is now a second line of defence, not the root cause. |
| 6 | The old mana trip rule: count under 2, 60 gold, MPFirst raise | stale | manatripgate deleted it; the town trip now fires on zero mana in belt and pack, clvl >= 3, gold > 500, tome (card `result:`; `internal/town/chores.go`). That is the town trigger, not the kit gate. |
| 7 | Kit gate already minimum 1 mana | V | `if r.e.Tune.Town.BeltTrigger > 0 { k.minMP = min(k.minMP, 1) }` (`kitgate.go:74-76`), default `town.beltTrigger` 1 per the manatripgate card. Pack mana is still not in `k.MP`. |

## What survives

One thing: claim 3a. A hero with mana in the pack but not in the belt looks mana-less to the kit gate. After beltmp this needs the repair to fail (the game does not drink at full life, no surplus column, a build without belt repair on d2d, or a full belt of other kinds), but then the old loop is back: kit trip, shop "not needed", trip counted, cap, `needs_potions` hold. The healing side already counts the pack (`k.HP += PackHP + PackRV` when `packIsStock`), so the asymmetry is one missing line plus a field.

The fix is filed as card kitcountmp (TASK-75393, lane bot, owns `internal/bot/kitgate.go` and `kitgate_test.go`): kitRead counts belt plus pack mana through `supply.Count.Mana()`, cap logic untouched, two-build test (Sorceress, Paladin).

## Open

- Live reading for beltmp (arm group: no `could not move a potion out`, mp column filled, cap refusals near 0) decides whether kitcountmp matters in practice; it is cheap either way.
- `resource.Belt` has no pack mana field; the fix can read `supply.Count` in `kitRead` instead of widening the struct (U which is smaller).
