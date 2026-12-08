# Danger score: design (card dangerscore, TASK-2023)

> status: current design; ships dark (`combat.dangerScore` 0). Numbers and verdict: docs/probes/dangerscore-2026-12.md. Prior art read: docs/research/priorart/kolbot-ecosystem-deep-read-2026-12-05.md section 2.5 and card 3 (GPL, ideas only, paraphrased). Tags: V verified (how), S source-read, U unverified.

## What decides today (S)
`Fighter.Safety` builds a `SafetyInput`; `Decide` runs the chicken line, then `crowdDecide` (counts: `crowdN` 8 within 8 subtiles, portal at 70 percent, drink at 65, abandon at 15), `farCrowdDecide`, then the life lines (`drinkLifePct` 55, rejuvenation 35). The portal cast is vetted by `resource.CastGuard` (expected damage over the cast, from `MonsterDps`). Missile threats are separate (`threat.go`). Nothing asks "how much damage can arrive in the next 2 seconds against the life I have left above the chicken line". The Neo incident was a count rule (6 to 8 hostiles) that offered a retreat the hero could not walk and never a drink.

## The score
`danger2s = sum over hostiles of attacks_in_window x hit_chance x hit_damage`, `score = danger2s / (life - chicken line)`.
- hit_damage (`HitDamage`): the strongest of attack 1, attack 2 and special 1 (mean of the monstats range) times the monlvl DM percentage of the monster level, plus each elemental slot (chance x mean x the same scale) through the hero's effective resist (`d2.ResistTable.Effective`, the difficulty penalty included). The monster level is the area level (levels.txt) except for bosses (their own).
- window: the horizon (2000 ms) minus the time the monster needs to walk into reach (melee 3 subtiles, shooters 12); attacks = window / `dangerHitMs`.
- elites and bosses: times `dangerEliteMult` (150 percent, U).
- Not Known (the old rules decide alone): a hostile that could reach in the window has no row, no damage term or an unknown monster level; no headroom.

## The decision (`dangerDecide`, first after the chicken line)
- score >= `dangerLeaveAt` (100 percent): drink if a potion is ready and life is at or below `dangerDrinkMaxPct` (90), else the town portal if the cast guard allows it, else a step away if one exists, else the old rules (fight in place).
- score >= `dangerDrinkAt` (60 percent): drink early if a potion is ready, same ceiling.
- below: nothing, the old rules run unchanged (additive; the score never suppresses a drink or the chicken line).
All nine thresholds are knobs of `combat.*` with the defaults above; `combat.dangerScore` 0 is today's behaviour. No class or build literal anywhere: class differences come in through the hero's resists and life, the monsters' through monstats, monlvl and levels.

## Findings that change older code (V)
The monstats damage columns are percentages of the monlvl DM row, not points: Andariel Normal A1 76 to 238 percent of row 12 (8) is 6 to 19. `MonsterDps`, `ShooterPeak` and the readiness `TopHit` read them as points (about 12 times too high at level 12): not changed here (their own cards), listed in the probe doc.

## Not modelled (U)
Attack frames per monster (one knob for all), the hero's defence and block (hit chance is a knob), monster auras and curses, elemental damage on Nightmare and Hell (the El columns are read for Normal only), missile lanes (threat.go keeps those), poison over time.
