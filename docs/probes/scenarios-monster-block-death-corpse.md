# Scenario drafts for the "nothing else moved" gate: monster block (r4) and death corpse (r3)

> status: draft, 2026-12-17 (card scenmb, TASK-74990). Docs only: nothing was built, run, pushed or posted, and no game, emulator or d2d instance was started. Sources are the private fork read with `git show` and `git grep` on the branch `scenario-runner` (tip `6bb50f0ab`, V read) and this repo's docs named below. Fork code is not in this repo (GPL); this file is the record.

Tags: V read = read in a file named in the row; I = inferred from what was read; U = not verified. There is no V run in this document: every result below is an expectation to be confirmed by the runs of section 6.

## 0. Why this gate, and what it replaces

The determinism harness `tools/d2ddet/pair.sh` runs the full bot twice and its same-binary pairs diverge at record 73 / tick 15 (bot start-up), so it cannot say "nothing else moved" for the two candidates `fid/monster-block-r4` (tip `87b31853b`) and `fid/death-corpse-exp-r3` (tip `18b52e092`), both on upstream main `d4533c915` (packs: [pr-monster-block-evidence-pack.md](../research/pr-monster-block-evidence-pack.md) 14.1, [pr-death-corpse-evidence-pack.md](../research/pr-death-corpse-evidence-pack.md) 10.2). The scripted scenario runner has no bot, no wall clock and no thread in the loop: `d2d --scenario FILE` (P4, the session tier) and `scenario-run FILE` (the world tier) tick the World on a 40 ms grid from a file, and same-binary pairs were identical (V read: [sr-p4-driver.md](sr-p4-driver.md) five processes, one digest; [sr-p3-hash.md](sr-p3-hash.md)). So the plan is: two binaries (base and arm) run the same scenario files; compare the checkpoint hashes and the event logs.

## 1. What the runner has (V read: fork `docs/scenario-runner.md`, `components/scenario/scenario.cpp`, `setup.cpp`; [sr-p2-loader.md](sr-p2-loader.md))

Format `d2d.scenario/1`, strict JSON, an unknown key is an error with file:line:col. Top level: `format`, `seed` (map seed), `ticks`, `t0`, `checkpoint_every`, `hero` {`class` 0..6, `name`, `expansion`, `hardcore`, `seed`}, `start` {`level`}, `setup`, `commands`. Setup ops (before the first tick only): `rng_seed`, `goto` {level, x, y}, `spawn` {monster (MonStats Id string or row number), count 1..20}, `give`, `set_level` (sets the level AND the experience of that level: `exp_next[level-1]`, V read `setup.cpp`), `set_stat` {stat 0..15, value}, `set_points`, `quest`, `merc`, `object`. Commands: `move`, `skill` {skill, x, y, unit, left}, `interact`, `pickup`, `select_skill`, `stat_point`; each with `tick` (0..ticks-1) and `player`. Output per checkpoint `H <tick> <fnv> <sha256> <rounded> <monsters>`, then `events <count> <sha256>` and `done <ticks>`; `--events FILE` (world tier) or `--scenario-events OUT` (session tier) writes the event lines `E <tick> <seq> <kind> ...`. Combat journal kinds in the log: cast, refuse, hit, miss, **block**, kill, hurt, missile_hit (line shape `combat <kind> <source> <target> <skill> <amount> <detail> <by_hero>`), plus derived `born`, `death`, `drop` lines.

