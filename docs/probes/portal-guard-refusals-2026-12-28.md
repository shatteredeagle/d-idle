# Portal guard refusals, why the lab count stays above 2 per vh (card portalguard2)

> status: finding, hero lane, 2026-12-28. Tags: V = read in this worktree, U = not verified live.

## Finding
1. The guard itself is not over-refusing on its static prior (V): docs/research/threatobs-refusals-2026-12-25.md read 730 of 730 refusal lines with obsKnown true and expected damage equal to obsDps x 6 s (median life 47.5), so the observed-damage bound of TASK-75267 is already in effect.
2. The metric counts ticks, not decisions (V). `tools/provingground/rowmetrics.py` (lines 398-401) adds 1 per `portal cast refused` log line. `noteCastRefused` (internal/combat/fighter.go) deduplicated on the whole text, which carries the changing expected damage and life numbers, and shared its key (`skipWhy`) with the "not drinking" line. So a hero under attack that the guard refuses every decision tick logged a line nearly every tick; the 2 s throttle almost never matched. Lab counts of 8.5 to 18.5 per vh (and 30 to 49 "episodes" per vh in the 12-25 note) are therefore per-tick counts of a few long refusal episodes.
3. Hence the gate "under 2 per vh" could not be met by guard tuning alone without making the hero die more: what refuses is a low-max-life hero (life 60 or less on 66 percent of lines) losing 3 to 4 life per second, which is the guard working as designed (castGuardMode 2 is the knob that removes it, decided by the paired lab run, see TASK-75849).

## Change (log only, no behaviour, no knob, no config_hash move)
`noteCastRefused` logs the first refusal of an episode and counts the rest; an episode ends after 5 s without a refusal; the next line carries `prevRepeats=N`. Test: `TestCastRefusedOncePerEpisode` (necromancer and lightning sorceress harnesses).

## Data a lab run must capture to settle the per-vh gate (U)
- Arm group on the new pin: `portal cast refused` lines per vh (now episodes) plus the sum of `prevRepeats` (ticks), deaths per arm against control.
- For each episode: life, max life, obsDps, exposureSec, whether a portal cast was attempted within 10 s after (a refusal that is followed by a potion and survival is the guard working; one followed by death in the next 10 s is the cost).
- If episodes per vh stay above 2 on the new pin, the remaining lever is the owner's choice from the 12-25 note (measured cast plus walk time, bot.portalLifePct, or the gate definition), not a code bound.
