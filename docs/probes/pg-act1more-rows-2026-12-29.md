# Proving Ground act1more rows, 2026-12-29: per-card verdicts

> status: current. Read of existing output, not a new run (card pgact1, TASK-76139). Nothing here was run by this card.

## Source and label

- V Run on the worker host, 2026-12-29 05:50 to 06:15 (local), tree of the lab-b3 worktree at origin/main f7fafdfd41, engine d2d.line20261209-e882f88b (`bot_commit` f7fafdfd41 and `d2d_sha256` a176430d... in every ledger row). Log: the b17 run log; per-row output: the b17 out dir, one folder per scenario (ledger.jsonl, results.json, per-row `.json`, `.bot.log`).
- V Every row: setup CHEATED (tags `given-item`, `waypoint`, often `merc`, `quest-word`, `worn`), run label Unverified, `writes after start: 0` where the row ran (ledger `writes_after_start`). Mechanics evidence only; none of this is an earned run (AGENTS.md EARNED EVIDENCE).
- V Seeds are the scenario matrix: Paladin 11 and 3 for `act1.forgotten.countess`, `act1.tools.malus.basic`; Sorceress 11 and 3 for `act1.forgotten.countess.sorc`; Paladin and Sorceress 11 and 3 for `act1.andariel.slaughter`, `act1.tools.malus`. Cards 699/711/708 ask for "Paladin 11 and Sorceress 3" on the card's own row; where the card's row has no such pair the gap is stated below.

## Rows (V: ledger.jsonl, results.json)

| Scenario | Class/seed | Verdict | vmin / wall s | Detail |
|---|---|---|---|---|
| act1.forgotten.countess | Pala/11 | GREEN | 60 / 164 | quest record 5 = 0x0015, countess killed (`boss run killed:true`, 7 s), 0 deaths |
| act1.forgotten.countess | Pala/3 | GREEN | 60 / 152 | record 5 = 0x0015, killed:true (35 s), 0 deaths |
| act1.forgotten.countess.sorc | Sorc/11 | GREEN | 60 / 153 | record 5 = 0x0015, `combat kill The Countess` (Fire Ball), 0 deaths |
| act1.forgotten.countess.sorc | Sorc/3 | GREEN | 60 / 140 | record 5 = 0x0015, `combat kill The Countess` (Fire Ball), 0 deaths |
| act1.andariel.slaughter | Pala/11 | RED | 90 / 203 | assert `^character died ` max 0, got 2 (Catacombs Level 4, killer Dark One, 05:57:20 and 05:58:06); Cloister assert ok |
| act1.andariel.slaughter | Pala/3 | GREEN | 90 / 176 | Inner Cloister reached, 0 deaths; record 6 = 0x18 (no kill bit), 7 boss runs all killed:false |
| act1.andariel.slaughter | Sorc/11 | GREEN | 90 / 173 | Outer Cloister reached, 0 deaths; record 6 = 0x801a, one boss run killed:true (41 s, last of 9) |
| act1.andariel.slaughter | Sorc/3 | GREEN | 90 / 161 | Inner Cloister reached, 0 deaths; record 6 = 0x801a, no `killed:true` boss line in the log (J: word differs from the log) |
| act1.tools.malus | Pala/11 | RED | 60 / 119 | quest_bits record 3 want bit 0x0001, got 0x000c (the seeded word); death 0 |
| act1.tools.malus | Pala/3 | RED | 60 / 115 | same assert, got 0x000c; death 0 |
| act1.tools.malus | Sorc/11 | BLOCKED | 0 / 1 | seeding: `item equip 30 3`: requirements level, strength or dexterity too low |
| act1.tools.malus | Sorc/3 | BLOCKED | 0 / 1 | same seeding error (no bot log: the run never started) |
| act1.tools.malus.basic | Pala/11 | RED | 60 / 133 | quest_bits record 3 want bit 0x0001, got 0x804e; other asserts ok, death 0 |
| act1.tools.malus.basic | Pala/3 | RED | 60 / 116 | same assert, got 0x000c; death 0 |

Totals per log: countess 2 GREEN; countess.sorc 2 GREEN; andariel.slaughter 3 GREEN 1 RED; malus 2 RED 2 BLOCKED; malus.basic 2 RED. Exit 3 (NOT GREEN) on the malus rows.

