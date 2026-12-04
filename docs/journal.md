# Decision journal and `d2why`

> status: current (card whymvp1, 2026-12-04). Log only: nothing here changes what the hero does. Source: `docs/research/bot-troubleshooting-tools-2026-12-04.md` sections 3 to 5 (owner approved the MVP order 2026-12-04).

## Why
Most of the week's defects were found by grepping a log after the run, and in several the reason was never written down. The journal makes the decision ring, the refusals, the board run status and the auto-start hold durable log lines, with reason CODES and params; `d2why` reads them.

## Schema
One log message, `journal`, written through the bot's normal logger (JSON lines, so the token redaction of `internal/logx` applies). The field `ev` names the event. Every line carries `vtMs` (bot clock in ms, the same time base as the 1 Hz `tick` line). Lines are written on CHANGE only; the `tick` line stays the only per-second line.

| ev | written when | fields |
|---|---|---|
| `decision` | the decision ring opens an entry (a change of family, reason code, area or params; `explainTick`, `internal/bot/explain.go`) | `code` (whyline code), `family` (chain family), `area`, `held` (ticks the previous decision held), `p.<name>` (the whyline params, 120 characters at most) |
| `refusal` | a standing refusal appears (`act=set`), its need changes (`act=change`), or it ages out after 10 minutes (`act=clear`) | `what`, `need` (words, 200 characters at most), `code` (need code), `wake` (the fact that ends it), `count` |
| `run` | a board run changes status or code, compared every 5 s of bot clock (`boardJournal`, `internal/bot/journal.go`) | `quest`, `chunk`, `from`, `to` (`queued running held awaiting handing_in parked`, or `closed` when it left the live list), `code` (the run's reason code) |
| `hold` | the board's auto-start hold text changes, including back to none (`setWhyLocked`, `internal/questboard/auto.go`) | `code` ("" = cleared; classified from the text by `holdRules`, `other` for an unknown wording), `why` (the text) |

Assumptions (U): the hold has no code of its own in the board, so `code` is classified from the words and the words stay in `why`; a run that finished or stopped is seen as `closed` only at the next 5 s comparison; the `decision` line writes the whyline code the board path sets (coarse for board steps: V `internal/bot/questboard.go` sets one code for all of them).

Existing lines the reducer also reads (the degraded mode): `tick`, `minute`, `act gate met|unmet` (`quest`, `short`), `quest board: <q>/<c> parked: <why>`, `quest board: starting chunk`, `quest auto-start held back` (`why`), `boss run` (`boss`, `killed`, `err`, `elapsed`), `boss run cancelled from outside`, `combat kill` (`monster`, `boss`), `death`, `town trip`, `split`, `invariant <name>`.

## `d2why`
```
d2why run.log                       final state, held back now, anomalies, held-back timeline, profile
d2why -why Andariel run.log         why is that boss or quest not starting
d2why -json run.log                 the model as JSON
d2why -f run.log                    follow the file, reprint every 5 s when it grew
tail -f run.log | d2why -           the same through a pipe
```
- Final state: area, chain family, goal, step, level, last decision, board runs.
- Held back now: the standing act gates (with their `short=` items), parks with their codes, the auto-start hold, refusals with need and wake, each with its age.
- Anomalies: the same three checks as the watchdog rows below, derived from the log (gate flapping, boss killed outside a boss run, no gate line anywhere).
- Timeline: held-back events in game time; a run of gate entries of one quest folds into one line; a park shows the decisions before it.
- Profile: game minutes per area and per chain family (from `tick` lines; from `minute` lines when there are none), parks, town trips, deaths, splits.
- `-why NAME`: a verdict and its evidence for a boss or quest; NAME is matched against the quest ids and boss names of the board data. Order of the verdict: boss run killed it; the general fight killed it outside its chunk; its chunk is parked; the act gate is unmet; the auto-start hold; gate met but no run; never evaluated.
- DEGRADED mode: a log without any `journal` line (recorded before this card) is reduced from the existing lines above, and the report says so in its header and `-why` in its evidence. Decision codes, refusals and run status changes are not available there. Time before the first `vtMs` stamp is placed just before it.

Reducer: `internal/journal` (stdlib only, no bot import). Golden outputs: `internal/journal/testdata/*.golden`; the two input excerpts are small reconstructions that follow the real line shapes (`degraded.jsonl` mirrors the act gate lines quoted in `docs/probes/andariel-heldout-sorceress-2026-12-03.md`; U: they are not a raw lab log, no recent lab log with these lines was on the worker host when the card ran).

## Watchdog rows
In `docs/invariants.md` (`boss-gate-unevaluated`, `boss-killed-outside-chunk`, `gate-flapping`); they log the usual `invariant <name>` line and count on the minute line.
