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
| `attempt` | a boss run ended (card bosslog), written next to the `boss run` line | `boss`, `path` (`board`), `class`, `cause`, `detail`, `killed`, `why` |
| `stall` | a board run stays `running` with no status change and no kill for 20 game minutes (U: the 20 is a guess), once per status (`journalStall`, `internal/bot/journal.go`) | `quest`, `chunk`, `mins` |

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

## Path, attempt classes, leveler guard (card bosslog, owner decisions 2026-12-04)
Design and evidence: `docs/research/boss-kill-quality-and-leveler-2026-12-04.md`.

- `path=board|leveler`. `combat kill` of a boss (`boss=true`) says `path=board` while a board boss script runs (`Runner.setBossRun`, `Fighter.SetBoard`) and `path=leveler` otherwise (the leveler's plain clear met the boss). The `boss run` line says `path=board` (it is a board run by definition). A kill with `path=leveler` is labelled LEVELER-KILL by `d2why` and never counts for an official or gate result: `scenario.ClassifyMeasured` turns a GREEN whose boss kill was only `path=leveler` into VOID (rerun the seed; `docs/official-rows.md`). A log without the field keeps its old reading.
- Attempt class. `boss run` gains `class` (`kill`, `behaviour`, `power`, `void`), `cause` and `detail`, from `internal/attempt` (one rule shared by the writer and the reader). Closed set: behaviour causes `never_started` (detail gate, park, hold), `nav`, `left_route`, `stall`, `misfire` (detail cast, retreat, heal); void cause `harness`; power cause `died_behaving_correctly` only. Power must be shown positively: the hero died (or left the game with every retreat trip used), the retreat fired, a trip completed and fighting went on after it, and fighting came before it; anything else is behaviour or void. Signals are the boss run's error text and phases (V: `internal/boss/run.go` phase names); U: `boss.Result` carries no potion count or staging flag, so the rule cannot check the belt rose after a trip and does not check that the run started staged. `never_started` is not a boss run line: `d2why -attempts` derives it from the standing gate, park and hold state at the end of the log.
- `d2why -attempts run.log` prints the counts per class and cause, the list, the standing never-started reasons, leveler kills and stall events. It reads `journal ev=attempt` lines when the log has them, else the `boss run` lines (class fields, or derived from killed, err and phases for older logs).
- Leveler guard (data). A plan row may carry `boss_guard: "<boss>"` (`Step.BossGuard`, `progression-normal.json` area 37 carries `"Andariel"`). While the board is on, the boss's act gate is unmet (`act gate unmet` state of its quest) and the boss is not dead, `bossGuardExclude` (`internal/bot/bossguard.go`) adds that boss's level to the picker's exclusion set, in `guardedAreasNoFarm` so every picker starts from it; the area comes from the boss's encounter row (`internal/boss/encounters.json` `stage.area`), no area literal in Go. Only the boss level is closed; Catacombs 1 to 3 stay farmable. It is independent of which plan file is active (the Paladin runs level plan v3 without area 37, the Sorceress the progression fallback with it): `TestBossGuardTreatsBothPlansTheSame`. No knob: it ships on and removing `boss_guard` from the row turns it off. The earned hero then waits for the gate items (torso) before Andariel, as the design doc section 1.5 (a) says. The log reason is `bossgate=<area name>` in the guard line of the picker.
