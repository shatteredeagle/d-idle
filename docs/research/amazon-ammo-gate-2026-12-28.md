# Amazon G1 arms: the empty quiver, not a missing bind (2026-12-28)

> status: research note, card amasupply (TASK-76062). Read-only; no play code changed. Tags: V = read in a log or in the named source line, U = computed by me or unverified.

Source note: lane-lab `docs/probes/amazon-pace-2026-12-28.md` (agent/amapace). Log read here: Amazon arm 129381 (`~/.cache/andyrecert/exp-g1-amazon-2026-12-27`, pin d07a200e9c), 3547 `minute` lines.

## 1. "No attack skill is bound" is the ammo gate

- The line `combat no bound attack skill, swinging the basic attack` is written in `internal/combat/fight.go` (PickNoSkill, `p.LeftSkill == 0`). It means the attack list was EMPTY, not that a key is missing (V).
- The list is built by `attackSkills` (`internal/combat/fighter.go`), which ends in `gearFilter` (`internal/combat/gearcheck.go`). That calls `gear.SkillUsable`, which for a bow skill returns false with "quiver empty" when `e.OffhandQty <= 0` (`internal/gear/gear.go`, `ammoProblem`) (V).
- Evidence on arm 129381: of 102409 such lines, 102168 (99.8 percent) were written while the last `minute` line read `ammo` 0; 241 with ammo above 0 (U: counted per line against the preceding minute line).
- `keys` 0 is normal here: the Sorceress arm also logs `hotkey map: not applied` and attacks by skill id through the swinger backend (V: `fighter.go` comment on swingers; Sorceress arm 129351 log). The profile layout (Magic Arrow f1 ... Exploding Arrow f6) is intact in `internal/combat/classdata/profiles.json` (V).

So the Amazon is not unbound; she is out of arrows, and swings a bow in melee.

## 2. The loop: no arrows, no kills, no gold, no arrows

- Minute lines by (ammo above 0, gold at least 100) on 129381: (no, no) 2861; (yes, yes) 409; (yes, no) 269; (no, yes) 8 (U). 81 percent of minutes have neither arrows nor 100 gold, and almost never gold without arrows: the character is broke first, and a broke bow Amazon cannot kill, so it cannot earn.
- Gold is spent early: age 25 gold 1697, age 37 gold 180 (V: `minute` lines), then it never recovers. The potion and portal-scroll visit spends the purse before arrows (the "SXA26685" pattern named in `internal/town/supplypolicy.json`).
- Loot leaves arrows on the ground: `Left alone: plain or inferior item: Arrows` 14+ times (V: loot lines). That rule is the hero lane's.

## 3. The fix already exists and is dark

Knob `town.ammoFirst` (default 0, `internal/env/tuning_town.go:86`; dark-launch row `data/darklaunch/town.ammoFirst.json`, review_by 2026-12-28) makes a launcher hero at or under 60 rounds (`supplypolicy.json`, Amazon `ammoFirstQty` 60, data) buy arrows before potions and scrolls, counts the arrow price in the poverty kit, and sells loot for arrows when the quiver is empty. The bot-lane wiring it waited for is merged (`internal/bot/resource.go:49,82-90`, `kitgate.go:57,201`, `broke.go:78`, `leveling.go:211`) (V). Its own enable criteria ask for exactly this Amazon arm pair.

## ONE proposed change and the lab arm test

Arm test: row `level.fresh-andariel-amazon-b`, seeds as the four red arms (129378 to 129381), Earned, arm knob `town.ammoFirst=1` beside `bot.deathPauseResumeMin=30`, against the existing red arms as the control. Pass: no run sits at 0 arrows under 100 gold for more than 60 vmin (the dark-launch criterion), the `no bound attack skill` line count falls by orders of magnitude, clvl at 1000 vmin reaches the green arms' band (clvl 14 to 18), and the same stop-loss as the Barbarian arm.

If it wins: flip the default to 1 in its own CFG card (this moves the config hash, so it goes alone with tip plus hash and a re-pin of `release/gates.json`), and update the dark-launch row. If the quiver still empties at the 60 reserve, the next data lever is `ammoFirstQty` in `supplypolicy.json` (a data edit, no hash move).

## Not examined

Arms 129378 to 129380 beyond the counts in lane-lab's note; why the first purse of 1697 gold is gone by age 37 (what it bought); the failsafe pause; the loot rule for arrows (hero lane). No game was run.
