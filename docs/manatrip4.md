# manatrip4: the out-of-mana retreat at PackDanger 2

> status: card TASK-76278. Offline read of the fabletrack arm and a small rule change; not verified live.

## Evidence (V: read from bot.log of arm exp-fable-sorcb-2027-01-01, seed 129557, 28.4 vh, pin e7c2c537ca)
- 1821 back-offs, all the AttackChoice Retreat verdict "out of mana, not safe to stand". 1386 are step 1 (new episodes); steps 2 to 8: 280, 79, 37, 20, 11, 5, 3.
- Episodes (step 1): 1166 at danger 2, 131 at danger 1, 89 at danger 0. Life was 50 percent or more in all 1386.
- 983 of 1386 had no mana potion (belt or pack, from the last minute line). 522 had 3 hostiles or fewer, 1017 had 6 or fewer.
- What followed: 896 of 1386 episodes (65 percent) saw a kill within 10 virtual seconds. None of the 32 deaths of the run fell within 30 vs of a back-off (death times use the last journal vtMs, so approximate).

## Cause
- Not a regression of attack.go: it is unchanged between the old pin f72e6fe6d2 and e7c2c537ca (`git diff`, V). The ladder rule came from packfight dd208fa9f2 (melee classes) and manaidle de3fb6184f (clvl under 12); a caster at clvl 12 or more with no potion at danger 2 never had a way out except the back-off cap (8 steps).
- The "old pin 9-21 per vh" baseline does not reproduce from logs: the old-pin sorc-b arm exp-g1-sorc-2026-12-27 shows 28 to 96 back-offs per vh (10 seeds, median about 62), the new pin 64 to 122 (4 seeds). So the gate figure counts something else or another row; the rule below helps either way (V counts, U for the gate).
- Mana potions run out because a poor caster holds only RecoveryManaFloor 2 (S).

## Options weighed (counts from the 1821 lines, stale potion state from the minute line)
| rule | back-offs removed |
|---|---|
| no potion, danger 2, pack within the melee pack (3) | 580 (32 percent) -> about 44 per vh |
| same, pack up to 4 | 737 |
| same, pack up to 6 (twice the melee pack) | 1008 (55 percent) -> about 28 per vh |
| no potion, danger 0 to 2, pack up to 6 | 1024 |
Retreat once per episode only helps 435 of 1821 (steps 2 and up): too small.

## Change (internal/resource/attack.go)
A hero with no mana potion in belt or pack (`Belt.MP`, `HaveMP`), a weapon skill, life at or above MeleeMinLifePct, PackDanger exactly 2 and at most `meleePack` hostiles swings instead of retreating. It reads the skills and the pack limit from data (no class literal); a melee class already swings. Existing pinned cases (elite pack of 6 at danger 2, blunt and weak-pack rungs, manaidle knob off) still retreat.

## Proposal for the owner (not applied, Numbers/knob)
The pack limit of twice `resource.meleeMaxPack` (6) removes 1008 of 1821 (about 28 per vh) but contradicts the pinned "early, elite pack" test (6 hostiles at danger 2 retreats). It needs a new knob or a changed pin; decision wanted.

## Tests
attack_test.go: Sorceress and Necromancer, potion in belt, potion in pack, danger 3, pack of 4, hurt hero, no weapon skill. combat reach_test.go TestIgnoreReasons: a simulated no-damage monster now ends on IgnoreTime instead of IgnoreNoProgress (still ignored).

## Lab re-read (not done)
Re-run sorc-b with the fable24 reader: back-offs per vh and deaths per vh, same seeds 129557 to 129559.
