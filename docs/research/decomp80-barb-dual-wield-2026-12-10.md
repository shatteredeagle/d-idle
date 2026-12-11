# decomp80: Barbarian dual wield, the weapon gate of Frenzy, Double Swing and Double Throw (game.exe 1.14d vs d2d vs the bot, 2026-12-10)

> status: current. Docs and `tools/emu/d80_gate.py`, `tools/emu/d80_port.py` only; no game, no d2d slot, no Go change, nothing pushed or posted. Method of docs/research/skbarb-trace.md (its B5 left this question open) and of decomp58c (the oracle starts at the real entry of the function whose behaviour is claimed, the calls before it run for real). game.exe 1.14d under upstream's emulator, Skills / ItemTypes / Weapons from the 1.14d MPQ folder. d2d read at the fork head (`~/d2d-lab/fork/src`, read only, nothing built). Tags: V run (game.exe's own code under the emulator), V read, D (tables), S (an earlier proof), I, U.

## Verdict (the rule, in one paragraph)

**Frenzy (147) and Double Swing (133) each need a melee-type item in BOTH hands; one weapon, one weapon plus a shield, a two-hander alone, or bare hands are refused with status 2 (V run).** Skills.txt: `itypea1 = mele`, `itypeb1 = mele` for both (D), so the gate (FUN_00643f80) wants one hand to fit set a and the other set b, either way round. **Double Throw (140) needs a thrown weapon in both hands** (`thro` / `thro`: javelins, throwing axes, throwing knives, missile potions). "Melee" is the item-type tree, not the weapon class: swords, axes, maces, clubs, hammers, scepters, wands, staves, polearms, spears, daggers, katars, and also javelins, throwing axes and throwing knives (type `comb` is under `mele`) all count (V run). The Barbarian's "two-handed sword in one hand" counts like any one-hander: the gate reads item types only (the unit's class is not read; V run with a classless unit). With one weapon the client does not refuse Frenzy or Double Swing, it **swings plain Attack** instead (AttackNoMana, V run on the flag, V read on the swap); Double Throw has no such flag and just stops with a voice line.

**Kit for the owner's gate (Frenzy from clvl 24): two one-handed melee weapons, nothing in either hand but weapons (no shield).** Any pair of the 13 one-hand-wearable melee types works (169 of 576 ordered pairs of my 24-item list pass both the gate and the Barbarian pairing test, V run); `mpi` + `mpi`, `mpi` + `hax`, `2hs` + `mpi` all give status 0. **The arena kit does not work:** T10 `hax` + `buc`, T18 `2ax` + `lrg`, T24 / T30 `mpi` + `kit` all give status 2 for Frenzy and Double Swing (V run); the shield is the reason, so the audit and the expert are right for that kit, and wrong only if read as "needs a different class or skill level".

## Questions

