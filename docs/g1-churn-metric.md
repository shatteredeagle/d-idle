# G1 town churn metric (TASK-76298)

Replaces the watcher stop "more than 3 town entries per wall minute = RED" (povchurn checkpoint, TASK-76281 live check "entries/min below 3"). Wall minutes are a poor unit under lockstep: the same build runs faster or slower, and Sorceress and Paladin control arms also ran 4.1 to 5.7 entries per wall minute (V, analyst tally of the stored arms), so the rule fired on healthy arms.

## Run it

    go run ./internal/churnmetric <arm dir or *.bot.log[.zst]>...

A directory is walked for `*.bot.log` and `*.bot.log.zst` (needs `zstdcat`); one line per log, grep-able:

    churn arm=<log name> gmin=404 entries=193 entries_per_gmin=0.48 guard=129 guard_belt8=62 wasted_visit=1 wasted_any=30

## Definitions (all from the bot log, V: line shapes read in a stored Barbarian arm)

- `gmin`: number of `minute` lines (one per game minute).
- `entries`: number of `town entry` lines (internal/bot/townentry.go); `entries_per_gmin` = entries / gmin. This is the churn rate to judge.
- `guard`: `safety decision` lines with `action` town-portal and `emitter` guard. Decision lines are rate-limited in the bot, so this is a sample floor (U, analyst note).
- `guard_belt8`: of those, `heal` (belt healing potions at the decision, a field of the decision line) is 8 or more.
- A decision's trip window runs from the decision to the next guard decision, at most 60 s of log time; the shop lines in it are the trip's spend.
- `wasted_any` (reading A): `guard_belt8` decisions whose window has total `spent` 0; a window with no `shop: visit` line counts as spent 0. Upper reading.
- `wasted_visit` (reading B): as A but a `shop: visit` line must exist in the window (spent 0 stated, not assumed). Lower reading; it undercounts trips that never reach the shop.

The two readings differ on purpose and both are printed; the gap is the guard trips with full belt and no shop line at all.

## Readings on the stored arms (2027-01-01, V by running the tool)

| arm | gmin | entries/gmin | guard | guard_belt8 | wasted_visit | wasted_any |
|---|---|---|---|---|---|---|
| Barbarian att4 129561 | 404 | 0.48 | 129 | 62 | 1 | 30 |
| Barbarian att4 129562 | 387 | 0.22 | 38 | 0 | 0 | 0 |
| Barbarian att4 129563 | 410 | 0.30 | 88 | 30 | 0 | 18 |
| Barbarian att4 129564 | 353 | 0.32 | 64 | 19 | 0 | 3 |
| Barbarian att4 129565 | 356 | 0.26 | 50 | 3 | 0 | 0 |
| Sorceress 129557-59 | 1503-1685 | 0.32-0.38 | 229-356 | 3-4 | 0-2 | 1-2 |
| Paladin 129448-50 | 166-276 | 0.27-0.31 | 26-55 | 1-4 | 0 | 1-2 |

The Barbarian seed 129561 shows the waste (30 by reading A, about the analyst's 20 to 40); reading B finds 1 because nearly every such trip has no shop line (the lab reader's 1/0/0/0/0). Which reading matches what the hero lane fixes is not settled.

## Use and limits

- Judge churn by `entries_per_gmin` and `wasted_any` / `wasted_visit`. No gate target is set: the old "<= 5 wasted per 20 min" idea is U and is to be re-baselined on later-clvl data (these arms stop at clvl 12 to 13).
- Not verified live as a watcher stop; the card's live check is the lab using this output in place of the 3 per wall minute rule.
