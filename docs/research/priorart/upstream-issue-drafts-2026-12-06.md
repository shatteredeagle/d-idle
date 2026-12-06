# Upstream tracking issue drafts, one per act (DRAFT HOLD)

> status: DRAFT HOLD, 2026-12-06, card `fidissues`. These five texts are drafts for psi29a/d2decomped. NOTHING is posted. Posting any of them needs a separate explicit go from the owner (ADR 0003 and its 2026-11-07 amendment, `docs/process/upstream-pr-standard.md` section 8). Docs only.
> Source: the public fidelity pages in the public fork branch `didle/fidelity-docs` (`docs/fidelity/`, owner go 2026-12-06) and the audits `docs/research/act1-monster-fidelity-2026-12-04.md` to `act5-monster-fidelity-2026-12-06.md`. Tags: V run (game.exe's code run against d2d, counts), V read (address or file and line), S (earlier trace, not re-run), I inferred, U unverified. UNPROVEN means untested, inferred or unverified: a lead, not a claim.

## Rules applied to every draft

- Style follows upstream's accepted issues (#975, #969, #967): a title that names the behaviour and the address in parentheses, a body with "What differs", "Where", "Found during", and the line `Agent: Claude Code`. No labels are requested; the `trace` label is the maintainer's to give.
- One issue per act, a checklist. Every row carries an address and the oracle used. A row without an address is left out, and the fidelity pages keep it.
- Rows that are UNPROVEN say so in the row. They are todo rows for a tracer, not claims. A row grows into its own issue and PR only after a V run differential with counts exists.
- Wording is plain and per claim. No game data, no copied code. Addresses and numbers only. Before posting: re-check each address against the current upstream notes in `docs/research/re/`, because the compared d2d build was upstream main plus fork changes, and a row may be fixed upstream already.
- Oracle names: `mon_ais.py`, `monstats.py`, `boss_level.py` and `hit_len.py` exist in upstream `tools/emu`. The others named below are our emulator oracles; where upstream lacks one, the row says "ours" and the PR that proves the row brings it.

---

## Act 1

Title: `Act 1 monster audit against game.exe 1.14d: 3 proven deviations, 10 untested layers (FUN_005ddfc0, FUN_005ded40, FUN_005fd470)`

Body:

What differs
Our Act 1 Normal audit compared 23 monster families with game.exe 1.14d. Stats, wake, think cadence, melee roll and velocity match (V run, 0 differ over the cited counts). Three families deviate and ten layers were never compared. This issue is the checklist. Rows become their own issues with a differential when they have counts.

Checklist

Proven deviations (V run):
- [ ] Foul Crow Nest ends its think with mode 0 and flag 0x20000 in game.exe (FUN_005ddfc0 with 0,0,0), d2d uses `die`. Oracle: `mon_ais_pace.py FoulCrowNest`, 1,018 of 3,000 cases differ at the compared build (521 of 1,500 earlier). Effect on play is UNPROVEN (I: equal if 0x20000 means no loot or experience).
- [ ] Arach: the charge is a run and Spider Lay casts at no unit (FUN_005ded40). Oracle: the Arach cases of the think replay, 883 of 3,000 differ at the compared build.
- [ ] Fetish back-off: one extra ask in d2d, 16 of 3,000 cases (V run, `mon_ais.py` think replay). Address: the Fetish think row, not yet named; add before posting.

Untested layers (all UNPROVEN, address and oracle to build):
- [ ] Shaman Resurrect usability gate, corpse target and clear line (FUN_005fd470, 0x5fd4b9 to 0x5fd4f5). Oracle to build: `mon_shaman_corpse.py` with real collision.
- [ ] Outcome of a raise: life, mode, delay, group links (FUN_005ccb10, FUN_005cc960). Oracle to build: run both on a populated corpse and read stats and flags.
- [ ] Monster missile flight, speed, collision (FUN_0064a930 family). Oracle to build: ours, `mm_launch.py` in a real room, compare position per frame and hit frame.
- [ ] Attack and cast action frames (FUN_005a7c20, FUN_0062a710). Oracle to build: run both per class and mode, compare action frame and length with d2d `npc_timing`.
- [ ] Room list reach for rally, dying scan, corpse search (FUN_00619790). Oracle to build: `near_rooms.py` on populated rooms against d2d's cell radius.
- [ ] Monster hit recovery gate and length (FUN_0057cb00). Oracle to build: defender across life and hit class, then the GH mode length.
- [ ] Path and crowd at doors (FUN_005dec80). Oracle to build: ours, fixed start and target pairs on Blood Moor and Cave 1.
- [ ] Unique runtime effects: Fire Enchanted explosion, Lightning Enchanted spark, Spectral Hit, Teleport, Multishot (FUN_005a1080 family). Oracle to build: `umod_stats.py` events at hit and death.
- [ ] Archers' second target search (FUN_005ddc30) is set equal to the primary in both harnesses. Oracle to build: extend the scene.
- [ ] Skeleton Mage and Vampire think and missile records. Oracle: `mon_ais_act1.py` rows (ours), 3,000 cases each. Address pending.

Found during: a docs only fidelity audit of Act 1 Normal, 2026-12-04, compared build is upstream main plus fork changes. Full tables: the fork's `docs/fidelity/act1.md` and `data/act1-fidelity-chart.json`.
Agent: Claude Code

Status: DRAFT HOLD. Posting needs the owner's go. The last row has no address yet, so strike it or find one first.

---

## Act 2

Title: `Act 2 monster audit against game.exe 1.14d: untested hit effects and boss layers (FUN_005a4f50, FUN_005fd470, FUN_0057c060)`

Body:

What differs
Act 2 Normal was audited in four parts (desert, dungeons, late levels, bosses and mercenary), 62 families. Rule layers match (V run), and no d2d deviation is proven here beyond the Act 1 ones. The list below is what was read on both sides (V read) and never run, plus what was not read. Every row is UNPROVEN until a differential has counts.

Checklist

- [ ] Melee poison conversion of a long El1 row: stats 0x39, 0x3a, 0x3b written from the row (FUN_005a4f50, 0x5a5388 to 0x5a53b3). Andariel's row gives 77 life; the same arithmetic on Radament's range would give thousands per frame, which suggests d2d and game.exe may differ for long rows. UNPROVEN, highest rank. Oracle to build: `monster_foe_poison.py` (ours) on Radament, Andariel and a Mummy row.
- [ ] El side parts of types mana, stamina, stun on a hit: d2d rolls whole points and drops these types (FUN_005a4f50, FUN_0057aa60). UNPROVEN (V read both). Oracle to build: run both on a hit with a Dark Shape style row, compare hero stats.
- [ ] Hireling damage on a boss row scaled by `HireableBossDamagePercent` 50, 35, 25 (FUN_0057c060). UNPROVEN (V read both, existing oracles stub it). Oracle: `monster_damage.py` and `merc_absorb.py` without the stub. Cheap.
- [ ] Resurrect and Resurrect2 usable only with a corpse target and a clear line (FUN_005fd470, 0x5fd4b9 to 0x5fd4f5, mask 0x3c01). UNPROVEN, and two V reads disagree on what the line test checks. Oracle to build: `mon_shaman_corpse.py` with real collision.
- [ ] Leap needs a free landing spot at the gate (0x5fd6e9) and at the start (FUN_005d9d50); Serpent Charge needs a clear path (0x5fd5fd to 0x5fd668). UNPROVEN. Oracle to build: ours, run the gate on a populated room.
- [ ] Leaper knockback, record flag 8 for class 0x4e (FUN_005a54f0, FUN_0057cee0). UNPROVEN (V read both). Oracle to build: Leaper hit against a player unit.
- [ ] Greater Mummy corpse and wounded kin search over the room list (FUN_005f2a00). UNPROVEN. Oracle to build: `near_rooms.py` on populated rooms.
- [ ] Maggot loop: up, down heal, lay, hatch (FUN_005cb170, FUN_005cb270, FUN_005cb300, FUN_005cb3c0, FUN_005cafa0). UNPROVEN. Oracle to build: `ai_spawner_lay.py` pattern on an egg scene.
- [ ] Fire Hit and Jab strike records (FUN_005cae40, FUN_005db2d0). UNPROVEN. Oracle to build: with the El side part harness.
- [ ] Scarab family mod 20: eight buglightning missiles two frames after a hit mode (0x5a2eb0, 0x5a2ee0, 0x5c9290). UNPROVEN (V read both). Oracle to build: `umod_stats.py` event hook.
- [ ] Mummy family mod 10: corpsepoisoncloud four frames after death (0x5a3800, 0x5a2c20, 0x56ecb0). UNPROVEN for the spawn, V run for the standing cloud strike rule (`standing_rehit.py`).
- [ ] Duriel Holy Freeze on the player (FUN_005d0920, FUN_005cedc0): slow and cold per 50 frames. UNPROVEN. Oracle to build: `aura_list.py` with a monster owner. d2d evaluates the calcs with a zero level environment, so this may differ.
- [ ] Duriel stun on a player (0x57aae0, FUN_005db2d0 family). UNPROVEN. Oracle to build: a player defender with El1 stun 15.
- [ ] Summoner carried skills Fire Ball, Glacial Spike, Frost Nova: damage from the skill record with the monster's level (FUN_0064b860). UNPROVEN. Oracle to build: ours.
- [ ] Bestow and Resurrect2 (FUN_005cc840, FUN_005ccb10, FUN_005cc960). UNPROVEN. Oracle to build: small, a unit pair with the Skills row calcs.
- [ ] Bloodwitch Cursed, three in four on her seed (0x5a2530, FUN_005c37c0 family). UNPROVEN. Oracle to build: event type 3 hook.
- [ ] Mana Burn drain (0x5a1f90): V run equal. Listed so nobody repeats it.
- [ ] Coldworm mod 23 poison hit (0x5a1e00) and egg rings (0x5b23c0). UNPROVEN. Oracle to build: hooked free spot finder.

Found during: a docs only fidelity audit of Act 2 Normal, 2026-12-05. Tables: the fork's `docs/fidelity/act2.md` and `data/act2-fidelity-chart.json`.
Agent: Claude Code

Status: DRAFT HOLD. The first row is the one most worth proving before this is posted, because it could change boss poison damage.

---

## Act 3

Title: `Act 3 monster audit against game.exe 1.14d: FetishAura and Mosquito are not cast by d2d (FUN_005ce670, FUN_005cda00)`

Body:

What differs
Act 3 Normal was audited for 34 families. Think matches for every AI except the known Act 1 ones (V run, 3,000 cases per AI). Two skills that game.exe has as do-functions are missing in d2d (V read both sides). The effect sizes are inferred, so the rows are UNPROVEN until a differential runs.

Checklist

- [ ] FetishAura (do 111, FUN_005ce670): sets the `fetishaura` state, an attack rate buff, on the fetishes around the caster. d2d has no do-function and never casts it. UNPROVEN, effect I: faster Flayer packs in game.exe, so d2d is easier. Oracle to build: spawn three fetish ranks and a shaman with FUN_00555230, call FUN_005ce670, read the states and the attack rate stat; then `mode_rates.py` with that stat.
- [ ] Mosquito skill (do 107, FUN_005cda00): a strike plus life gain. d2d has no do-function 107, so the 40 percent of Mosquito melee thinks that choose Skill1 do nothing. UNPROVEN, effect I (easier in d2d). Oracle to build: call it on a spawned mosquito and a player unit, record damage, hit mode and life gain.
- [ ] El side parts of types mana, stamina, stun (stats written by FUN_005a4f50, applied by FUN_0057aa60): d2d keeps mode and chance and drops the effect, 11.0 percent of Act 3 units carry such a part. UNPROVEN for stamina and stun, mana read in game.exe. Oracle to build: the Act 2 row harness on Dark Shape, Gloam, Hell Swarm, Mosquito and Thorn Hulk.
- [ ] Arach charge as in Act 1 (FUN_005ded40): V run 832 of 3,000 differ.
- [ ] Will-o-Wisp dance state 5 with word 3 equal to 0: 52 of 3,000 differ at an input the think never writes. V run, not reachable (325 of 325 reachable cases equal). Listed to close it as not a deviation.

Found during: a docs only fidelity audit of Act 3 Normal, 2026-12-06. Tables: the fork's `docs/fidelity/act3.md` and `data/act3-fidelity-chart.json`.
Agent: Claude Code

Status: DRAFT HOLD.

---

## Act 4

Title: `Act 4 monster audit against game.exe 1.14d: Diablo pending cast with no target (FUN_005dead0)`

Body:

What differs
Act 4 Normal was audited for 20 chart rows (15 plain families and 5 boss groups). Stats match on 6,124 units of game.exe's own room fill, and the think matches for 19 of 20 AIs on 66,000 cases (V run). Diablo's think differs in 72 of 3,000 cases.

Checklist

- [ ] Diablo think with a pending Skill1 cast and the target gone: game.exe casts with the unit argument of FUN_005dead0, the current target, null (0x5e93b5 to 0x5e93cf); d2d casts with the default target. Act 15, Skill7 at the player's command unit (0x5e9655), passes the unit as id and type 2; d2d drops the unit. V run, 72 of 3,000 cases (seed 20261206). Effect on play is UNPROVEN. Oracle: `mon_ais.py` replay for Diablo against `rules::mon_think`.
- [ ] Megademon breath, Venom Lord and Pit Lord: the srvdofunc 95 breath (FUN_005cc4e0) and its damage record (FUN_005a89a0). UNPROVEN, 13.8 percent of units. Oracle to build: run on a caster row at three distances and three resists, read missile ids and the record.
- [ ] Abyss and Oblivion Knight casts (FUN_005cdfb0, FUN_005c9480, FUN_005ce2b0, FUN_005cc840). UNPROVEN, 7.1 percent of units. Oracle to build: read the target's states and the missile records.
- [ ] Vile Mother, Regurgitator and Finger Mage: lay search, nest start, eat, spider (FUN_005f9e30, FUN_005cbe00, FUN_005cdc10, FUN_005ccfa0). UNPROVEN, 30.5 percent of units together. Oracle to build: the units and states each leaves on populated rooms.
- [ ] Missile flight of Act 4 rows (FUN_0064a930 family). UNPROVEN. Oracle to build: ours, per row at fixed start, target and wall.
- [ ] Think input helpers against the d2d feed (FUN_00552f60, FUN_005f9e30). UNPROVEN. Oracle to build: the same scene through game.exe's helpers and through d2d's input builder.
- [ ] Will-o-Wisp 47 of 3,000 unrestricted differences: V run, none in 3,000 restricted cases. Listed to close as not a deviation.

Found during: a docs only fidelity audit of Act 4 Normal, 2026-12-06. Tables: the fork's `docs/fidelity/act4.md` and `data/act4-fidelity-chart.json`.
Agent: Claude Code

Status: DRAFT HOLD.

---

## Act 5

Title: `Act 5 monster audit against game.exe 1.14d: Baal's throne and monster skill effects untested (FUN_005ef320, FUN_005d1800)`

Body:

What differs
Act 5 Normal was audited for 21 families. 5 match and 16 are UNTESTED because a skill, summon or quest rule was never run (V run elsewhere: stats 45,348 Act 5 cases, think 34 AIs at 3,000 cases, missile records 29,471 cases, 0 differ). No d2d deviation is proven for Act 5. Three Act 1 deviations persist (Foul Crow Nest label, Arach, Fetish). The rows below are UNPROVEN leads.

Checklist

- [ ] BaalThrone, MonAI 134 (FUN_005ef320): waves, flags, next frame, superunique 61 to 65 via FUN_005ef210, the leave after five baalcrabstairs. BaalToStairs, MonAI 138 (FUN_005ef620). V read both sides, no generator. UNPROVEN. Oracle to build: add `BaalThrone` to `mon_ais.py` with a scene of players and monsters within 64.
- [ ] Monster skill effects: Cry Help (FUN_005d1800), Whip (FUN_005d1f70), Impregnate (FUN_005d2250), Stomp (FUN_005d2320), the curses, Frenzy, Arctic Blast, Death Maul, Baal's skills. UNPROVEN. Oracle to build: run each do-function on a fixture unit and compare the states, stats and missiles it leaves.
- [ ] Ancient think distance parameter (dispatch 0x5ef1a0; Madawc FUN_005eeda0, Korlic FUN_005ef010; distance FUN_006416d0): 468 of 3,000 cases differ with independent scene draws, 0 differ when the distance is tied to the spots. V run. Harness artifact, listed to close.
- [ ] Baal teleport choice: four of five upstream Baal oracles fail at the compared build because d2d asks `room_spot` for the teleport (commit 598158cbd, 2026-11-20) and the oracles predate it; all five pass with that input set (V run, 2,048, 1,536, 1,536, 1,536 and 3,840 cases). This is an oracle fix in `tools/emu/ai_baal_*.py`, not a d2d fix. Address: Baal think, not named here.
- [ ] Madawc's thrown axe record: 529 of 30,000 missile cases dropped because the oracle's case line breaks on the spaces in the name. Fix `mm_diff.py` (ours) quoting. No address.
- [ ] Minion lines, Imp, Reanimated Horde, Death Mauler and Blood Lord skill effects as in Act 1: flight FUN_0064a930, frames FUN_005a7c20 and FUN_0062a710. UNPROVEN.

Found during: a docs only fidelity audit of Act 5 Normal, 2026-12-06. Tables: the fork's `docs/fidelity/act5.md` and `data/act5-fidelity-chart.json`.
Agent: Claude Code

Status: DRAFT HOLD. Strike the two rows without an address before posting, or find the addresses.

---

## Questions for the owner (none block the draft)

1. Which acts to post first, if any? Act 3 and Act 4 have the cleanest single findings (FetishAura, Diablo cast).
2. Post as five issues, or hold until a row has counts and send those as normal trace PRs?