## What was and was not run

- Run: the Proving Ground rows above (Countess, Andariel, Malus), once each, no repeat.
- NOT run (V: no trace in the log or the out dirs): the Countess determinism pair (two runs, equal result; no row was run twice, `d1`/`d2` digests differ between seeds and nothing compares a pair), the Andariel "strip dump" and the fork verb `debug levelmonsters` differential (the verb is only exercised inside the bot, see 710), no Sorceress 3 run of `act1.andariel.slaughter` with a record-6 dump beyond the state block, no earned run.
- Row ids missing for B17: none of `act1.burial.blood_raven` (not in this batch).

## Per card

Verdict words: supports closing, does not support, inconclusive, not run. This doc claims no card closes; closing is the coordinator's and needs each card's own live_check read.

### TASK-699 countess (Anchor.Spawns walk; live_check: act1.forgotten.countess, Paladin 11 and Sorceress 3, GREEN 3 of 3, zero writes)
- Needs: the Countess row GREEN with Paladin 11 and Sorceress 3 and `writes after start: 0`.
- Rows: `act1.forgotten.countess` Pala/11 GREEN, Pala/3 GREEN; `act1.forgotten.countess.sorc` Sorc/11 and Sorc/3 GREEN (the card's "Sorceress 3" row is the separate `.sorc` scenario; `act1.forgotten.countess` itself has Paladin only).
- Verdict: supports closing (V 4 of 4 GREEN, kill word record 5 = 0x0015, 0 deaths, writes after start 0). Limits: CHEATED setup, Unverified, mechanics only; "3 of 3" in the wording is not met literally (the matrix has 2 seeds per row, 4 rows). J: the cards' older RED/BLOCKED (potion guard, record not observed) no longer reproduces on this tree. Whether the Countess was reached by the Spawns walk or by the fork preset read is not separated here (the kill path is `path:board`); both lines are logged: Pala/3 prints `preset stand {21 70} is 16675 from the Kolbot hint` (V bot.log line 2214 region, a cancelled attempt) and `d2dworld: levelmonsters level 21/22` lines are present (V).

### TASK-705 countess2 (sound setup; determinism pair)
- Needs: AC2 Paladin and Sorceress GREEN; AC3 a determinism pair per green class (two runs, equal result).
- Rows: the same four countess rows.
- Verdict: AC2 supports (both classes GREEN, V); AC3 not run (V: each row ran once; no pair). Overall: inconclusive for closing, because the live_check demands the pair. CHEATED/Unverified.

### TASK-710 countess3 (Countess found from the fork's monster-preset read)
- Needs: AC2 the fork verb `debug levelmonsters` built and the differential at 0 differences; AC3 `act1.forgotten.countess` Paladin 11 with the new binary.
- Rows: Countess Pala/11 GREEN (engine d2d.line20261209-e882f88b).
- Verdict: AC3 supports (V GREEN, boss anchor by name; bot.log shows `d2dworld: levelmonsters level 20..22: N object presets`, so the verb is answered by this engine; J that this is the "new binary" the card means, since the card names no hash). AC2 (the differential run) not run (V). Overall: inconclusive.

### TASK-708 andariel1 (why not offered at clvl 26; Monastery road nav)
- Needs: AC4 `act1.andariel.slaughter` GREEN or the reason asserted, Paladin 11 and Sorceress 3.
- Rows: Pala/11 RED (2 deaths), Pala/3, Sorc/11, Sorc/3 GREEN.
- Verdict: does not support closing as written for Paladin 11 (RED, see the RED section: V the Monastery road is open on all 4 rows, Cloister reached; the RED is a death in the Catacombs fight). Sorceress 3 and Paladin 3 are GREEN (V). Mixed; the Pala/11 RED keeps the card at "does not support". Also V: the scenario premise "the board holds Andariel back" is not what the log shows (the board starts the chunk, "act gate met over the margin wall: the boss may start", why: ... "the fight is allowed: risky"), see the Pala/11 note. CHEATED/Unverified. The "strip dump" was not run.

### TASK-711 chores2 (shop buys healing to the route guard kit minimum)
- Needs: AC2 `act1.tools.malus` Paladin 11 and Sorceress 3 GREEN.
- Rows: malus Pala/11 RED, Pala/3 RED, Sorc/11 and Sorc/3 BLOCKED (no Sorceress 3 run happened at all).
- Verdict: does not support (V: 0 of 4 GREEN). No kit/shop refusal in the failing rows: the reasons are the Smith fight (Pala/11) and nav (Pala/3), see below, so the restock itself is neither confirmed nor refuted (inconclusive on the restock, J). `act1.tools.malus.basic` (Paladin only) ran the whole flow on Pala/11 (see below) and is the nearest evidence of a working restock-free chunk, but it is a different scenario.

## RED and BLOCKED rows, read in the bot log and the scenario JSON

Scenario JSON: `tools/provingground/scenarios/act1more.json` (lane: commons per `tools/lanes/lanes.tsv`; the nav and board code is lane bot). Lab files cards, never fixes.

### act1.andariel.slaughter Pala/11 (RED, died twice)
- V Log: `act gate met over the margin wall: the boss may start ... You are short of potions, face a hard fight against Andariel and meet the act gate, so the fight is allowed: risky` (line 597); `character died area=37 ... killer=Dark One ... heal=4 beltHP=0` at 05:57:20, again 05:58:06 (lines 13628, 23705); `death autopsy: fighting in Catacombs Level 4, killed by Dark One; 4 hostiles near; mana 6%; belt 0 hp 0 mp, 15 potions drunk in the last minute`; 8 boss runs, none killed:true; `merc=alive` at the death line.
- V Scenario: assert `^character died ` max 0, why "no death: the board holds the fight back, a death is a RED"; title says "the board holds Andariel back from a naked clvl-26 hero".
- Reading (J): both. The scenario premise is stale: since the act gate override the board lets the fight start on all four rows (the gate line is in every log: 20, 25, 24 and 30 occurrences), so "the board holds her back" is no longer what happens. The death itself is the hero (Paladin, level 26, no skills spent, belt empty after 15 potions in a minute) dying to Dark Ones on the way to Andariel: the bot walked a 4-potion hero into Catacombs 4 under an explicit "risky" decision. Label: scenario-stale (premise) with a real-bot question (is a "risky" override with 4 potions intended?). Seeds 3 and the Sorceress seeds survived, so it is a swing, not a fixed fault. Card to bot lane (board/readiness) to decide whether the override is intended; card to the scenario owner to change the assert to match.

### act1.tools.malus Pala/11 (RED, quest bit)
- V Log: Smith fight three times abandoned: `boss run cancelled from outside ... bot: safety town-portal` (line 2663) and `boss: escaped to town: combat: opened a town portal` (line 3633), then `quest board: parked tools_of_the_trade/malus ... gave up: The Smith: the hero left the fight 3 times, the chunk is optional` (line 3638). `route guard: ... merc=dead` appears after the first fight; final state quests 3 = 0x000c (the seeded word), 6 = 8, gold 203. 0 deaths, 4 healing potions.
- Reading (J): real (bot side): the hero retreats from the Smith with the merc dead and gives up; the chunk never reaches the Malus. The scenario text calls this hero "far above the boss's level" (clvl 28 setup with no stat points; same clvl-28 stand-in problem noted in `docs/probes/chores2-2026-11-21.md`); that premise is not borne out, so also partly scenario-weak. Label: real, with scenario setup doubtful. Card to bot lane (combat/safety retreat vs boss with merc dead) and to the scenario owner (setup strength).

### act1.tools.malus Pala/3 (RED, quest bit)
- V Log: `quest board: parked tools_of_the_trade/malus ... gave up after 3 tries: needs_attention: quest.tools_of_the_trade/to-barracks: exit to Barracks: nav: no exit to that level: walking out to level 28 did not change the level` (line 3601); 56 `no exit to that level` lines; the hero loops Rogue Encampment, Outer Cloister, Rogue Encampment (never Barracks); final record 3 = 0x000c.
- Reading (J): real (bot nav): Outer Cloister to Barracks exit not found on this seed, the same family as card 708 F4 (Monastery road nav; it was fixed only for a late border). Pala/11 on the same scenario did reach Barracks, so it is layout dependent. Label: real. Card to bot lane (nav exit, internal/nav/exit.go) with seed 3 as the repro.

### act1.tools.malus.basic Pala/11 (RED, got 0x804e)
- V Log: Malus picked up (`loot: clicked Horadric Malus`, `Found Horadric Malus`), `quests: action=choose ... reason="Applying the reward to Buckler."`, `quest board: reward job served service=imbue`, `npc: talk Charsi pick=imbue`, journal `chunk malus from choosing to closed` (line 13922). Final record 3 = 0x804e, record 6 = 8, `buc` gone from the item list. 0 deaths, all other asserts ok.
- Reading (J): scenario-stale. The bot completed the chunk (kill, Malus, imbue, closed). The assert wants bit 0x0001, whose own why line is tagged U ("U docs/progression/quests.md: record 3 ... bit 0 = completed"); the observed completion word is 0x804e, which has no bit 0. docs/progression/quests.md line 62 lists the Tools bit as a "proxy" only. Label: scenario-stale (assert out of date), J. Card to the scenario owner: probe the real completion bits of record 3 on this run (0x804e vs the seeded 0x000c) and fix the assertion, as the scenario notes themselves say ("fix the assertion, not the bot") for the Countess case.

### act1.tools.malus.basic Pala/3 (RED, got 0x000c)
- V Log: `parked tools_of_the_trade/malus ... gave up after 3 tries ... to-barracks: exit to Barracks: nav: no exit to that level` (line 8939), 54 such lines; Outer Cloister loop, never Barracks; record 3 = 0x000c.
- Reading (J): real, same as malus Pala/3 (seed 3, nav exit). Label: real.

### act1.tools.malus Sorc/11 and Sorc/3 (BLOCKED)
- V Why blocked: seeding failed before the run: `item equip 30 3: d2d: requirements level, strength or dexterity too low`, `wall_s` 1, `virtual_min` 0, no bot log. Neither the port nor the snapshot: the setup verb for the worn gear.
- Reading (J): scenario-stale (setup). The scenario lists Sorceress in its matrix but wears a quilted armor, short sword and buckler (and a mesh belt); slot 3 is the torso in the body-slot numbering (S: hands are slots 4 and 5 in cmd/d2scenario/seed.go; U for the torso slot number) and a clvl 28 setup with no stat points leaves the Sorceress too weak in strength. `act1.tools.malus.basic` has Paladin only in its matrix, which is why it does not hit this. Card to the scenario owner: drop Sorceress from the matrix, or give the Sorceress rows gear she can wear (a Sorceress wear set), per the build-flexibility rule. Not a bot defect.

## Cards to file (lab files, the owning lane does the work)

| To | Scenario / card | Ask |
|---|---|---|
| bot lane (board, readiness) | act1.andariel.slaughter Pala/11 | decide whether "act gate met over the margin wall ... risky" with 4 potions is intended; the death came from it |
| bot lane (nav, internal/nav/exit.go) | act1.tools.malus Pala/3, act1.tools.malus.basic Pala/3 | Outer Cloister to Barracks "no exit to that level" on seed 3 (same family as TASK-708 F4) |
| bot lane (combat/safety) | act1.tools.malus Pala/11 | Smith fight abandoned 3 times with the merc dead; chunk parked |
| commons (scenario owner) | act1.andariel.slaughter assert text and title | premise "the board holds Andariel back" is out of date |
| commons (scenario owner) | act1.tools.malus and .basic quest_bits | assertion bit 0x0001 vs the observed completion word 0x804e; probe, then fix the assert |
| commons (scenario owner) | act1.tools.malus Sorceress rows | setup cannot equip on a Sorceress: remove the class or give her wearable gear |

## Checklist for the part that needs the game (not run here)

1. Countess determinism pair: run `act1.forgotten.countess` Pala/11 twice and `act1.forgotten.countess.sorc` Sorc/3 twice on the worker host; compare the result digests (TASK-705 AC3).
2. Fork verb differential `debug levelmonsters` against the reference (TASK-710 AC2): build the fork verb and run the differential; success is 0 differences.
3. Re-run `act1.tools.malus.basic` Pala/11 after the scenario owner changes the assert; success is GREEN on the completion word.
