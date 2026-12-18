# Safereplay: time left at each safety line, replayed from the night logs (2026-12-18)

> status: analysis, offline, no run and no game (card safereplay, TASK-75056). Follows `docs/probes/fable-review-fbsafety-2026-12-18.md` (review C, M1/M2). Tags: V = verified (read from the log lines by the script, how is said), U = unverified judgment or a limit of the method.

## What was replayed

- 14 finished Sorceress runs from the lab night dirs: arms GK (3 runs), GK2 to GK4, GL1, GL2 (the first night dir) and GQ1 to GQ5, GQG (the "-L" night dir; the voided restart copy is not used). One `*_Sorceress_*.bot.log` each, 150 to 220 MB. 641 deaths (V: `character died` lines). Counts differ from the review's 445 because it read ten runs and more arms are in here.
- Script: `python3 -I tools/safereplay/safereplay.py scan OUT LOG...` then `... summary OUT`. Standard library only, one pass line by line, a 30 s ring of life readings, never a whole file (about 16 s for all 14 logs). Per-death rows: `tools/safereplay/data/deaths.tsv`; trips and guard refusals beside it (the per-fight file is regenerated, not committed).
- Clock (V): the journal field `vtMs` (and `t` of `nav.trace click`) is the game clock; it runs several times faster than the wall clock in these runs, so every second below is game time. Life (V): the journal field `hp`, percent of max life, present only while a fight is open. A "last reading above N" is therefore the last logged reading, not a continuous trace; its resolution is the 0.1 to 0.5 s between fight lines (U on the exact error, small against the medians).
- Death time (U) is the clock of the last line before the `character died` line, which has no clock of its own.

## Table 1: time left at each safety line, per death (V, n = deaths with a reading)

Seconds from the last reading above the line to the death. Lines are the defaults: drink 55 (`combat.drinkLifePct`), early portal 40 (`combat.portalEarlyPct`), chicken 25 (`combat.chickenPct`).

| Line | n | median | p25 | p75 |
|---|---|---|---|---|
| last reading above 55% (drink line) | 635 | 3.84 s | 2.16 | 6.52 |
| last reading above 40% (early portal line) | 639 | 2.56 s | 1.36 | 4.48 |
| last reading above 25% (chicken line) | 640 | 1.60 s | 0.88 | 3.08 |
| last potion decision (`act` drink-*) before death | 551 | 1.92 s | 0.92 | 3.96 |
| last portal decision (`act` town-portal) before death | 400 | 1.26 s | 0.00 | 2.00 |

- 241 of 641 deaths (38%) had no portal decision in the last 30 s; their 40% line was 3.08 s (median) before death. 90 had no potion decision in the last 30 s.
- Portal decisions that preceded a death: 397 of 400 were taken at 25% life or less, none above 40% (median 22%). 335 of the 400 came less than the measured median cast-to-zone (2.60 s, Table 2) before the death.
- Per arm, the share of deaths whose 40% line is under 6 s: GK 203 of 253, GL 109 of 136, GQ 226 of 252 (80%, 80%, 90%), so the headline is not one arm.

## Table 2: portal cast to zone, measured (V for the pairs, U for what counts as "the cast")

Pair: the first journal `preempted_by ... act town-portal` of a fight, to the first game-clock line after the next `zone entry` into a town area, within 20 s, no death between. 716 completed trips.

| Measure | median | p25 | p75 | p90 |
|---|---|---|---|---|
| decision to zone entry | 2.60 s | 1.72 | 3.52 | 9.96 |
| decision at 25% or less (n 380) | 2.92 s | | | |
| decision above 25% (n 336) | 2.44 s | | | |

- The guard's own number is 6.0 s (`bot.portalCastMs` 3000 plus `bot.portalWalkMs` 3000). The measured median is less than half of it (U: the walk part of the knob is not in "zone entry"; the decision to zone entry is what the hero has to survive). The p90 and the tail (max 34.9 s) are most likely decisions that did not become a cast at once, or a later zone entry that was not this portal (U); do not read them as cast times.
- The life percent at the decision moves the time by 0.5 s at most, so the cast is not slower when the hero is nearly dead (V on these pairs).

## Table 3: could the cast have finished from the line? (V, over deaths)

| Question | deaths | share |
|---|---|---|
| time left from the 40% line under the guard's 6 s | 536 of 639 | 83.9% |
| time left from the 25% line under 6 s | 563 of 640 | 88.0% |
| time left from the 40% line under the measured median 2.60 s | 320 of 639 | 50.1% |
| time left from the 25% line under the measured median 2.60 s | 443 of 640 | 69.2% |

Headline: in about 84% of the deaths the 6 s portal cast could not have finished from the 40% line; against the measured median (2.6 s) it is still half, and from the chicken line 69%. All numbers are conditional on a death (selection, U): they size the problem for the dying fights, not the fights that were survived.

## Table 4: predicted against observed loss (V counts, U reading)

- Life loss per second over the 5 s before death: median 15.0 points, p25 11.1, p75 19.0, max life at death median 115 (V; net of potions, from life 5 s before death to 0). The review's 10.8 came from the death line trail and fewer runs; the order is the same.
- Fights with damage (70 438 fights logged, those with `damage` above 0): per-second loss median 1.7, p75 4.2, p90 8.5 points. The deaths are the far tail of this; a typical fight is not near the limit.
- Cast-guard refusals (`portal cast refused: expected damage N over 6.0 s`, first per 10 s, n 415): predicted median 5426 points over 6 s; the observed loss over the next 6 s (life at the refusal minus the lowest reading in the window) has a median of 2.3 points. Predicted over observed, for refusals where the observed loss is 1 point or more (n 246): median 604, p25 179, p75 1741. In all 415 the prediction is at least half of the current life, so the guard refuses by construction; 51 refusals (12%) were followed by a death within the window.
- Reading (U): the estimator is off by two to three orders of magnitude, as review C finding 2 said (points read as percent); the observed loss is the number the leave rule would use. The loss per refusal in the window is a lower bound on the loss without a refusal, because the hero drank or fought on.

## What this sizes for the other review C cards

- leavetime: a leave decided on time left needs a lead of 2.6 s (measured median cast) plus margin before the death; from the 40% line the median hero has 2.56 s. That is roughly zero margin, so a leave on the 40% line alone does not help in half of the deaths; it has to start earlier, near the 55% drink line (median 3.84 s left), or on a smoothed loss rate (loss 15 points per second against 115 life).
- guardone: the refusal prediction needs no more proof that it is wrong (three orders of magnitude); the replacement can be validated against `refusals.tsv`.

## Limits

- Selection: deaths only. No survived fight enters Table 1 or 3.
- Readings exist only in a fight; a hero that dropped through a town trip or a loading screen has no reading in between (U).
- Sorceress only (V: the file name filter). No Paladin log was read.
- Not verified live; the numbers are from logs of an earlier pin (GK pin before portalfix, portalclick, sldrink, portalgate per the review; the GQ pin is a later one, so arms are not pooled for a causal claim).
