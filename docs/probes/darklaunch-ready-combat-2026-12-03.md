# Dark-launch readiness test, four combat switches (2026-12-03)

> status: current (card readycombat, TASK-1603; docs, scenario data and one stats script; no code, no default and no ledger row changed; no live game). Owner approved the test 2026-12-03; a follow-up card decides, this page only reports. Consumer: the coordinator's graduation card for `combat.deliveryUpkeep`, `combat.missileDodge`, `combat.standOK`, `bot.checkpointEnable`.

Tags: V = read in a run's `.bot.log`, journal or `ledger.jsonl` (run directories under the lab work directory of agent readycombat), or in the code named; S = from code reading or an older doc; U = unverified.

## 1. Verdicts

| switch | verdict | one line | recommended action |
|---|---|---|---|
| `combat.deliveryUpkeep` (mode 2) | PASS on no regression, PARTIAL on the absolute criterion | 12 A/B pairs (Sorceress, Barbarian, seeds 300 to 305) and 6 shadow runs: 0 deaths, 0 shadow disagreement lines, mode 2 equals mode 0 within noise. Sorceress keeps its buff up 93 percent of the fighting time (5 of 6 seeds at 0.90 or more); the Barbarian reaches 62 percent in both arms (1-point shouts last 40 to 50 s). Paladin: NOT TESTABLE (the build casts no buff, only an aura) | graduate mode 2 (it is already on a sandbox since 2026-11-27); open one card for the Barbarian uptime (section 2.4) |
| `combat.missileDodge` | NOT TESTABLE for fire wall and hydra; FAIL (benefit not shown) for lightning | the sidestep fires (15 in 6 Sorceress runs, 0 dances, 0 deaths) but damage, potions and kills do not improve; no fire wall or hydra missile ever appeared | keep dark, new review date 2026-12-17, build a fire wall scenario first (delete is the alternative, section 3.4) |
| `combat.standOK` | NOT TESTABLE | the case (a Fallen dropped as "never in range") did not arise in 12 runs; knob on and off are identical run for run | keep dark to 2026-12-17; one offline fight-level test on two builds; do not graduate on this evidence |
| `bot.checkpointEnable` | FAIL | the cast is cancelled before the click in 9 of 9 runs (Paladin and Sorceress, two scenarios), 0 `to=set`; retreat and return are therefore unreachable. Suspected cause: the guard cancels the cast it just started (S, section 4.2) | do not graduate; one bug card; the flag stays on only where it already is |

## 2. combat.deliveryUpkeep

### 2.1 What was run
Scenarios `rc.buffs-stay-up.sorceress`, `.barbarian`, `.paladin` (`tools/provingground/scenarios/readycombat.json`): a clvl 30 hero, field start in the Blood Moor, ten Fallen at the start, goal `farm:Blood Moor`, budget 12 virtual minutes. One scenario, three arms by `D2SCEN_KNOBS combat.deliveryUpkeep=0|1|2` (0 old pass, 1 shadow, 2 driver). Seeds 300 to 305 for modes 0 and 2, 300 to 302 for mode 1. Setup is CHEATED (level, gold, potions, scrolls, position, spawn; Barbarian one point each in Shout and Battle Orders; Paladin one in Blessed Hammer and Holy Shield): mechanics only, never evidence about balance or play.

Measures (V, `tools/provingground/readycombat_stats.py`): deaths and potions from the `minute` lines; `combat buff` casts; buff state uptime from the `debug states` reply hashes of the journal (the hero starts with no state; a reply that differs from the first one means "some state is on"), over the whole run and over the fighting window (first buff cast to the end of the last fight, because a hero standing in a cleared field needs no buff). The uptime is S for a one-buff hero (Sorceress Frozen Armor) and a lower bound of the union for the Barbarian (Shout plus Battle Orders).

### 2.2 A/B, mode 0 against mode 2 (median [min-max] over seeds 300 to 305, 12 virtual minutes)

