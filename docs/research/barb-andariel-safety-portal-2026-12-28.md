# Barbarian G1 fail: why the Andariel runs are cancelled (2026-12-28)

> status: research note, card barbsafety. Tags: V = counted from the arm logs (`~/.cache/andyrecert/exp-g1-bar-2026-12-27/level.fresh-andariel-bar-b-<seed>/out/*.bot.log.zst`, pin d07a200e9c, seeds 129359 to 129362); J = my reading of the cause. No play code was changed.

## What the arms show (V)
Counts over the whole arm, Andariel boss runs only where stated.

| arm | result | Andariel runs cancelled from outside | by cause | cancelled with no healing potion in belt or pack | town trips | trips that started with 0 healing potions | median gold at a trip |
|---|---|---|---|---|---|---|---|
| 129359 | RED | 30 | town trip due 12, safety town-portal 12, died 2 | 16 | 528 | 339 | 45 |
| 129360 | RED | 99 | town trip due 34, safety town-portal 24, safety drink-life 23 | 47 | 552 | 327 | 61 |
| 129361 | GREEN (3356 vmin) | 7 | town trip due 3, drink-life 2, town-portal 2 | 4 | 496 | 360 | 35 |
| 129362 | RED | 5 | no progress 2, town-portal 1, town trip due 1 | 1 | 555 | 356 | 37 |

- Most common trip reasons in every arm: recovery restock (about 170), heal below the resume line (58 to 80), poverty (25 to 41), "0 healing potions" (36 to 46), no town portal scroll (30 to 34 in two arms).
- The guard's "potion burst" rule (5 drinks in 20 s with 5 or more hostiles near turns the next drink into a town portal, `bot.potionBurstN` 5, `bot.potionBurstSec` 20, `bot.potionBurstHostiles` 3 in the knob table, 5 in the logged lines) fired 282, 175, 162 and 265 times: it is the guard's main portal cause, on the way and in the fights.
- Cancels with a safety portal at life 66 to 73 percent exist (arm 129360: median life 72 percent over the portal cancels whose safety decision I could match within 5 s, n=7), but they are 12 of 30, 24 of 99, 2 of 7 and 1 of 5 of the Andariel cancels: a quarter to a third, not the whole story.

## Answers to the three questions
1. Is the safety-portal threshold class-specific? J: not the first suspect. The percent at which a portal is chosen is not what the logs point at; the portal fires from the burst rule and from low belt, not from a life line alone. The burst rule is one global number (5 drinks in 20 s); a Barbarian at this level (maxLife 143 in the sample) drinks small potions often, so five drinks come quickly and the rule turns the sixth into a portal. Whether the number should differ by class is the lever below.
2. Is potion supply short at the gate? V yes, and it is the larger fact: 60 to 70 percent of town trips start with 0 healing potions, the median gold at a trip is 35 to 61, and arm 129360 logged 7 refusals "Andariel needs 2 potions, have 0" before its runs. The arms are poor: gold, not the line, limits them.
3. Does the arm lose more by cancelling than by fighting? J: cancelling costs a portal scroll, a town trip and the restock gold each time (about 500 trips per arm), and the arms have no gold for it. The one GREEN arm cancelled 7 runs and then killed, so a few cancels are survivable; 99 are not.

## The one change I propose (a test, no play code)
Raise `bot.potionBurstN` from 5 to 7 for the Barbarian row only, as a lab ARM KNOB (the lab already passes `bot.deathPauseResumeMin=30` this way), and measure: portals from the burst rule, trips, gold at trip, Andariel runs cancelled, kills. Why this one: it is the guard's largest portal source, it is data (a knob on the arm, no Go literal), it is easy to undo, and it tests whether fewer burst portals leave the hero fighting with the potions it has. If it wins, the value moves into the Barbarian profile data (`internal/combat/classdata`, the profile's safety numbers; build flexibility: not a Go literal and not a knob named after a skill), with its own card.
- What it will NOT fix (J): the poverty. If the arm still has no gold, the effect will be small. The second lever, one change per night, is the Barbarian's income or spending (why gold is 35 to 61 at 500 trips): not examined here.
- Earned arm test for lane-lab: row `level.fresh-andariel-bar-b`, the pin's tree, arm knob `bot.potionBurstN=7` beside `bot.deathPauseResumeMin=30`, same seeds, Earned label required, 10 seeds, same stop-loss; compare with the baseline above (1 of 4 judged GREEN).

## Not examined / unknown
- Whether "town trip due" (the largest single cancel cause) is mostly the burst portal's follow-up or a supply line: the log's cancel cause does not say.
- The gold flow (what the Barbarian spends on besides potions: merc, gear).
- Arms 129358 and 129363 to 129365 were stopped and not judged; not read.