| Q | Answer | Tag |
|---|---|---|
| Q1 | **Which function says "usable"?** `FUN_00647960(unit, skill entry)` (stdcall, ret 8) returns a status: 0 usable, 7 skill not known (FUN_006442a0 = 0), 6 / 5 by two skill flags, **2 when FUN_00647640 or FUN_00643f80 (the weapon-type gate) or FUN_00647840 says no**, 1 / 4 / 8 later checks (FUN_00647540, FUN_00644060, FUN_006440f0, FUN_006478f0: what each tests, mana and the like, is I, not read). Callers: server `FUN_0055c4d0` (refuses status 2 and 7, 0x55c4d2..0x55c4e9), the skill-set revalidation at 0x55da95 (status 2 and 7 skip the switch), client picker colour `FUN_004d9fc0`, client cast stop `FUN_004610c0`. | V read (0x647960..0x647a8f), callers V read |
| Q2 | **Which data does the gate use?** Skills row +0x18 / +0x1a / +0x1c (itypea1..3, etypea1..2) and +0x24..+0x2a (itypeb1..3, etypeb1..2) shorts (S: upstream's `weapon_gate.py`, the set offsets). Frenzy, Double Swing: `itypea1 mele`, `itypeb1 mele`, `weapsel 3`, no etypes, `restrict` empty. Double Throw: `thro` / `thro`, weapsel 3. Whirlwind: `mele` only, weapsel 2 (so its gate passes with one weapon, 545 of 576 pairs; its two-hit test is FUN_005d92d0, skbarb Q3). Bash, Stun, Berserk, Concentrate, Leap: `mele` only. | D |
| Q3 | **What does game.exe answer, per kit?** `tools/emu/d80_gate.py run`: FUN_00647960 from its real entry, 24 items per hand (one of each weapon family named in the question plus shield, quiver, orb, the arena kit's codes), 4 skills of the question plus controls, 7,056 cases. Frenzy and Double Swing: **status 0 for 324 of 576 pairs, every pair of two melee-type items; status 2 for all others**, including every one-hand-empty, bare-hands and shield pair (`one hand only`: 0 of 24 + 24, `shield on a side`: 0). Double Throw: status 0 for 16 pairs, exactly {jav, tax, tkf, gps} x {jav, tax, tkf, gps}; a javelin beside a sword is 2. A bow, a katar pair and an orb pair: Frenzy accepts the katar pair (h2h is under mele) and refuses bows, orbs and potions. | V run |
| Q4 | **Which kit rows, concretely** (right, left, status for Frenzy / Double Swing / Double Throw): `mpi`+`kit` 2/2/2; `mpi`+nothing 2/2/2; `hax`+`buc` 2/2/2; `2ax`+`lrg` 2/2/2; `mpi`+`mpi` 0/0/2; `mpi`+`hax` 0/0/2; `2hs`+`mpi` 0/0/2; `2hs`+`kit` 2/2/2; `mpi`+`tax` 0/0/2 (a throwing axe is `mele`); `tax`+`tax`, `jav`+`jav` 0/0/0. Attack (0) is 0 for all of them. | V run |
| Q5 | **What does a failed gate do on cast?** Client `FUN_004610c0` (0x4610c0..0x461151): status from FUN_004d9fc0 (= FUN_00647960); if the status is 1, 2 or 4 **and** `byte [record + 7] & byte [0x6ce278]` (mask 0x10, = Skills.txt AttackNoMana) it puts Attack's entry in the slot and the cast goes on (0x461101..0x46112a, FUN_006439f0): a plain swing, **no voice, no refusal**. V run on the flag: Frenzy 0x50, Double Swing 0xd0, Bash 0xd0, Whirlwind 0x50 set; Double Throw 0xc0, Leap Attack 0xc0 clear. Without the flag: FUN_00461070 plays the voice word `0x711ddc[status]` (status 2: word 19 = reason 0x13, V run) and the cast stops. The server refuses status 2 anyway (FUN_0055c4d0) so a hand-made packet cannot cast Frenzy with one weapon. | V read, V run (flag, voice word) |
| Q6 | **Which items can a Barbarian wear together at all?** `FUN_0063dbc0` (pairing test of the equip path FUN_0063dd90) run from its real entry per class and ordered pair, 5,103 cases: **a Barbarian (class 4) holds two weapons (type weap, which includes orbs and potions in the table), a 1or2handed sword (2hs, gsd, bsw, clm, flb, gis) counts as one-handed, other two-handers (great axe, maul, spear, bardiche, staff) never pair with anything, a quiver pairs only with its bow;** the other classes: 0 two-weapon pairs (Amazon, class 0: 28 pairs, all weapon + shield or bow + quiver), Assassin: only the katar pair. `2hs` + `2hs` is wearable by a Barbarian (V run) and passes the Frenzy gate. | V run |
| Q7 | **Does Frenzy with two weapons hit with both?** Not re-run here (FUN_005d8e00, the do function, has not been read, skbarb dead end 5). d2d: `blow_fighter` by weapsel 3 (tests/game/test_two_hands_blow.cpp), `skills.cpp:850` `dual_class && both_hands`. | U (S for the d2d side) |

## d2d vs game.exe (deviation list)

| # | Rule | game.exe | d2d | Tag | Differential |
|---|---|---|---|---|---|
| D1 | the weapon gate (Frenzy, Double Swing, Double Throw rows) | Q3 / Q4 | `weapon_gate` (components/game/fight/skill_checks.cpp:134), the fork's `tests/game/test_weapon_gate.cpp` with 3,986 game.exe cases from upstream's `weapon_gate.py` incl. Double Swing's `mele`/`mele` set, which Frenzy shares (same set offsets, same two item types), plus `test_panel_hands.cpp:67` ("Frenzy needs two weapons: refused, no line") | no deviation: S (the fork's test, not re-run by this card), V read (d2d code) | exists (that test); my run is the same oracle one level up (FUN_00647960 instead of 00643f80) |
| D2 | the pairing of two items (FUN_0063dbc0) | Q6 | `rules::hands_ok` (rules.cpp:903) | **0 of 5,103 differ** between game.exe and a line-for-line Python port of `hands_ok` (`tools/emu/d80_port.py`); the port is of the read C++, so V run vs V read | built: `d80_gate.py pairs` + `d80_port.py`; a C++ test with the cases as an `.inc` (like weapon_gate_cases.inc) would close it against the built d2d (not done: no build here) |
| D3 | AttackNoMana swap on status 1, 2, 4 | Q5 | `client_ask.cpp:31` (`attack_no_mana` and status 1 / 2 / 4) | no deviation: V read both; the flag bits V run | none needed; a drill: B1 below |

No deviation found, **no PR candidate** (nothing differs; the existing harness already covers the gate).

## Bot findings (described, not changed)

| # | Finding | File:line |
|---|---|---|
| B1 | `dualWield` lists Frenzy only. Double Swing has the identical gate (mele / mele, V run) and AttackNoMana, so with one weapon or a shield the game swings plain Attack when the bot "casts" Double Swing; the bot counts it as Double Swing (cadence, animation `SQ` vs `A1`, wrong skill in logs). The profile bands list Double Swing in every Barbarian band (`profiles.json:1010`, `:1017`, `:1265`...). Double Throw would be refused outright, but no profile casts it. | internal/combat/gearcheck.go:71 |
| B2 | `gear.SkillUsable` checks only set a against the main weapon (itypea) and the shield special case; it has no set b. So its answer for Frenzy / Double Swing / Double Throw is "usable" with one weapon, and `dualWieldOK` is a second, Frenzy-only rule (`e.Offhand` is `mele`) that is the same rule as D2's set b for Frenzy. The bot's rule agrees with the game for Frenzy; for the others it is missing. A data fix (`itypeb` in the gear table and a generic two-set check) is the clean shape, not another map entry. | internal/gear/gear.go:220 |
| B3 | The arena kit for Barbarian never lets the bot cast Frenzy: T10 `hax` + `buc`, T18 `2ax` + `lrg`, T24 / T30 `mpi` + `kit` (V run: status 2). From clvl 24 the owner decision (two one-handers) needs the T24 and T30 rows to hold a second one-hand weapon in `lhand` instead of `kit`; U for the cost (no block, less defense; a number for that is not measured here). | data/gearTiers/barbarian.json (T24 and T30 `items`) |
| B4 | `dualWieldOK` tests `gear.IsA(TypeOf(e.Offhand), "mele")`. The game counts throwing weapons and the katar as `mele` (the `comb` and `h2h` types are under it, V run). Whether the bot's type table agrees for `tkni` / `taxe` / `jave` / `h2h` is not checked (U). | internal/combat/gearcheck.go:77 |

## Kit table for the Frenzy gate (from clvl 24), by game.exe (V run)

| right hand | left hand | Frenzy | note |
|---|---|---|---|
| any one-hand melee item (sword, axe, mace, club, scepter, wand, dagger, hammer-class 1h, katar, throwing axe or knife, javelin) | the same set | usable | 13 families in my list, 169 ordered pairs both usable and wearable |
| `2hs`, `gsd`, `bsw`, `clm`, `flb`, `gis` (1or2handed swords) | any of the above, or another 1or2handed sword | usable | Barbarian only (Q6) |
| great axe, maul, spear, bardiche, staff, bows | anything | cannot be worn together at all (Q6) | two-handers only alone |
| any weapon | shield, quiver, nothing | **refused (Attack swung instead)** | the arena kit |

## Drill recipe (U to V; not run)

Per docs/forkdbg.md and docs/forkcheats.md (verbs named there; the item verb is `debug give <code> <slot or pack>`, `debug unequip <slot>`):

1. Fresh Barbarian in the lab (`--no-save`), `debug points 147 1`, give and wear `mpi` + `kit`; `debug cast 147 near` on a spawned monster: expect a plain Attack swing, no `states` entry for Frenzy's counter after the hit (`debug states`).
2. `debug unequip` the shield, give a second `mpi` (left arm), repeat: expect the Frenzy state with counter 1 after the first hit and the animation `SQ`.
3. Double Swing (133) with one weapon: expect Attack's animation and attack rate, not the +50 percent of calc3.
4. Double Throw (140) with `jav` + `ssd`: expect a refusal (voice, no swing); with `jav` + `jav` a two-javelin throw.
5. A two-hand sword (`2hs`) + `mpi`: confirm the Barbarian can wear the pair (Q6) and Frenzy casts.
Each is one confirm of Q3 / Q5 on the built d2d; nothing here needs a game.exe run.

## Matrix-cell updates (proposed text for docs/research/skbarb-trace.md section 5 and the Barbarian rows)

- B5 of skbarb-trace.md is resolved: "Frenzy needs a melee item in each hand (itypea1 = itypeb1 = mele, FUN_00643f80 via FUN_00647960 status 2, V run decomp80); a single weapon makes the client swing plain Attack (AttackNoMana); the bot's rule `dualWield` for Frenzy is right, and Double Swing needs the same."
- Frenzy row (147): "weapon gate: two `mele` items (V run); with fewer, Attack is swung (V run flag, V read swap)".
- Double Swing row (133): same gate as Frenzy; Double Throw (140): two `thro` items, no swap, voice only.

## Dead ends and what was not done

- FUN_005d8e00 (Frenzy's do) was not read: Q7 stays U. The gate is the whole "needs two weapons" rule; there is no on-screen text, only the class voice line (word 19 of the table at 0x711ddc, what the voice says is not read: U).
- `FUN_0063bde0` (the item in a body cell) and the stat / flag getters are hooked, as in upstream's `weapon_gate.py` (S); the inventory itself is not built, so "which item is in cell 4 / 5" after a swap or a weapon switch (cells 11 / 12) is not covered here.
- d2d was not built; the d2d side of D1 and D3 is read code plus the fork's own tests (not re-run).
- Unit class independence: the fake unit has no class, so "the gate reads no class" is V run for the outcome and not a read of every path in FUN_00643f80.

## Reproduce

```
tools/emu/ms_run.sh d80_gate.py run > d80.tsv ; tools/emu/ms_run.sh d80_gate.py sum d80.tsv
tools/emu/ms_run.sh d80_gate.py pairs > pairs.tsv ; tools/emu/ms_run.sh d80_gate.py psum pairs.tsv
tools/emu/ms_run.sh d80_gate.py flag
MPQCAT=<mpq-cat> D2_MPQ_DIR=<mpq folder> python3 tools/emu/d80_port.py pairs.tsv
```
(About 5 seconds each on the lab box, nice 19.)