| class | arm | deaths | potions (sum) | kills | buff casts | uptime, fighting window | uptime, whole run |
|---|---|---|---|---|---|---|---|
| Sorceress | 0 | 0 | 40 | 95 [75-129] | 5 [5-5] | 0.95 [0.90-1.00] | 0.82 [0.46-0.94] |
| Sorceress | 2 | 0 | 38 | 95 [75-130] | 5 [5-5] | 0.93 [0.70-1.00] | 0.74 [0.46-0.94] |
| Barbarian | 0 | 0 | 0 | 107 [74-131] | 11 [9-14] | 0.65 [0.59-0.73] | 0.28 [0.26-0.61] |
| Barbarian | 2 | 0 | 0 | 106 [78-132] | 15 [13-25] | 0.62 [0.53-0.74] | 0.27 [0.17-0.49] |
| Paladin | 0 | 0 | 9 | 121 [112-144] | 0 | n/a | 0.93 (aura only) |
| Paladin | 2 | 0 | 8 | 118 [112-144] | 0 | n/a | 0.93 (aura only) |

Other V numbers: lowest life percent of any fight 97 to 100 in every arm; lab wall time per run 78 to 147 s in every arm (no difference); damage taken (sum of fight life drops) Sorceress 0 in both arms, Barbarian median 8 (mode 0) against 170 (mode 2), both with minimum life 98 percent and no potion, so a few hundred hit points over twelve minutes, not a danger signal; the two Barbarian outliers of mode 0 (339 and 171) show the same size. Sorceress mode 2: seed 302 has 0.70 (one fight window where the armor lapsed, V `uptime_fighting`); the other five seeds are 0.90 to 1.00 (mode 0: 0.90 to 1.00).

### 2.3 Shadow mode (mode 1)
Sorceress 3 runs and Barbarian 3 runs: 0 `upkeep shadow` lines, so no disagreement between the old pass and the driver, and the run numbers equal mode 0 (Sorceress kills 105 to 129, Barbarian 122 to 131, 0 deaths). The criterion "no disagreement beyond the state learning lines" is met on these two classes (V `grep "upkeep shadow"` over the six bot logs). Not run: a Paladin mode 1 (no buff to disagree about).

