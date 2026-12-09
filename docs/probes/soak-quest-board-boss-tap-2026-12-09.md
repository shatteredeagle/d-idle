# Soak linuxsoak2: why Andariel waits at the door (2026-12-09)

Author: research agent. Read-only: bot log of run-20261209-1029 (10:30 to 15:20 EST, `bot.log` plus `bot.log.1`) and code at origin/main. Tags: V = read in the log or code, U = inference.

## 1. Which quest, which gate, what "ready" means
- V `sisters_to_the_slaughter` is the Andariel quest (data/questboard/act1.json: chunk `andariel`, `boss: andariel`, `autoStart: "ready"`, `autoRetry` 2 levels / max 3). Blood Raven is `sisters_burial_grounds`.
- V Two different levels exist. The quest card has a legacy clvl floor of 11 for all families (`legacyFloor`); the log says `route guard: andariel floor=11`, and "Training toward ...: 8 levels to go" at clvl 3. The act gate row (internal/plandata/actgates.json, Sorceress normal) is clvl 18, 6 potions, body armour (`torso: true`).
- V "Ready" (`Offered`, internal/questboard/mode.go:75) is the board state of the chunk: prerequisites met and the floor reached. It is not the act gate. A clvl 10-11 hero is "ready" (floor 11) and short of the gate (18) at the same time; both facts appear in the log.
- V The gate only caps the readiness word: `applyActGates` (internal/bot/actgate.go) lowers a `safe` word to `risky` while the gate is unmet. Gate lines in the log, 14:59: `gate_torso: have no body armour on; gate_level: are 8 under the level 18`.

## 2. Is a tap required?
- V No for this quest class. Andariel is `autoStart: ready`, i.e. `selfStart` in `Exec.autoCandidate` (internal/questboard/auto.go:282): it needs no opt-in, so `quests.autoAll=1` is irrelevant to it (autoAll only opts in `allowed` quests). Docs: docs/questboard.md line 348 (user decision 2026-12-02: no separate boss gate).
- V But the candidate must read `safe` (`cv.Reason != ReadySafe` => "is not safe enough to start by itself; it waits for you"). While the gate is unmet the word is `risky`, so the board never starts it; only a player tap (Start, or Try anyway) does. With `gateOverWall` (default 1) a met gate lifts a margin wall to risky only; auto still takes safe words only (knob text).
- V Therefore "tap Start when you want it" is the meter text for an offered chunk and is literally true while the gate is unmet; once the gate (clvl 18, torso, 6 potions) is met and the margin says safe, the board starts it by itself (countdown, calm, gap 30 min, day cap 6, retry rule). Intended per the code comments; U whether the user intended 18 for unattended play. The 12-09 knob `quests.andarielGateLevel` (default 0 = data row 18; 11 = "SoloPlay line", docs/research/andy11-arm-2026-12-09.md) is the existing lever, and is not in the app preset (V apppreset.go lists only `quests.autoAll` among these; U not checked for the knob).
- V While waiting the hero keeps levelling: farm picker / level plan runs (`level plan: clvl 11 -> area 4 Stony Field`, `farm picker`), and other quests start by itself (Tools of the Trade at 15:19). It does not stand still.

## 3. Timeline (EST, V from the log)
- 11:06 Den of Evil started by itself, 11:19 handed in (the Akara hand-in logged a "no skill point" err, then outcome done).
- 13:54 Blood Raven started, held twice by `needs_gold_farm` (gold < 250), killed 14:07, handed in 14:10.
- 14:14 first zone entry with `merc: alive` (free Rogue, merc level 5 at 14:33, 6 at 15:08).
- Cain quests: no log line (U not yet reachable; not in the board's active set).
- 14:43 and 15:00 "Andariel is ready; tap Start" (countdowns were cancelled by "a fight is on"; no Andariel countdown at all).
- 15:19 Tools of the Trade (Malus) started by itself.
- Gear: `def` stays 14 in every zone entry line from clvl 6 to 11 and `gear equip swaps=null`, `equip (not needed)`: no body armour was ever worn (V from gate_torso on every line). Gold sits at 60-360, below the shopping cost.
- Pace (samples.log): clvl 3 at 10:43, 5 at 11:19, 7 at 12:20, 8 at 12:56, 9 at 13:44, 10 at 14:20, 11 at about 15:00: roughly 1.8 levels/h early, about 1 level per 40-60 min now and slowing (xp per level grows). U: clvl 18 at this pace is many more hours.

## 4. The plateau and options
V Not a forever wait for a tap, but a wait for the gate: the unattended soak will not start Andariel while it has no body armour, below 6 potions or under clvl 18; the torso never arrives because the bot is not buying or finding one (separate defect: gold and the equip chore). So the soak plateaus at the door unless the gear and level gates move.
Options (no implementation):
1. Leave as designed; fix the torso (shop/equip chore buys a cheap body armour from town vendors): small to medium Go change in the town chores, the lowest risk. Level 18 stays, the soak levels up on its own.
2. Set `quests.andarielGateLevel` to 11 or 14 in the app preset (one line in internal/apppreset/apppreset.go plus a darklaunch row; the knob already exists): auto-starts at clvl 11-14 once torso and potions hold; retry rule caps at 3 attempts, 2 levels apart.
3. A floor-only auto start when `quests.autoAll=1` (selfStart for `ready` quests also on `risky` words, with a kit floor of torso and potions): about 30-60 lines in `autoCandidate` plus tests; changes the user-decision "safe words only", so it needs the user's go.
4. Tap only: no change; the soak stays at the door until a person taps.