Facts used below, each read in the fork source:
- Skill id 0 is the plain attack (V read: `fight/skill_checks.cpp` `skill.id == 0`, `fight/setup.cpp` `swing_skill == 0`). A `skill` command with `skill` 0 and `unit` N is a melee swing at unit N (I: the hero walks into reach; not read end to end).
- A spawned monster is made by `make_monster(... fight.rng, difficulty ...)` on a ring of radius 3 cells round the hero (`spawn()` in `setup.cpp`), at the hero's difficulty, so its look (hence its layer-7 shield index) is drawn from the run's rng. The file cannot choose a shielded or an unshielded look (see 2.2).
- The block rolls go through `player_blow(..., &struck_seed)`: melee `fight/pets.cpp:1665,1811,1832`, missiles `fight/missiles.cpp:1531,1629` (V read, grep). The roll uses the struck monster's own seed, not the world rng (I from the argument list `&monsters[j].seed`; the draw order inside `player_blow` is U).
- Death penalty: `World::death_penalty` (`world/travel.cpp:379`) runs at the start of the death mode (`world/tick.cpp:715`, V read); the corpse is made at its end (`make_corpse`, `travel.cpp`) with experience `exp_lost * 75 / 100`. The rule at the parent: `experience = max(exp - loss, low + 1)`, `exp_lost = exp - experience`, with `loss` = 0, 5, 10 percent of the level's span by difficulty (`kDeathExp`, V read). So the claim shows only when `exp - loss < low + 1` (the clamp binds), only on Nightmare and Hell.
- The state hash covers players (all 30 stats incl. experience, items, corpse items, `World::Player`'s own fields incl. corpses), the monsters (life, modes, timers, rng seeds), missiles, ground, kept levels (fork doc sections 1 to 9; fields named "known gaps" are not in it). Whether the corpse's experience number is one of the hashed corpse fields is U (the doc lists "corpses" without fields).

## 2. What the drafts need that the loader does not have (all U: named, not invented)

| # | Needed | Loader today | Used in | How to get it |
|---|---|---|---|---|
| N1 | `hero.difficulty` (or a setup op) to start on Nightmare or Hell | absent: `hero` has class, name, expansion, hardcore, seed only (V read `scenario.cpp`); `active_difficulty()` comes from the character header | all death-corpse files except D3 | add the key to the runner (a fork card). Until then `D1` and `D2` below are refused with `hero.difficulty: unknown key`; that refusal is the expected check that the file is not silently run on Normal |
| N2 | the unit id of a spawned monster for `skill.unit` | no op returns ids; a file cannot name a unit before it exists | A, B, C | discovery run (section 6, step 1): run with `"commands": []`, read the `born` lines of the event log, set the ids. The files use the base id 1 for the first spawned monster as a placeholder (U: the level's own population may come first and shift the ids) |
| N3 | choose a shielded or an unshielded Fallen / skeleton | absent; the look is a draw from the run's rng | A | rely on counts (four Fallen, three skeletons, two Corrupt Rogues) and read from the log which targets blocked; or search `rng_seed` values for one where both looks occur. `monster_block.py` writes the shield index by hand, the runner cannot |
| N4 | a ranged attack (the missile path `missiles.cpp:1531/1629`): a skill level, an equipped bow or a spell | no `set_skill`, no `equip`: `give` drops an item on the ground, `pickup` takes it to the cursor, nothing equips it (V read the ops list) | the missile variant (2.3) | two new ops, `set_skill {skill, level}` and `equip {code}`; until then only melee is drafted |
| N5 | per-section digests in the CLI output | the fork doc says each section has its own FNV "printed by tests"; the CLI prints one digest per checkpoint (V read) | the "which field differs" step | a `--sections` flag (U); today the field is found from the event log and from a debug dump of the first differing tick |
| N6 | that spawned monsters attack the hero and that melee swings reach them | not read end to end | all | settled by the discovery run: the base run's log must show `combat hit`/`miss`/`block` lines with `by_hero` 1; a file with none is vacuous |
| N7 | the exact `death` line shape for a hero | the doc says derived `death` lines exist; for a player the format is not read | D1, D2, D3 | read in the first base run; the check is "one hero death line" |

### 2.1 Where the files assume numbers (each is a U to confirm on the first run)

Map seed 12345, level id 3 (the loader's own test spawns and does `goto` on level 3, V read `test_sr_p2_runner.cpp`), `expansion` true, Paladin (class 3) for melee, Sorceress (class 1) for the deaths. Level 30 for the melee hero (`set_level`: hit chance and survival, I). Monster Ids `fallen1`, `skeleton1`, `corruptrogue1`, `zombie1`, `mephisto`, `andariel`: spelled as the `monster_block.py` and pack texts spell them (`fallen1`, `skeleton1`, `corruptrogue3`, `mephisto`, `andariel` appear in repo docs; `corruptrogue1` and `zombie1` follow the same naming, I). The loader refuses a wrong Id with "spawn: no such monster", so a wrong spelling cannot pass silently.

### 2.2 Which monsters, and why (rule: [decomp43-monster-block-trace.md](../research/decomp43-monster-block-trace.md), [decomp44](../research/decomp44-monster-block-r2.md); numbers copied from there, tag S)

The claim: a monster blocks only through gate A (`NoShldBlock`) or a layer-7 shield look (item type `shie` or the torch), `ToBlock` capped at 75; the parent let every MonStats2 `mBL` row block.

| Row | Normal-difficulty change | Role |
|---|---|---|
| `fallen1` | parent blocks at 9 to 49 percent by row whatever the look; claim blocks only with a shield look (the torch), never with `nil` | affected: the unshielded half stops blocking, the shielded half is a within-file control |
| `skeleton1` | parent 10 to 30 percent; the `nil` entry never blocks in game.exe | affected |
| `corruptrogue1` | parent 12 to 40, no shield list: never blocks in game.exe | affected |
| `mephisto` | gate A: game.exe blocks at 20 at Normal (Nightmare 40, Hell 50); parent did not | affected the other way (a block the parent lacks) |
| `andariel` | gate A, but ToBlock is 0 at Normal (20 from Nightmare) | control at Normal: rule changes nothing here (I from the decomp43 table text "from Nightmare Andariel (20)") |
| `zombie1` | no shield list, no gate A; no block on either side | control (I: it is not in the list of 57 changed rows; confirm in the pack's `c.tsv`/`g.tsv`/`d.tsv` before use) |
| NoShldBlock rows other than Mephisto at Normal | Unravelers, Duriel, Doom Knight, the Baal crab, the Ubers: the crab (40) and the Ubers are affected at Normal, the others from Nightmare | not drafted: Ids not verified (U); add them when N-difficulty exists |
| "all the Skeleton Mage rows" (list empty) | parent 9 to 17, claim never | affected; not drafted, same Id reason |

Controls rule: take control rows from the compare itself, not from memory: a row is a control when parent, claim and game.exe agree in `c.tsv`, `g.tsv` and `d.tsv` of pack section 13.1 (U until that table is read for the chosen Ids).

## 3. Monster-block scenarios (format `d2d.scenario/1`)

Three files, three jobs. N (ticks) is chosen as follows: a swing every 12 ticks (0.48 s of game time at 40 ms per tick, I: long enough for one melee animation; confirm from the base log that every command produced a `combat` line), four swings per target, the last swing at tick 428 for A and C, so 560 ticks leave the monsters time to answer and the log time to show kills. `checkpoint_every` 20 gives 28 checkpoints; a difference is then localised to 20 ticks by the hashes and to the tick by the event log (4.2). If the base log of A shows no `block` line for an affected row, the file is vacuous for the claim: raise the count or change `rng_seed`, do not read a pass from it.

### 3.1 `mb-affected.json` (A): affected rows, Normal

Spawn order gives the target order: units 1 to 4 `fallen1`, 5 to 7 `skeleton1`, 8 and 9 `corruptrogue1` (U: base id 1, N2). Every claim-changed block roll is in this file.

```json
{
  "format": "d2d.scenario/1",
  "seed": 12345,
  "ticks": 560,
  "checkpoint_every": 20,
  "hero": {"class":3,"name":"Probe","expansion":true,"hardcore":false},
  "setup": [
    {"op":"rng_seed","seed":777},
    {"op":"goto","level":3},
    {"op":"set_level","level":30},
    {"op":"spawn","monster":"fallen1","count":4},
    {"op":"spawn","monster":"skeleton1","count":3},
    {"op":"spawn","monster":"corruptrogue1","count":2}
  ],
  "commands": [
    {"tick":8,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":20,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":32,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":44,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":56,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":68,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":80,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":92,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":104,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":116,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":128,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":140,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":152,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":164,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":176,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":188,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":200,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":212,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":224,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":236,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":248,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":260,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":272,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":284,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":296,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":308,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":320,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":332,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":344,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true},
    {"tick":356,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true},
    {"tick":368,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true},
    {"tick":380,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true},
    {"tick":392,"player":0,"cmd":"skill","skill":0,"unit":9,"left":true},
    {"tick":404,"player":0,"cmd":"skill","skill":0,"unit":9,"left":true},
    {"tick":416,"player":0,"cmd":"skill","skill":0,"unit":9,"left":true},
    {"tick":428,"player":0,"cmd":"skill","skill":0,"unit":9,"left":true}
  ]
}
```

### 3.2 `mb-controls.json` (C): rows the claim must not change

```json
{
  "format": "d2d.scenario/1",
  "seed": 12345,
  "ticks": 560,
  "checkpoint_every": 20,
  "hero": {"class":3,"name":"Probe","expansion":true,"hardcore":false},
  "setup": [
    {"op":"rng_seed","seed":779},
    {"op":"goto","level":3},
    {"op":"set_level","level":30},
    {"op":"spawn","monster":"zombie1","count":8}
  ],
  "commands": [
    {"tick":8,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":20,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":32,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":44,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":56,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":68,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":80,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":92,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":104,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":116,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":128,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":140,"player":0,"cmd":"skill","skill":0,"unit":3,"left":true},
    {"tick":152,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":164,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":176,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":188,"player":0,"cmd":"skill","skill":0,"unit":4,"left":true},
    {"tick":200,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":212,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":224,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":236,"player":0,"cmd":"skill","skill":0,"unit":5,"left":true},
    {"tick":248,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":260,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":272,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":284,"player":0,"cmd":"skill","skill":0,"unit":6,"left":true},
    {"tick":296,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":308,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":320,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":332,"player":0,"cmd":"skill","skill":0,"unit":7,"left":true},
    {"tick":344,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true},
    {"tick":356,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true},
    {"tick":368,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true},
    {"tick":380,"player":0,"cmd":"skill","skill":0,"unit":8,"left":true}
  ]
}
```

Eight `zombie1`, four swings each. The base and the arm must give the **identical** digest at every checkpoint and identical event logs for the whole run; this is the literal "nothing else moved" test, and the one a differing byte falsifies without any interpretation. Extend the spawn list with more control rows chosen by the rule at the end of 2.2.

### 3.3 `mb-bosses.json` (B): Mephisto (affected) and Andariel (control at Normal)

```json
{
  "format": "d2d.scenario/1",
  "seed": 12345,
  "ticks": 600,
  "checkpoint_every": 20,
  "hero": {"class":3,"name":"Probe","expansion":true,"hardcore":false},
  "setup": [
    {"op":"rng_seed","seed":778},
    {"op":"goto","level":3},
    {"op":"set_level","level":60},
    {"op":"spawn","monster":"mephisto","count":1},
    {"op":"spawn","monster":"andariel","count":1}
  ],
  "commands": [
    {"tick":8,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":20,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":32,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":44,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":56,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":68,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":80,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":92,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":104,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":116,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":128,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":140,"player":0,"cmd":"skill","skill":0,"unit":1,"left":true},
    {"tick":152,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":164,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":176,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":188,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":200,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":212,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":224,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":236,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":248,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":260,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":272,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true},
    {"tick":284,"player":0,"cmd":"skill","skill":0,"unit":2,"left":true}
  ]
}
```

Unit 1 is Mephisto (twelve swings), unit 2 Andariel (twelve swings from tick 152). Hero level 60 for survival (I; if the hero dies in the base log the file still compares, but the death then enters the pair, so say so in the evidence). Expectation: Mephisto's block (20 percent at Normal in game.exe) appears in the arm and not in the base: the first `combat block ... <mephisto unit>` line is a claim-changed roll.

### 3.4 Missile variant (not drafted)

The claim also changes blocks of missiles (`missiles.cpp:1531,1629`). A file needs N4 (`set_skill`, `equip`). Not invented here; add one file `mb-missile.json` with a Sorceress and a bolt once the ops exist, aimed at the same A rows.

## 4. Expected comparison for monster-block (arm = base + r4's commits)

### 4.1 What must hold (I from the rules read; each is checked by the runs of section 6)

1. Same binary, same file, twice: identical `H` lines and `events` digest (V read: the runner's own result in sr-p3/sr-p4; to be shown again on these files, step 3 of section 6).
2. C (controls): base and arm identical at all 28 checkpoints and in the event log. A byte of difference falsifies "nothing else moved".
3. A and B: base and arm identical at every checkpoint before the first claim-changed block roll. That roll is the first `combat block` line in either log whose target is an affected row, or the first tick where a base swing on an affected row passes without a `block` line the arm has (or the reverse). The arm should differ from that tick on at the monster that rolled: its mode (a block mode instead of a hit reaction), its life (the blocked blow does no damage), its hit-recovery timers, the monster's own seed state if the draw order differs (U), and then kill timing.
4. Cascade, stated honestly: after the first claim-changed roll the two runs are different games. A blocked hit changes the monster's life, so the kill tick moves, so everything the kill touches moves later (the drop's rng draw, the experience, other monsters' targeting). The claim does NOT say "only block fields differ forever"; it says the first divergence is a block outcome on an affected row. That is the checkable form: the first differing tick, the unit and the kind of the first differing event line.

### 4.2 Finding the first differing tick and unit

Step 1: compare the `H` lines of the two runs, take the first checkpoint tick that differs (T). Step 2: with `--events` write both logs, then `diff` them: the first differing line is the first divergent event (`E tick seq kind ...`), its `tick` field is the tick (within 20 ticks of T), its `source`/`target` fields are the units, its `kind` says what happened. A block on an affected row (`combat block` in one log, `combat hit` of the same swing in the other, same source and target) is the expected shape. Step 3: identify the target's MonStats row by its `born` line.

### 4.3 What falsifies the claim ("a differing field outside block outcome")

- Any difference in C at any checkpoint.
- In A or B a difference before the first affected row was struck, or a first differing event line that is not a `combat` line of an affected target (for example a spawn, a move, an experience or a drop line on a unit that was not blocked).
- The first differing event is a block on a row of 2.2 listed as a control (Andariel at Normal, zombie).
- A difference in the hero's fields before any block (stats, items, position).
Only the first divergence is judged: later differences are the cascade of 4.1 item 4.

## 5. Death-corpse scenarios

Claim ([pack](../research/pr-death-corpse-evidence-pack.md) section 1): when the death's experience share reaches the level's start, the corpse is told `experience - start`; d2d told `experience - (start + 1)`, one point less. The player's own experience is the same on both (`start + 1`). So the visible difference is the corpse's experience (`exp_lost * 75 / 100`, V read `make_corpse`) and what depends on it; the player's stats stay equal. On Normal `kDeathExp` is 0, the penalty block is skipped, nothing differs.

Setup is declared setup, sealed at the first tick (V read: `SealedError` after tick 1, sr-p2-loader): `set_level` 5, then `set_stat` stat 13 (experience; stat ids 0 to 15 are the d2s order, 13 = experience, I) to a value just over the level's start. Level 5's start I take as 7875 (Experience.txt; recalled, U: confirm against the lab's table, D, before use; `set_level` itself writes the exact start, so a first run can read it back). In the Nightmare band the span of level 5 is 14175 - 7875 = 6300 (U, same source) and the Nightmare loss 5 percent = 315, so `exp - loss < start + 1` holds for `exp = start + 4`: told 4 (claim) against 3 (parent), the corpse's `4 * 75 / 100 = 3` against `3 * 75 / 100 = 2` (I: a visible difference; at `start + 1` both would be 0 and 0, hidden).

Death: twelve `zombie1` on the ring round a level-5 Sorceress that never moves and never gets a `resurrect` command; she dies once (the dead hero stays in the death mode; one death by construction, I; the base log must show exactly one hero `death` line, N7). The monsters have no owner (they are spawned by the setup, not by a player or a pet), which the claim needs: a player or pet kill takes no experience in game.exe (pack 10.1), a separate candidate. N = 600 ticks: the death (the penalty runs at its start) and the death animation plus the corpse (made at its end) must both fall inside; read from the log, extend if the base shows no corpse by tick 560.

### 5.1 `dc-band.json` (D1): the one death, in the band (needs N1)

```json
{
  "format": "d2d.scenario/1",
  "seed": 12345,
  "ticks": 600,
  "checkpoint_every": 20,
  "hero": {"class":1,"name":"Probe","expansion":true,"hardcore":false,"difficulty":1},
  "setup": [
    {"op":"rng_seed","seed":41},
    {"op":"goto","level":3},
    {"op":"set_level","level":5},
    {"op":"set_stat","stat":13,"value":7879},
    {"op":"spawn","monster":"zombie1","count":12}
  ],
  "commands": [
  ]
}
```

### 5.2 `dc-mid.json` (D2): same death, experience mid-span (control, needs N1)

```json
{
  "format": "d2d.scenario/1",
  "seed": 12345,
  "ticks": 600,
  "checkpoint_every": 20,
  "hero": {"class":1,"name":"Probe","expansion":true,"hardcore":false,"difficulty":1},
  "setup": [
    {"op":"rng_seed","seed":41},
    {"op":"goto","level":3},
    {"op":"set_level","level":5},
    {"op":"set_stat","stat":13,"value":10875},
    {"op":"spawn","monster":"zombie1","count":12}
  ],
  "commands": [
  ]
}
```

`value` 10875 is the start plus 3000: `exp - 315` stays above `start + 1`, the clamp does not bind, so the corpse is told 315 on both sides (I). Base and arm identical for the whole run.

### 5.3 `dc-normal.json` (D3): same death on Normal (control, valid today)

```json
{
  "format": "d2d.scenario/1",
  "seed": 12345,
  "ticks": 600,
  "checkpoint_every": 20,
  "hero": {"class":1,"name":"Probe","expansion":true,"hardcore":false},
  "setup": [
    {"op":"rng_seed","seed":41},
    {"op":"goto","level":3},
    {"op":"set_level","level":5},
    {"op":"set_stat","stat":13,"value":7879},
    {"op":"spawn","monster":"zombie1","count":12}
  ],
  "commands": [
  ]
}
```

This one has no `difficulty` key and is accepted by today's loader. Normal has no experience penalty (`kDeathExp[0] = 0`), so base and arm are identical for the whole run (I). It proves the death path itself is deterministic and unchanged where the claim does not apply. Its experience is the same `start + 4` for comparison with D1.

### 5.4 Expected comparison for death-corpse

1. Same binary twice: identical (D1, D2, D3).
2. D2 and D3: base and arm identical at every checkpoint and in the event log. A difference falsifies the claim.
3. D1: identical up to the tick the death mode starts (the penalty runs); the hero's stats stay equal after it (player experience `start + 1` on both, I); the first difference appears when the corpse is made (the death animation's end) as the corpse's experience, 3 in the arm and 2 in the base (I), and only in fields that depend on it (the corpse record, a later `H` line; nothing else). Find it as in 4.2; the event log may not show the corpse's number (U), then the hash and a debug read of the corpse at the first differing checkpoint are the evidence.
4. Falsified by: a difference in the hero's stats, gold, items or position at or before the death; a difference in monsters; a difference larger than the one-point band (corpse experience differing by more than one); any difference in D2 or D3.
5. If the hash does not cover the corpse's experience (U, 1) the pair is identical in D1 too: then the scenario cannot show the claim at all and the evidence is the debug read; do not read "identical" as "claim has no effect".

## 6. Commands (shape only) and the builds the lab worker needs

Builds (the lab worker, with the lab checkout of the fork; U: none was built for this draft):
1. **base**: the fork branch `scenario-runner` (tip `6bb50f0ab`, V read), built as `d2d` (session tier) and `scenario-run` (world tier). It already contains upstream main `d4533c915` (merged, [sr-p0-merge.md](sr-p0-merge.md)), so it is the common base of both claims.
2. **arm monster-block**: base plus the claim commits of `fid/monster-block-r4` (`f98a367ac`, `bc94582a9`, `87b31853b`). The oracle commit adds `tools/emu` and a test only; the claim commit edits `gamedata.hpp`, `gamedata_load.cpp`, `montypes.hpp`, the monster's block chance and `docs/research/re/combat.md` (V read: `git diff --stat upstream/main fid/monster-block-r4`). Cherry-pick onto a new local branch of the lab checkout; a conflict with the 190 runner commits is U. Never push.
3. **arm death-corpse**: base plus the two commits of `fid/death-corpse-exp-r3` (`9018d625d`, `18b52e092`; the claim is one line in `World::death_penalty`, `components/game/world/travel.cpp`). Separate branch from arm 2: one claim per arm, so a difference is attributable.
4. `detmb-base` (a build directory name in the lab, V read: directory listing of the lab area) is a base build for the existing `d2ddet` pairs; it has no runner and is not used here. These arms are built fresh from `scenario-runner`.

Runs, one job at a time at nice 19, each through the process wrapper, no game and no devctl socket:

```sh
# step 1: discovery, base binary, files with "commands": [] -> read the born lines, set the unit ids (N2)
d2d --scenario mb-affected.json --scenario-events out/base-A-disc.ev --data <game data dir>
# step 2: the real runs, three binaries x the files
for f in mb-affected mb-controls mb-bosses dc-normal dc-mid dc-band; do
  for b in base arm-mb arm-dc; do
    d2d-$b --scenario $f.json --scenario-events out/$b-$f-1.ev --data <game data dir> > out/$b-$f-1.h
  done
done
# step 3: same binary twice (repeat step 2 once more with suffix -2) and compare
cmp out/base-mb-affected-1.h out/base-mb-affected-2.h ; cmp out/base-mb-affected-1.ev out/base-mb-affected-2.ev
# step 4: base against arm, hash lines only (H lines)
diff <(grep '^H ' out/base-mb-affected-1.h) <(grep '^H ' out/arm-mb-mb-affected-1.h) | head
diff out/base-mb-affected-1.ev out/arm-mb-mb-affected-1.ev | head -20      # first differing event
```

Use the world tier `scenario-run <file> --events out.ev --data-dir DIR` in the same way for a faster first pass; the session tier is the real main loop and the one the gate should rest on. The session tier hash is not equal to the world tier's for the same file (V read: sr-p4-driver finding 4), so compare each tier only with itself. Run D1 and D2 only after N1 exists; D3, A, B and C can run now (after N2).

## 7. What I could not verify (U list)

1. N1 to N7 above: the loader has no difficulty, no skill/equip ops, no unit ids before they exist, no per-section digests; the death line shape is unread.
2. That the files parse today: not run. Read against `scenario.cpp` by eye: every key and op used (`format seed ticks checkpoint_every hero{class,name,expansion,hardcore} setup[rng_seed,goto,set_level,set_stat,spawn] commands[tick,player,cmd=skill,skill,unit,left]`) is in the reader's tables; `hero.difficulty` in D1/D2 is not (N1).
3. Monster Ids `corruptrogue1`, `zombie1` and the Normal-difficulty values in 2.2 (S, copied from the pack texts, not re-run); control rows chosen from the compare table, not read.
4. Experience start 7875 and the span 6300 for level 5; stat id 13 as experience; the told values 4 and 3 and corpse values 3 and 2 (arithmetic from the read rule, no run).
5. Whether the spawned monsters attack and reach the hero, whether `skill` 0 on a unit walks the hero into reach, and whether the swing spacing of 12 ticks suits a Paladin's unarmed attack.
6. That a cherry-pick of the claim commits applies to the 190-commit runner branch, and that `World::death_penalty` on `scenario-runner` is the line the claim edits (the parent line was read on `scenario-runner`; the claim hunk is on `fid/death-corpse-exp-r3`, not read in this card).
7. That the corpse's experience is in the hash (5.4 item 5).
8. Draw order of the block roll against the monster's seed (4.1 item 3): if a draw happens with chance 0 on one side only, the monster's seed state differs earlier than the block event; the first differing event line is then the better anchor than the hash.

## 8. Proposed matrix text

For the combat matrix row of monster block: add "nothing-else-moved gate: scripted scenarios mb-affected, mb-controls, mb-bosses (draft, section 3 of this file), not yet run"; for the death row: "gate: dc-band, dc-mid, dc-normal (draft, needs hero.difficulty in the runner)". PROOF stays incomplete in both packs until step 4 of section 6 has been run and read.