### 2.4 Reading
- No regression of mode 2 against the old pass on either class: same deaths, potions, kills, within the seed spread. Offline (V `go test -p 1 -count=1 -run 'TestBuffsStayUp|Upkeep' ./internal/combat`: all pass, 21 tests) the same rule holds for Sorceress armor and Barbarian shout with a 120 s buff.
- The Barbarian number is a property of the setup and the rule, not of mode 2: with one hard point each, Shout and Battle Orders last 40 to 50 s (V median "some state on" run in the journals: 40 s mode 0, 50 s mode 2), and inside a fight the driver spends one upkeep cast in four by design (Q7), so a hero that fights continuously cannot stay above 90 percent. A real Barbarian build with more points would last longer (U, not run). The old pass is equally low (0.65).
- Paladin: with `paladin_hammerdin_guide` plus one point in Holy Shield the bot casts no buff at all (0 `combat buff` lines in 6 runs, the scenario's own "at least one buff cast" assert is RED in both arms, V). Its aura (Concentration) is up 0.93 of the run in both arms. NOT TESTABLE as a buff row; the aura path of the same knob is covered offline (`TestAuraUpkeep*`).
- The criterion text names "green for Sorceress and Barbarian": the scenario did not exist on main before this card (V `d2scenario list` earlier docs). The thresholds above are this card's reading of the offline test (90 percent, no recast spam); the owner may set another.

### 2.5 Recommendation and risk
Graduate mode 2. Evidence for: parity in 12 A/B pairs, 0 shadow lines, on a sandbox since 2026-11-27 (S ledger note: the first 45 minute window closed clean; no later breach was read here), offline tests. Risks: the Barbarian shouts stay below 90 percent (same as today); the uptime proxy in the lab is "any state on" (U for each buff separately); Paladin and Druid buff rows were not observed. A follow-up card: the Barbarian in-fight share (vital flag for Battle Orders) with a lab pair.

## 3. combat.missileDodge

### 3.1 What was run
Scenario `rc.missile.lightning`: four Gloams (`willowisp1`, missile `willowisplightningbolt`, V mpqcat monstats) beside a clvl 30 hero in the Blood Moor, 6 virtual minutes; arms `D2SCEN_KNOBS combat.missileDodge=0|1`. Sorceress seeds 300 to 305 and Paladin seeds 300 to 302, both arms. Setup CHEATED, mechanics only (arena-style encounter, never evidence about play).

Fire wall and hydra: `rc.missile.firewall` (3 `vampire5`, which the lab d2d names The Banished), `rc.missile.vampire` (3 `vampire1`), `rc.missile.hydra` (2 `hydra1`), `rc.missile.council` (2 `councilmember1`): one pilot each (Sorceress 300, knob on). None produced a fire wall, hydra or lightning-dangerous missile event: the Banished and the Ghoul Lords were killed in a few seconds before casting (3 kills each in the log), and the hydra and council spawns left no kill, no sidestep and no evidence line (the only missile classes in the evidence lines were 7 `spike1` and 277 `firehead`, kind "other"). Whether the spawn verb produced them at all is U.

### 3.2 A/B, lightning (Gloam), per arm

| class | arm | n | deaths | damage (sum) | potions (sum) | kills (sum) | sidesteps | dances (A-B-A) | `held` or `no-room` |
|---|---|---|---|---|---|---|---|---|---|
| Sorceress | off | 6 | 0 | 219 | 28 | 384 | 0 | 0 | 0 |
| Sorceress | on | 6 | 0 | 240 | 22 | 351 | 15 (1 to 4 per run) | 0 | 1 held, 0 no-room |
| Paladin | off | 3 | 0 | 94 | 12 | 238 | 0 | 0 | 0 |
| Paladin | on | 3 | 0 | 74 | 12 | 255 | 4 (1 to 2 per run) | 0 | 0 |

### 3.3 Reading
- The rule fires (V: 9 `outcome=sidestep` evidence lines and 15 `sidestepping missile` lines in six Sorceress runs; the other outcomes: 9 `seen-far`, 3 `seen-no-cast`, 9 `seen-other-kind`, 1 `held`) and stays bounded: at most 4 per run (cap 6 per fight, one per 800 ms), no back-and-forth to a point seen two sidesteps earlier, `fight_moves` 568 against 496 (on and off), 0 deaths.
- It does not show a benefit: damage 240 on against 219 off, minimum life 61 to 90 against 57 to 92 (per seed, the pairs are not matched after the first different decision), kills 351 against 384; the Paladin pair (3 seeds) is the same picture: damage 74 on against 94 off, potions 12 against 12, kills 255 against 238, 4 sidesteps. The bolt flies about 35 subtiles a second (S, the scenario note), so a sidestep that starts when the missile is listed cannot beat it; this is the likely reason (I).
- The old scenario `evid.missile-dodge` stayed RED for the wrong reason: its assert pattern puts `rule=` before `outcome=`, and the log line prints the attributes alphabetically (`outcome=` first), so the pattern can never match (V this run: the sidestep lines exist while the old assert counts 0). Not edited here (another card owns evidence.json).
- Hydra and fire wall are NOT TESTABLE with these spawns; the criterion's three kinds are not covered.

### 3.4 Recommendation and risk
Keep dark with `review_by` 2026-12-17 and an honest `why_off`: lightning shows no benefit, fire wall and hydra untested. Build one scenario where a fire wall caster survives long enough (a weaker or lower-level hero is a CHEATED setup; or `debug mon set` life on the caster, a lab verb, S docs/forkdbg.md) before any flip. Alternative: delete the knob; `combat.threatDodge` (graduated 2026-11-29) already dodges a missile on top of the hero, and this rule adds movement without a measured gain. Risk of graduating now: extra movement in a fight (fight moves +14 percent in the lightning pair), unproven gain.

## 4. combat.standOK and bot.checkpointEnable

### 4.1 combat.standOK: NOT TESTABLE
Scenario `rc.stand-ok.fallen`: 30 Fallen (two spawns, the verb takes 1 to 20), `combat.reachSec` 6, 8 virtual minutes; arms `combat.standOK=0|1`. Barbarian seeds 300 to 302 and Sorceress seeds 300 to 302 (finished runs in the table). V: 0 `rule=standOK` evidence lines, 0 `never in range` ignore lines, 0 deaths, and the two arms are identical run for run (kills 126, 119, 122 for the Barbarian seeds in both arms; Sorceress 115, 108 and 117 in both arms). So the knob is inert here: the lab d2d spawns Fallen that walk to the hero, no Fallen stood out of shot for 6 s (the old `evid.stand-ok` pair of 2026-11-28 said the same). Offline coverage is only the predicate `TestStandKept` (V pass).

Recommendation: keep dark to 2026-12-17; the criterion "a live drill with a standing Fallen" needs a stander the lab cannot make; write one offline fight-level test on two builds (a target at 10 or more subtiles out of shot past `combat.reachSec`, knob 0 drops it, knob 1 keeps it and logs the evidence line). Risk if flipped: low (it removes one drop rule for the Fallen AI only, S `internal/combat/threat.go` `standerAIs`), but untested means unmeasured.

### 4.2 bot.checkpointEnable: FAIL on the cast leg
Scenarios `rc.checkpoint.cast` (six Fallen, then a calm moment, Den of Evil, area 8 which is in `plandata.checkpointAreas`, five scrolls) and `rc.checkpoint.lowlife` (twelve Fallen, max life written to 150 which did not hold: the zone line shows 396 of 396). Paladin and Sorceress seeds 300 to 302, arms `bot.checkpointEnable=0|1`, 10 to 14 virtual minutes. The first versions in the Barracks (area 28) never met a monster (0 kills, both arms) and are not counted.

V results with the knob on: in every run (3 Paladin cast, 3 Sorceress cast, 3 Paladin lowlife) the log shows `state clearing: Dropping a checkpoint portal`, then `d2d town portal attempt failed ... cancelled, nothing clicked (bot: checkpoint portal due): town: portal cast cancelled before the click` within 10 to 30 ms, then `checkpoint idle why=cast gap`. 0 `checkpoint from=none to=set`, 0 `checkpoint retreat`, 0 deaths, no scroll spent. With the knob off, no checkpoint line at all. So: portal cast while healthy and nothing near: FAIL; retreat at low life and return after a death: NOT REACHED (they need a set checkpoint; the low-life setup also did not make the hero weak).

Suspected cause (S, code reading, not proven): `internal/bot/loop.go` (guard, about line 1236) cancels the running action with `errCheckpoint` whenever the hero is in `StateClearing`, in the field, and `checkpointDue` is not `cpNothing`; `checkpointStep` (`internal/bot/checkpoint.go` about line 287) runs the cast itself under `StateClearing`, and the checkpoint is recorded only after the cast succeeds, so the guard sees the same "due" while the cast runs and cancels it with the cause printed in the log. The lab-night run of 2026-11-28 had a GREEN cast for the Paladin on an older main (S docs/probes/lab-night-results-2026-11-28c.md); the difference may be timing (U) or a later change.

Recommendation: do not graduate; one bug card on the self-cancel with a unit test (two builds) before the retreat and return legs are drilled. The knob has been on a sandbox since 2026-11-26; its cost there is a cancelled cast every `bot.checkpointGapSec` in a checkpoint area, nothing spent (V no scroll count change), so it does no harm known but also does nothing.

## 5. Method and reproduction

- Host and binaries: lab slots only (hidden d2d, lockstep virtual clock, nice 19, `tools/d2dslot.sh`), lab d2d `d2d.rebase-20261130-d7e6d776-linuxbuild` (sha256 prefix 6a0e3d85), bot built from main `5eb6fd74c` (the ledger shows one `bot_sha256` prefix 25b96af0 for all runs; this branch changes no Go). Capacity check before launch: idle plus nice 38 percent on the worker host; the shared slots were held by other agents, so runs queued for up to 20 minutes and a run that timed out waiting was repeated (`blocked, retry` files).
- Runs: 84 finished lab runs of the measured families counted from the ledgers (78 GREEN, 6 RED: the Paladin buff rows by their own "one buff cast" assert), plus about a dozen pilot runs used to fix the scenarios (their directories are not counted); every ledger line carries `writes_after_start` 0 and setup tag CHEATED. Seeds 300 to 305 (exploratory, not the held-out register). Nothing was tuned on a held-out seed.
- Commands (from the worktree, on the worker host; `readycombat.sh` builds nothing, run `tools/provingground/run.sh -dry-run` once is not enough: build `cmd/d2scenario` and `cmd/d2bot` into `$PG_DIR/bin` as run.sh does):
  - `PG_D2D_BIN=<lab d2d> PG_DATA=<MPQ dir> BATCH_P=3 tools/provingground/readycombat.sh <out> upkeep m2 combat.deliveryUpkeep=2 rc.buffs-stay-up.sorceress Sorceress 300 301 302 303 304 305` (arm 0 and 1 the same with `=0`, `=1`; Barbarian and Paladin by scenario id and class)
  - missile: `... missile k1 combat.missileDodge=1 rc.missile.lightning Sorceress 300 ...` (arm off `=0`)
  - stand: `... stand s1 combat.standOK=1 rc.stand-ok.fallen Barbarian 300 301 302`
  - checkpoint: `... ckptcast c1 bot.checkpointEnable=1 rc.checkpoint.cast Paladin 300 301 302`
  - numbers: `python3 tools/provingground/readycombat_stats.py --summary m0='<out>/upkeep/m0-*' m2='<out>/upkeep/m2-*'` (one row per run without `--summary`)
- Offline: `go test -p 1 -count=1 -run 'TestBuffsStayUp|Upkeep|TestStandKept|Dodge|Missile' ./internal/combat` and `-run Checkpoint ./internal/bot` pass (V).

## 6. Findings for other cards (not fixed here)
1. `bot.checkpointEnable`: cast cancelled by the guard (section 4.2), owner of internal/bot.
2. `tools/provingground/scenarios/evidence.json` `evid.missile-dodge`: the assert pattern order (section 3.3); `evid.stand-ok` cannot arise (4.1).
3. `readycombat.json` scenarios are ready to reuse (`rc.buffs-stay-up.*`, `rc.missile.*`, `rc.stand-ok.fallen`, `rc.checkpoint.*`); the Barbarian one needs the frenzy guide build and two setup points (the default table learns no shout, V pilot: 0 `combat buff` lines).
4. Journal ticks run past the bot's end in a field-start run (Barbarian: 600 s of ticks after the last bot tick), so a uptime read must cut at the bot's `tick` vtMs, as the stats script does.

## 7. Proposed text for the owner (nothing edited)
- `data/darklaunch/combat.missileDodge.json` and `combat.standOK.json`: new `review_by` 2026-12-17, `why_off`: "Lab 2026-12-04 (docs/probes/darklaunch-ready-combat-2026-12-03.md): the rule fires but shows no benefit against lightning; fire wall, hydra and a standing Fallen were not reproducible."
- `bot.checkpointEnable`: `why_off`: "Cast cancelled by the guard before the click in 9 of 9 lab runs; fix first."
