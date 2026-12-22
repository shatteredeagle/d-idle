# sr-gate-pvp: the two-player "nothing else moved" gate for the pvp death experience claim

> status: current, 2026-12-22 (card pvpdeath5, TASK-75350, Sonnet). Closes the open item of [pr-pvp-death-penalty-evidence-pack.md](../research/pr-pvp-death-penalty-evidence-pack.md) phase 4 (two-player gate). Fork code is not in this repo (GPL); this file is the record. Nothing posted.

Tags: V run = run this session (command named), V read = read in source, I = inferred, U = not verified.

## 1. Answer

The `d2d.scenario/1` loader of the fork branch `scenario-runner` could NOT place a second hero, a hostile relation, a player target, or a skill level (N1 to N4 below). Four small loader additions on the gate trees close that, and the gate runs: a hero dies to a player (killer kind 2) and to a pet of a player (kind 3), plus a control of an ownerless monster kill (kind 1). Base against fix, twice each:

| Scenario (killer) | Victim experience, base | Victim experience, fix | Expected | Verdict |
|---|---|---|---|---|
| `pk-player` (kind 2: a sorceress hostile to her casts Fire Bolt) | 7879 to 7876 at the death (tick 40 checkpoint) | 7879, no change | fix: no loss | as expected |
| `pk-pet` (kind 3: a druid's Spirit Wolf kills her) | 7879 to 7876 at the death (tick 580 checkpoint) | 7879, no change | fix: no loss | as expected |
| `pk-ctl-monster` (kind 1: 12 zombies, ownerless) | 7879 to 7876 (tick 100) | 7879 to 7876 (tick 100) | same loss both | as expected, every `H` line identical |

Everything else identical: in `pk-player` and `pk-pet` the `H` lines are identical for every checkpoint before the death; at the death and after, only the `players` section differs, and with `D2D_SR_SPLIT=1` only two of the 64 digests of the `H 40` line of `pk-player` differ, `pl.unit` and `pl.own` (V run; the other 62 are equal: every other section and sub-section, monsters, missiles, ground, objects, kept, spawn, game, levels, rng, header). That `pl.unit` holds the experience stat and `pl.own` the corpse's record is I (inferred from the names and from the `S` line, which shows the experience differing; the field walk was not read this card). The event file (`events` count and sha256) and the `done` line are identical between base and fix in all three scenarios; run 1 equals run 2 on both binaries (6 pairs, `H`/`S`/`events` lines, rc 0). `pk-ctl-monster`: the whole `H` stream, every section, is identical base against fix (30 lines), which is the "nothing else moved" statement for the kind 1 path.

Oracle link (V run): game.exe's own `FUN_00535ab0` under the emulator, `tools/emu/death_penalty.py game` of `fid/pvp-death-exp-r4` (tip `ffd5ffccf`) on the same input (class 1, Nightmare, level 5, experience 7879, no gold), killer kinds 0..4: kinds 0 and 1 print experience 7876 and corpse told 4; kinds 2, 3 and 4 print 7879 and told 0. So the base binary's 7876 on kinds 2 and 3 is the d2d deviation, the fix's 7879 and the control's 7876 are game.exe's numbers. (The gate's loss is 3 and the corpse's told share is 4: the death-corpse claim, not this claim.)

## 2. What was run (V run)

- Fork branches (private remote only): `gate-pvp5-fix` tip `c1ac9c302` = `gate-pvp-r4` (`42e30a772`: the `gate-dc-r3` scenario-runner tree plus the `travel.cpp` hunk of the claim) plus two loader commits; `gate-pvp5-base` tip `aabfad9bd` = `gate-dc-r3` (`178f4efed`, the parent of the claim) plus the same two loader commits (cherry-picked; `80cc5cf54` and `c1ac9c302` on the fix side, `c63f8da1b` and `aabfad9bd` on the base side). Both pushed the same day (`git ls-remote` on the private remote printed both).
- Build, per tree: `ninja -C <build dir> -j4 scenario-run`, nice 19, one job at a time through the process wrapper, load below 30 at each start (it was 9 to 12 on 16 cores).
- Runs: `scenario-run FILE --sections --events OUT` with `D2_MPQ_DIR` set and `D2D_SR_STATS=1` (the S line below), 3 scenarios x 2 binaries x 2 runs = 12 runs, rc 0; compare script: stdout `H`, `S`, `events`, `done` lines only (the log lines carry a wall-clock timestamp and are not compared).
- Scenario files (generated, `seed` 12345, `checkpoint_every` 20, start level 2 = Blood Moor, hero a Nightmare sorceress named Victim; sha256 prefixes `pk-player` `421b10d081c6a585`, `pk-pet` `55ca3929298b2090`, `pk-ctl-monster` `ae97003e477bd69a`):

```python
LOW = [{"op": "set_stat", "stat": 6, "value": 6 * 256}]       # victim has 6 life: a few hits kill
def base(extra):
    return [{"op": "rng_seed", "seed": 41}, {"op": "set_level", "level": 5},
            {"op": "set_stat", "stat": 13, "value": 7879}] + extra     # exp 7879: Nightmare, just over level 5's start (as dc-band)
# pk-player, 900 ticks: killer is a level 5 sorceress with Fire Bolt (skill 36) at level 5, hostile both ways
setup = base([{"op": "join", "class": 1, "name": "Killer", "level": 5, "seed": 3, "skill": 36, "skill_level": 5},
              {"op": "hostile", "a": 0, "b": 1}] + LOW)
commands = [{"tick": 8 + 14*i, "player": 1, "cmd": "skill", "skill": 36, "x": 48, "y": 28, "unit": 1, "unit_type": 0, "left": True} for i in range(40)]
# pk-pet, 1500 ticks: killer is a level 5 druid with Summon Spirit Wolf (skill 227) at level 5; she only casts, the wolf kills
setup = base([{"op": "join", "class": 5, "name": "Summoner", "level": 5, "seed": 5, "skill": 227, "skill_level": 5},
              {"op": "hostile", "a": 0, "b": 1}] + LOW)
commands = [{"tick": 10 + 40*i, "player": 1, "cmd": "skill", "skill": 227, "x": 49, "y": 28, "left": True} for i in range(3)]
# pk-ctl-monster, 600 ticks: a level 5 barbarian stands by (not hostile); 12 zombies kill the victim
setup = base([{"op": "join", "class": 4, "name": "Bystander", "level": 5, "seed": 3}, {"op": "spawn", "monster": "zombie1", "count": 12}])
```

- Digests (V run, run 1 of each; the full `H` lines are in the lab output directory, not copied here): `pk-player` final `H 900` base `1119f1b33372737f`, fix `1c4e1bf6e82b0df0`; `H 20` equal (`91597a1d0451d6a2`), `H 40` base `e60e469d4bad869f`, fix `0a99201c10846c44`. `pk-pet`: `H 560` equal (`8681c6a13c2f159f`), `H 580` base `45145c242019f72d`, fix `13721d02594700e2`, final `H 1500` base `7c965100abdd2c22`, fix `cf2b860b66aee379`. `pk-ctl-monster`: final `H 600` `2c2b72d93a338efa` on both; event file sha256 prefix `cced5c91e48e` on both (7 events). Event files of `pk-player` (`e8db36130a4d`, 21 events) and `pk-pet` (`5803d12f2c98`, 25 events) are equal base to fix.
- Kill attribution (V run, event file of `pk-pet`): 20 `combat hurt 8 1` lines (source = the wolf's monster id, target = the victim), one `combat cast` by the druid; the druid herself never strikes. For `pk-player` the hurts come from the missile (`source -1`) cast by player 2. In the fix the penalty skip needs killer kind 0 or a player owner (`World::death_penalty`, V read of the claim hunk), so the 7879 on both files is the claim's two branches each firing once.

The `S` line (fork gate only, `D2D_SR_STATS=1`, not part of the hash) prints per checkpoint and player: `S tick index unit-id life exp level gold pmode x y pets`.

## 3. Loader gaps, N-numbered (what the fork loader could not do, and what was added)

| N | Gap in `d2d.scenario/1` as of `scenario-runner` | Closed by (fork gate commits, setup/command only; no game rule changed) | Tag |
|---|---|---|---|
| N1 | no second hero (`hero` is single; `World::join` exists but no op) | op `join` {class, name, level, seed, skill, skill_level}: fresh character as `WorldSession` makes the lead, `World::join(character, false)` (auto-parties them), game difficulty, beside the lead | V run |
| N2 | no hostile relation; the game's declare path (`World::toggle_hostility`, `cmd::PartyScreen` action 4) is refused outside a town and below level 9, and the commands list has no party command | op `hostile` {a, b}: the relation bit 8 both ways (the body of the declare path's `set_both`), a shared party left first (`party_action` 9); the town rule and level floor of the declare path are NOT exercised | V run (mechanics), I (the town/level rule is a separate claim) |
| N3 | `skill` command cannot name a player target (`unit_type`) | `unit_type` key on `skill` (0 player, 1 monster, default 1) | V run |
| N4 | no way to give the second hero a skill (`skill_point` command missing; it takes an index in the class's 30 skills, not an id: with an id the point is silently refused) | `join` fields `skill`, `skill_level` set the base level of one of the class's skills by Skills.txt id; the command `skill_point` was added too but the gate does not use it | V run |
| N5 | no read-out of experience, life, mode, position | env `D2D_SR_STATS=1`: the `S` lines above | V run |
| N6 | the melee swing of a player on a player never lands in the world tier: `Fight::hit` for the frame path is reached only with a sequence (`actor->seq` non-empty: animation data) or `attack_mon >= 0`; with a hostile player target and no sequence the fallback branch (`attack_mon < 0 && !direct_swing`) returns, 70 swings of a level 5 barbarian (skill 0) did nothing (V run, a debug print was added and removed: `Fight::hit_player` never ran) | not closed; the gate uses missiles (Fire Bolt) and a pet instead. Whether the headless runner lacks the sequence or d2d has a real PvP-melee-without-sequence gap is open | U |
| N7 | Raise Skeleton needs a corpse at the spot (`cast_summon`, V read `world/commands.cpp`), so a Necromancer pet is not castable from nothing; the Druid's Spirit Wolf needs none | not needed: the druid is used | V read |
| N8 | `d2d --scenario` (session tier) was not extended; the new ops live in `components/scenario` only, so they run in the world tier | open | U |
| N9 | no unit tests for the new ops (`test_sr_p2_runner` style); they are exercised only by the gate runs | open (a loader PR to the fork's own tests would add them) | I |

Follow-up draft for the runner (docs only, not filed): "scenario runner P6, two players": N1 to N5 as proper ops with tests in `test_sr_p2_runner`, N8 session tier refusal or support, N6 an investigation card (does `Fight::hit_player` run in the real app on a sequence; if yes the headless limit only), N2 plus the town-declare path as its own scenario (`cmd::PartyScreen` as a scenario command).

## 4. The claim wording

The full claim (player or player's monster as killer; one claim per PR) now has its two-player gate: kinds 2 and 3 move only the victim's experience and corpse record, kind 1 moves nothing. The pack and body can keep the claim as written; the "nothing else moved" limit of the body is replaced by this record (single host, Release, world tier, one map seed and one rng seed per file, four loader additions that are not in the PR). Recommendation: run the two-player gate (done) rather than narrow the claim: it costs nothing in the PR text (the loader stays in the lab fork) and the narrower wording ("no penalty when a monster...") would leave the claim's own subject unproven. Caveats worth stating in the PR body: the hostile relation is set by the loader, not by the declare path; the player-killer case uses a spell, not a melee swing (N6); a Spirit Wolf is the pet.

## 5. Deviation list (this card)

| D | Rule, game.exe | Rule, d2d (base) | Tag | Differential |
|---|---|---|---|---|
| D1 | `FUN_00535ab0` skips the experience half when the killer is a player or a player's monster | takes the experience and tells the corpse | V read, V run (oracle 7879 vs base 7876 on the gate input; 120,000-case counts in the pack) | yes: this gate, and `death_penalty.py` kinds 0 to 4 |
| D2 | a player's melee hit on a hostile player lands | the headless world tier never lands it (N6) | U | could be built: run the same `pk-player` with a Barbarian and the real app's `d2d --scenario` (needs N8), oracle = the hit event |

## 6. Bot findings

B1: none. The bot never fights players (builds are single player), a PvP death is not modelled in `internal/` (not grepped again this card; pack section 8).

## 7. PR candidate

No new PR candidate from this card: the claim already has its branch (`fid/pvp-death-exp-r4`, `ffd5ffccf`, private remote, verifier r3 GO WITH FIXES). This card adds the missing gate; the remaining open items are the open-PR slot and, if the verdict must say V run on the r4 bytes, the six mutants (UNVERIFIED on r4, pack phase 4).

## 8. Drill recipe (to confirm the open U lines later; not run)

1. Real-app PvP (D2): `d2d` lab binary, two clients or `d2d --scenario` once N8 exists; declare hostile in town with the Party screen (level 9 both), walk to a field, melee: expect `hurt` events from the hit frame. Verbs: docs/forkdbg.md; lab binary: docs/d2d-fork.md.
2. Declare path (N2): `cmd::PartyScreen` action 4 in town, requested 8, at levels 8 and 9: expect refused at 8, declared at 9, cooldown 60 s (`rules::hostile_toggle`).
3. Mutants on the r4 bytes: apply each of the six one-line changes of pack phase 2 to `travel.cpp`, rebuild `test_death_penalty`, run the pins and kinds 0 to 4 (pack, "How to re-check"); expect the same counts as phase 2.

## 9. Matrix cells (proposed text)

Combat / death experience penalty row: "game.exe: skipped when the killer is a player or player-owned monster (FUN_00535ab0 0x535ac4..0x535adb) | d2d: taken on every death; fix on `fid/pvp-death-exp-r4`; two-player gate V run on 2026-12-22: a Fire Bolt kill and a Spirit Wolf kill lose 3 experience in base and 0 in the fix, a zombie kill loses 3 in both and moves nothing else (docs/probes/sr-gate-pvp-death-exp.md)".
