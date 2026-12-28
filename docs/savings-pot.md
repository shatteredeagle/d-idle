# The savings pot (ADR 0046, owner pricing 2026-12-27)

> status: current. Engine built (card savingspot); wired by card ladderpayer (`cmd/d2bot/automationpay.go`: feed every 30 s from the snapshot gold, the payer that spends it).

Gold-priced buy rows (docs/automation-unlocks.md) are paid from a per-hero pot, not from whatever the hero holds. A share of the gold the hero earns is set aside, upkeep first, and only an automation buy can spend it.

- Rate: `data/savingspot/savingspot.json` `ratePct` (10, owner 2026-12-27). It is data, not a Tuning knob, so changing it is a data card and does not move the effective-config hash.
- Ledger: `<hero state dir>/savings-pot.jsonl` (`savingspot.FileName`), append-only, one `credit` or `spend` line per entry with a unique key; a repeated key books once, so a retry after a crash costs nothing. The balance is replayed from the file, never stored.
- Income: `savingspot.Feed.Observe(totalGold, now)` takes the hero's purse plus stash gold at each reading. A rise is income; the part of it that is above the upkeep reserve (`Feed.Reserve`: potions, repair, the merc revive share) is multiplied by the rate and credited, with the rounding remainder carried so nothing is lost. A fall (a purchase, a repair, a payment) credits nothing and lowers the baseline: spending is never refunded and income is never counted twice. The first reading after a start only sets the baseline.
- The pot is a reservation, not a second purse: the gold stays in the stash. A buy takes its price from the pot (`Pot.Spend(orderKey, price)`, ErrInsufficient when short) and pays the stash through the ADR 0029 path (`PayGold`); both are idempotent by the same order key.
- Measured runs: `Feed.Measured` makes Observe inert, so a lab, soak or gate hero never sets anything aside (the lab stand-in is unchanged).
- U: the reading source. A rise between two snapshots that is not income (a gold transfer between purse and stash keeps the total, so it is safe; a sale credited at once is income by design) has not been checked on a real run. The wiring that feeds `Observe` from the snapshot, and the Payer that reads the pot, are card ladderpayer (TASK-76047).
