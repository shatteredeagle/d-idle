# Postponed-item triggers of R3-final 4.2, re-check 2026-12-25

> status: current, 2026-12-25. Card `trigrecheck` (TASK-75780), tracker TASK-75278 box 14. Re-check of `docs/probes/postponed-triggers-2026-12-22.md` (card `trigcheck`, merged), which stays the home of the trigger list and of the "how to re-run" rules. `IMPLEMENTATION.md` does not exist and is not needed. Read-only; no game, no arm run.

Tags: V = command run or file read for this check, S = relayed from a card, U = not measured. Triggers: `docs/research/architecture-review-2026-12-20/R3-final.md` section 4.2 (V, 9 rows).

## Who reads the list

Nothing in `tools/` or the process docs reads `postponed-triggers-2026-12-22.md` by itself (V `git grep -n postponed-triggers origin/main -- tools docs/process lanes AGENTS.md` finds only BACKLOG, INDEX, OWNERS and STATUS lines). The "weekly hygiene tick" is the coordinator's Monday pass, a person or agent following the doc's "How to re-run" section. Next ticks: 2026-12-28 and 2027-01-04. Open point for the coordinator: if a script should read it, that is a new ops card (a counting script for rows 1 and 4 does not exist either).

## Table (values on 2026-12-25)

Trigger texts are unchanged and are quoted in the 12-22 doc and in R3-final 4.2; this table lists only the measure and today's value.

Arm data on this box that carries the new tip: `~/.cache/andyrecert/night-2026-12-23-AA` and `-AB` (act2v fresh arms of other classes and level arms, 2026-12-23; V `find night-2026-12-2[345]* -maxdepth 5 -name '*.bot.log*'`). They are not Paladin control arms, so rows 1 and 2 stay unmeasured.

| # | Item | Measure | Value on 2026-12-25 | Fired |
|---|---|---|---|---|
| 1 | One survival decider (S4) | pair rate on 4 Paladin control arms (no script) | no Paladin control arm on the new tip (V find above); U | no (cannot have fired; not a "no" reading) |
| 2 | The Frame | row 1, or a card adding a 13th local memo | row 1 not fired; no memo card searched card by card (U) | no |
| 3 | Trip gateway (S3) | share of `town entry` lines whose `"cause"` starts with `unattributed` (or is missing), over 15 percent | 6 arms of 2026-12-23: 3.5, 1.0, 1.3, 1.6, 1.9, 3.2 percent (V: zstdcat/cat of each `*.bot.log*` through `python3 -I` counting `cause`; note the field is JSON `"cause":"..."`, the 12-22 doc's `cause=unattributed` grep matches nothing) | no |
| 4 | One admission (S6) | `hold:not_ready` refusal time over 2 vh in an earned arm while the act gate says go | refusal journal lines per arm 1335, 2184, 23768, 102651, 17444, 236201 (V grep -c). The count is lines, not virtual hours, and the act gate state was not read (U: no script) | unknown (not "no"); a script summing `vtMs` per refusal is the missing piece |
| 5 | Deep determinism pair | fork lockstep level install on the fork's private remote AND a triggered stage | not checked (U); the second half is false while rows 1 and 2 have not fired | no |
| 6 | Coverage arms, census, P4, P5 | owner answers A1 for coverage AND P1 to P3 done | `docs/decisions.md` A1 (2026-12-20) is the census rule, not the coverage question (V); P3 cards TASK-75352 and TASK-75353 are `status: Verify` (merged, not Done; V `git show origin/main:<card>`) | no (no coverage answer) |
| 7 | Per-class tunable sheet | P3 done AND drink-source cards merged | TASK-75352/75353 (P3) and 75296/75297/75298 (drink source) are all `status: Verify`, i.e. merged (V `git log origin/main --grep` shows the auto status sync after each merge, except 75352 which has no such line: U) | MET BY MERGE, not Done: coordinator decides whether "done" means Done or merged; if merged, file card `tunesheet` |
| 8 | Farm gold when poor | Sorceress experiment says still poor before clvl 16 | closed "unclear by the fixed rule" (S, cards 75253/75276) | no |
| 9 | d2d process reuse / fewer savepoints | measured arm pair, over 10 percent CPU saved | TASK-1598, 1599, 1600 `status: Deferred` (V); no pair run | no |

## Exempted knob

`bot.crowdTripBreakMin`: removal date 2027-01-03 by the git merge date (9 days left on 2026-12-25), 2027-01-05 by the card brief; use the earlier. The 2026-12-28 tick must file the decision card (constant or revert); open card `crowdtripdec`.

## Fired today

Row 7 only, and only if "P3 done" means merged. No other row fired; rows 1 and 4 are unmeasured, not clear.
