# Question answer rates from the records at hand, 2026-12-05

> status: read-only evidence for the owner decision to drop the live questions (card qevidence, TASK-2342; review `docs/design/player-questions-review-2026-12-05.md`, section 8 question 6). No run, no write, no new session. Tags: V = number read from the named record, S = sum computed here from V numbers, U = not readable.

## What was readable

The sessions directories of the recorder (`<state>/sessions/<id>/summary.json`, `docs/session-record.md`) were searched on this host and on the worker host under the lab and state directories (no whole-disk scan): none exist outside the repo. The one summary in the repo is `docs/probes/paladinsmoke/lockstep-summary.json`. Everything else below is the written results of drills: `docs/probes/t0drill.md`, `docs/paladinsmoke.md`, `docs/first-session.md`. No feedback bundle (`report-*.tar.gz`) is in the repo (U).

## The numbers

| Record | Who answered | Opened | Answered | Faded | Rules learned | Answer changed behaviour | Tag |
|---|---|---|---|---|---|---|---|
| Paladin lockstep session, 36 min wall (`lockstep-summary.json`) | nobody, left to fade on purpose | 30 | 0 | 30 | 0 | no | V |
| Container, 20 real minutes (`docs/paladinsmoke.md`, Questions) | one tap through the API | 13 | 1 | rest | 0 | no | V |
| Container hour with a person (`docs/first-session.md`, table C) | the person | 33 | 27 | not stated | not stated | not stated | V (as quoted) |
| t0drill run A, holdout:101 (`t0drill.md`, Result 2) | scripted profile | 6 | 3 | 2 | 0 | none observed | V |
| t0drill run B, cautious | scripted profile | 22 | 14 | 5 (4 open at the end) | 1 (`t1.return` yes, equals the legacy answer) | none observable | V |
| t0drill runs d to h (Result 3): d 23/19, e 20/14, f 11/8, g 21/13, h 14/10 opened/answered | scripted profiles | 89 | 64 | 25 | 4 (d 2 new, f 1, h 1; e and g none) | none: the answers equal the default or hit a guard that blocks the zone anyway | S sum of V |

Scripted profiles are the drill's fixed think times, not people: their answer rate says the card works, not that anyone wants it.

## Reading

- Cards that were opened by a person: one record, 27 answered of 33 (82 percent, V as quoted in the first-session table). That hour is the only human evidence and it has no learned-rule or behaviour column.
- Cards left alone: 30 of 30 faded and the hero played on at the default (V). With nobody answering, a hero still opened about one card per virtual 24 minutes (30 in 707 virtual minutes, S) and 28 of the 30 opened in the first ten minutes (`questions_per_10min`: 28, 1, 1, 0, V).
- Answers that changed behaviour: 0 in every written record. The drill text says so for runs A, B and d to h ("no answer changed behaviour", `t0drill.md` Result 3, "Behaviour"). The learned rules equal the legacy answers or sit on a guard that overrides them (`route guard: blocked tower`). Not one record shows a learned rule that the default would not have given.
- Fight-time points (`t0.retreat.drink`, `t0.unique.fight`) opened only in run B and in run d from carried-over thoughts; in 40 minutes of clean runs e to h none opened (V). The points that fire in practice are `t0.area.toohard` (about half of all cards) and the town chores.
- Saves or profiles holding at least one learned rule: 4 lab per-run stores from scripted drills (runs B, d, f, h) and no player profile (U: none readable here). The audience of a rule freeze is therefore, as far as the records go, test stores only.

## What this does and does not settle

It supports the review's reading (section 1): the shipped questions are nine thresholds with a card on top, and no recorded answer ever changed what the hero did. It does not test whether a person enjoys being asked (H1, TASK-134 stays an open live check): the only human number is the 27 of 33 above. The owner decided on 2026-12-05 to decide now and keep this page for the record.
