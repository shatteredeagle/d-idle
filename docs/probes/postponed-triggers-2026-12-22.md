# Postponed-item triggers of R3-final 4.2, first check, 2026-12-22

> status: current, 2026-12-22. Card `trigcheck` (TASK-75360), tracker TASK-75278 box 14. Home of the trigger list (IMPLEMENTATION.md does not exist, V `ls`). Read-only check; no game, no arm run.

Tags: V = command run or file read in this branch (command named), S = relayed from a card or review text, U = not measured. Source of the triggers: `docs/research/architecture-review-2026-12-20/R3-final.md` section 4.2 (V, read in this branch).

## How to re-run

Who: the weekly hygiene tick (the coordinator's Monday hygiene pass; the lab lead supplies the arm folders for rows 1, 3, 4, 9). When: every Monday, and the day a card named in the "fires" column merges. A fired row is not discussed: file the named card the same day. Re-run means: run the measure column, write the new value and date into the "value" column of this file in a docs card of the ops lane.

Arm data: no run folder with a `bot.log` from a tip that contains `drinkgate`, `causefields` (75246 merged 2026-12-21, V `git log origin/main --grep agent/causefields-bot`) or `stallroot3` (merged 2026-12-22, V) exists on this box (V `find <lab data dir> -maxdepth 3 -newermt 2026-12-21 -name 'bot.log*'` printed nothing). So every arm-based row below has value "no data" today. That is a real reading ("cannot have fired"), not a guess, but it is also not a "no".

## Table (9 postponed rows of 4.2)

| # | Item | Trigger text (4.2) | Measure today | Value on 2026-12-22 | Fired | If fired, file |
|---|---|---|---|---|---|---|
| 1 | One survival decider (S4) | same-kind life-potion pairs within 1 virtual s above 8 percent of life potions in at least 3 of 4 Paladin control arms AND `emitter` shows two emitters in over half of the pairs | `python3 -I tools/provingground/rowmetrics.py --json <4 control arm dirs>` gives the arm rows (V tool exists); the pair rate has NO script yet (U: no pair or emitter code, V `grep -n -i "pair\|emitter" tools/provingground/rowmetrics.py` printed nothing). Needs the potion lines of `bot.log` joined to the `emitter` field | no data: no control arm on the new tip (V find above); the 4 Paladin controls are "lab schedule, no card" in fable-gaps R3-6.3b | no (cannot have fired) | card `pairrate`: add the pair and emitter columns to `rowmetrics.py --panel` (S, lab lead reads); only then S4 to Opus singly |
| 2 | The Frame (S2 first half) | two owners need the same derived fact in one week and a card would add a 13th local memo; or S4 fired | human trigger: a card brief that adds a local memo. Measure: row 1, plus `git log origin/main --since="7 days ago" --grep "memo"` read by the coordinator | row 1 not fired; no memo card seen (U: not searched card by card, only row 1 checked) | no | follows row 1 |
| 3 | Trip gateway (S3) | after item 6 lands: over 15 percent of town entries still carry no cause, or item 4's reading shows per-reason gates fighting | per arm: `grep -c '"msg":"town entry"' bot.log` (total) and `grep '"msg":"town entry"' bot.log \| grep -c 'cause=unattributed'` (the `unattributed:` prefix is what `internal/bot/townentry.go` writes for no cause, V read of `townentry_test.go` line 69); ratio = second / first | item 6 landed (75266 hero 281a4c504 and 75246 bot 38e76c8eb, both V git log); no arm on that tip, so no ratio (field names `emitter` and `cause`: V `townentry.go:76`) | no data | card `tripgate` (Sonnet), brief: per-reason gate table first |
| 4 | One admission (S6) | an earned arm held by `hold:not_ready` over 2 vh in total while the act gate row says go | `grep -c 'hold:not_ready' bot.log` per earned arm (the refusal code is `hold:`+Need from `internal/bot/outcome.go:256`, V read); the 2 vh total needs refusal timestamps summed (U: no script) | no data (no earned arm on the new tip on this box) | no | card `admission` (Sonnet) |
| 5 | Deep determinism pair | the fork's lockstep level install is on the fork's private remote AND a stage needing it has been triggered | `git -C <fork checkout> ls-remote origin` and look for the lockstep branch | the fork checkout is not present as a git repository on this box (V `ls -d <fork checkout>/.git`: no such file); remote state U | unknown, second half (a triggered stage) is false anyway since rows 1 and 2 have not fired | no card; fork lead reports on the next lab day |
| 6 | Coverage arms, knob-hit census, P4, P5 | owner answers A1 after the class and act opening settles, AND P1 to P3 done | `grep -n "A1" docs/decisions.md` (no entry, V empty for "A1" as an answer; fable-gaps R3-A1 says decided by the owner 2026-12-20 for the census rule, not for the coverage question); P3 = TASK-75352 and TASK-75353, both `status: Proposed` (V `grep ^status` of the two cards) | A1 answer for coverage: none found (V); P3: not done | no | card `coverage` only after both |
| 7 | Per-class tunable sheet (about 60 values) | P3 done and drink-source card merged | P3 as row 6; drink-source card merged (75296/75297/75298, S fable-gaps R3-5) | P3 not done (V as row 6) | no | card `tunesheet` after 75352 |
| 8 | Farm gold when poor (one arm) | Sorceress experiment shows the tip's reference build still goes poor before clvl 16 | the experiment is closed "unclear by the fixed rule" (owner 2026-12-21; S, cards 75253 and 75276, fable-gaps R3-7a) | trigger text not met: no reading says "still poor" (S) | no | none; reopens only if the owner re-runs the arms |
| 9 | d2d process reuse or fewer savepoints | one measured arm pair shows over 10 percent arm CPU saved with xp lost per death not worse | cards TASK-1598, 1599, 1600 (V: all `status: Deferred`); an arm pair on the lab engine with and without the knob, `rowmetrics.py --json` on both, CPU from the arm's own `RUN.txt` (U: field name not checked) | no pair run | no | none; owner cards already hold it |

## The one exempted knob

| Knob | Merged | Removal date | Rule | State on 2026-12-22 |
|---|---|---|---|---|
| `bot.crowdTripBreakMin` (default 10, V `internal/env/tuning_bot.go:270`) | the card brief says 2026-12-22; `git log -1 --format=%cd ef7de74410` says 2026-12-20 20:47 (V, ancestor of origin/main) | 14 days after merge: 2027-01-03 by the git date, 2027-01-05 by the card brief. Use the EARLIER date, 2027-01-03, until the coordinator says otherwise | lever-freeze rule 2 (V `docs/research/lever-freeze-2026-12-20.md` line 8): by that date the knob is a constant, or the card is reverted. R3 4.3 adds: a switch older than 14 days is reverted, not waited on | open, 12 days left; the live read of the breaker is pending (fable-gaps R3-1a). Decision needed by 2027-01-03: constant if the live read shows it fired usefully, else revert `crowdtrip` (ef7de74410) |

The weekly tick on 2026-12-28 and 2027-01-04 (V: Mondays; 2027-01-04 is the first Monday after the removal date, so the 2026-12-28 tick must file the card) must list this knob.

## Open points for the coordinator (not decided here)

- Merge date discrepancy for `crowdtrip`: 12-20 (git) against 12-22 (brief). Two days matter.
- Rows 1, 3, 4 need counting scripts that do not exist; a one-card `pairrate` (rowmetrics columns) would make three rows measurable. Proposed, not filed.
