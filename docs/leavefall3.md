# leavefall3: crowd episodes with no action, and the potion lines

> status: card leavefall3 (TASK-76258), merged not verified live; the lab read is the live check.

## Counter (fabletrack gate 2)
- New log line `combat leave-episode` (fields from, canRetreat, hasPortal, life, crowd, adjacent), written by `noteLeaveEpisode` (internal/combat/safety.go): the first none verdict of leaveFall after `leaveEpisodeQuiet` (10 s) without one. One line per crowd episode, whatever the tick rate. The 30 s `leave-fall to=none` line stays, it is not the counter.
- Counting rule for tools/fable24-read.py (outside this card's owns, edit named): `if 'combat leave-episode' in l: n['episodes'] += 1`; report `episodes/vh` in place of `lf_noact`. Tag U until a lab read.

## Potion-not-drunk-for-crowd lines
- Source: `drinkSkipReason` ("chose crowd-abandon first"), logged once per 2 s while the verdict stands. Root cause (V, code read of crowdDecide): the abandon branch drank first only when surrounded (adjacent >= crowdAdjacentMax); with fewer adjacent and life under combat.drinkLifePct (55) the hero chose abandon (a walk of several steps plus a cast) with a ready potion in the belt, so the line repeated every 2 s of the walk.
- Fix: crowdDecide drinks first when life < crowdDrinkPct and (surrounded or life < drinkLifePct) and a potion is ready; the cooldown then lets the abandon go on. No knob or default changed. Behaviour change: U, not verified live.
- Other lines remain by design when no potion is ready (cooldown).
