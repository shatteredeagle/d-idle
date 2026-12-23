# Amazon seed 6210: why run R cast only plain Attack and run L cast Magic and Exploding Arrow

> status: study (card amazoncastbug, TASK-75517), doc only; no code, data or knob was changed and nothing here is verified live. Author line: agent run amazoncastbug, branch agent/amazoncastbug. Consumer: a fix card in the hero lane (gear) and a gear-table card.

Tags: V = read in a log (count or line number given) or in code at this worktree (file:line), S = derived from V lines, U = unverified or inference. Logs are streamed with `zstdcat | grep`, never unpacked. Line numbers are positions in the decompressed bot log of that run.

## 1. Answer in one paragraph

The Amazon hero never wielded a bow in run R. Every bow skill (Magic Arrow, Fire Arrow, Exploding Arrow, Multiple Shot) needs a bow or crossbow in the main hand, so the weapon gate drops them and the fighter falls to the free basic Attack. Run L cast bow skills only after clvl 17, when a death left the hero naked and a poverty rebuy trip bought a Light Crossbow at the vendor. Run R had no such trip, so it stayed on a melee weapon (Scepter) the whole run. Skill points, hotkeys and the combat bands are the same in both runs and are not the cause. The difference between L and R is luck in the rebuy path, not a code or data change between the two pins (S).

## 2. Evidence by method step

### (a) What was cast, and when (V)

| | run R (pin 22d681bca7) | run L (pin 69570a79bf) |
|---|---|---|
| log lines | 956348 | 1015263 |
| journal `"skill":` Attack | 155400 | 151002 |
| Magic Arrow / Exploding Arrow / Multiple Shot / Fire Arrow | 0 / 0 / 0 / 1 | 18200 / 6053 / 32 / 19 |
| `combat kill` last_skill Attack | 24825 | 24078 |
| `combat kill` last_skill Magic Arrow / Exploding Arrow | 0 / 0 | 999 / 758 |

In run L the casts split cleanly at one moment: before log line 872534, 23600 kills had `last_skill=Attack` and none had another skill; after it 478 Attack, 999 Magic Arrow, 758 Exploding Arrow, 2 Fire Arrow (V, awk split). The first Magic Arrow engage is line 874065 (19:55:00, clvl 17, about 2h52m after start). The single Fire Arrow hit in run R is the line `auto-alloc: held Fire Arrow: no unspent skill point` (R line 53743), a point message, not a cast (V).

### (b) Skill points: identical (V)

Both logs say `build sololeveling_amazon_start` on every `auto-alloc` line (R 93 lines, L 107 lines). The skill order is the same in both: clvl 2 Critical Strike, 3 to 5 Fire Arrow, 6 Dodge, 7 to 9 Fire Arrow, 10 Magic Arrow, 11 Multiple Shot, 12 to 17 Exploding Arrow (L also 18 and 19). Run R reached clvl 17, run L clvl 19. The hero had the skills in both runs; the table is `internal/plandata/build-sololeveling_amazon_start.json` and was not changed between the pins (S: both logs show the same ladder).

### (c) Combat profile band: not the cause (V code, S)

`internal/combat/classdata/profiles.json`, first amazon row (the bow row): bands `minLevel 18 requires Multiple Shot`, `minLevel 12 requires Exploding Arrow`, and a default band; every band ends in `Attack`. Both runs log `planner shadow: ... plan=Exploding Arrow/6 profile=Exploding Arrow agree=true ... arch=ranged_physical` (R 1771 times, L 1910 times), so the chosen profile names Exploding Arrow in both and the hero had the skill (clvl 12 or more, point bought). The attack order is then filtered by gear: `Fighter.attackSkills` ends in `f.gearFilter(p, out)` (`internal/combat/fighter.go:1244`), and `gearFilter` keeps a skill only when `gear.SkillUsable(sp.Name, *f.eq)` is true (`internal/combat/gearcheck.go:80`). `SkillHandsOK` needs the main-hand weapon to fit the skill's item types (`internal/gear/gear.go:251-257`); with a Scepter a bow skill fails, `Attack` has no requirement and survives (`gear.go:226-228`), so the list collapses to `Attack` and the pick succeeds on it (`internal/combat/fight.go` PickAttack path; no "no bound attack skill" line in R, 0 hits, because `Attack` is always in the list).

### (d) Hotkeys: not the cause (V)

Both logs have the same line `hotkey map: not applied ... bind slot 0 (Book of Townportal) ... not known` (R line 30, L line 31), so the map is equally unapplied in both. L still cast Magic Arrow and Exploding Arrow, so a missing key does not stop the cast: the swinger backend casts by skill id (`fighter.go:1231`). `TestMainAttackSkillsHaveAKey` (`cmd/d2bot/necroplay_test.go:24-31`) lists no `amazon_*` or `sololeveling_amazon_*` entry in `mainAttackDebt`, so the Amazon bands are all keyed (V file read; the test was not run here).

### (e) Weapon: the cause (V)

- Start weapon: a Javelin (`gear equip ... Short Sword 6.8 -> rArm (was Javelin 4.5)`, R line 4908, L line 4879).
- Both runs then equipped by raw weapon score: Short Sword, then Spiked Club (R 51455, L 28221), then Scepter 12.8 (R 83165, L 125735). No bow or crossbow is ever equipped by the leveler in R. The log of R has 3 `gear equip` weapon swaps and the last weapon swap is the Scepter (V).
- Why the leveler never wears a bow: `slotsFor` returns no slot for any `miss` item (`internal/leveler/score.go:115-117`, comment "a Sorceress has no use for them", applied to every class). A Short Bow is therefore never a candidate; both logs sell it as junk (`loot shadow: sell Short Bow ... rule=g-poor-gear`, R line 6353, `sell: sold Short Bow` R lines 6441, 27210; same in L lines 6315, 6403). `starter.json:43` is the sell rule (V).
- Why gear scoring does not steer to a bow: the Amazon prefs are `{DmgWeight 0.8, TwoHandMult 1}` (`internal/leveler/prefs.go:35`), damage only, no launcher bonus. And the table in use has no weapon plan: `build-sololeveling_amazon_start.json` has no `main_attack` key (V, key list: build, selector, class, combat, mana_heavy, tier, unproven, schema, note, respec, rows) and its name is missing from `buildNames` in `internal/gear/gear.go:21-28`, so `BuildJSON` returns "unknown build" (`gear.go:395-403`), `MainAttackAt` errors, and the main-attack promotion and weapon-kind/ammo rules are skipped (`gearcheck.go:84-85`). The old default `amazon_bow_normal30` does carry `main_attack` rows with `weapon: bow, ammo: bowq` and a start-javelin row (V, file read; U whether that table would have steered the leveler either, since `slotsFor` still bans `miss` items).
- The only code that buys a launcher for the Amazon is the poverty rebuy: `internal/town/rebuy.go:126` rejects any right-arm base that is not `miss`, `thro` or `jave` for an Amazon ("a melee weapon is no kit"). It runs only when `GearGate` says the hero is naked and the gold covers a rebuy (`internal/resource/gear.go:168`, `CanRebuy`; trip in `internal/bot/goal.go:454-473`).

### What made the difference: one rebuy trip in run L (V, S)

Run L, death at 19:54:04 (line 868531, clvl 17, killer Ghoul), then gear risk `high (no body armor +1, no weapon (melee cannot kill) +6, no potions and no gold +6)` at 19:54:24 (line 870656, gold 0), then `gear rebuy trip` at 19:54:37 with 658 gold (line 872224), `rebuy: stock seen slot=weapon viable 9` (line 872531), `shop: bought Light Crossbow price 677` (line 872532), `poverty rebuy ... equipped ["Light Crossbow"]` (line 872534). About 9400 log lines later the worn list shows `4:Light Crossbow, 5:Bolts` (line 881915). From that point the fighter casts Magic Arrow and Exploding Arrow (counts in (a)). Before it, L had 4 earlier deaths whose naked windows ended without a rebuy (the corpse came back in 3 to 4 seconds each, `gear risk: low` follows at lines 810306, 815343, 825462, 865008).

Run R: 7 `gear risk: high (... no weapon ...)` lines, each followed by a `low` line, each pair 3 to 4 seconds apart (first pair lines 829077 and 829099; last 945646 and 945843, 454 gold). 0 `gear rebuy trip` lines and 0 `poverty` lines in all of R (V grep counts). So the naked window was always closed by the corpse retrieval before the gate sent the hero to the vendor, and the Scepter stayed. S: the rebuy that saved L is a side effect of a long naked window with enough gold, not a designed Amazon weapon step. The pairing of the two high/low timestamps in L at 19:54:24 and 19:54:40 (16 s) against 3 to 4 s elsewhere is why only that window led to a trip (U: why that corpse took longer; the log shows the town portal attempt failing with an i/o timeout, line 870600 region).

## 3. Why it matters for the boss study

The boss study (`git show origin/main:docs/probes/amazonboss-cause-2026-12-23.md`, section 2 item 4) left open why R cast no skill. This is the answer: with plain Attack the Amazon does `dmg 6-11` and cannot hurt Andariel (boss life 98 percent after 4m50s). The L run won its board kill with Exploding Arrow (`combat kill Andariel path=board last_skill=Exploding Arrow`, boss study section 4), at the same clvl band, because the crossbow was equipped. So the Andariel failures of seed 6210 are largely a missing-launcher problem, upstream of the retreat tuning in that study (S).

## 4. Likely cause and ranked fixes

Cause: the Amazon on `sololeveling_amazon_start` is never given a bow or crossbow, because (1) the leveler equip path cannot slot launchers, (2) nothing in the weapon plan asks for one, (3) loot sells bows as junk, and (4) only a death-triggered poverty rebuy buys one. Type: code plus a table-data gap, not a profile band or point-order issue.

1. Hero lane, gear (code): let the leveler consider a launcher for a class whose build needs one: remove the blanket `miss` ban in `slotsFor` (`internal/leveler/score.go:115-117`) for a class whose prefs or table ask for a launcher, and require a bow or crossbow (with matching ammo) before the first bow skill is bought or relied on. Build-flexibility rule: the need must come from data (a table field or class prefs), not an Amazon literal; test with the Amazon and one other class. Biggest effect, own card.
2. Hero lane, gear (data): give the SoloLeveling Amazon tables a weapon plan: add `main_attack` rows (as in `build-amazon_bow_normal30.json`, weapon `bow`, ammo `bowq`) to `build-sololeveling_amazon_start.json` and the other three Amazon tables and list them in `buildNames` (`internal/gear/gear.go:21-28`, kept honest by `TestBuildNamesMatchPlandata`). Owner of the table files is the bot lane (plandata) with the hero lane for gear. This also restores `gearFilter`'s main-attack promotion and ammo rules for the new default.
3. Hero lane, loot (data row): stop `g-poor-gear` (`internal/lootrules/starter.json:43`) selling a launcher when the class needs one (keep Short Bow and crossbows for an Amazon until a better one is worn). Data row, small.
4. Hero lane, town (code, small): make the poverty rebuy trigger when a build's skills are unusable with the worn weapon (the fighter already knows: `Fighter.WeaponProblem`, `gearcheck.go:64`, and `gearFilter` returns the empty list), not only when the slot is empty. Today a Scepter counts as a weapon (`GearGate` weapon slot filled), so a hero with 5000 gold and a melee weapon never shops for a bow.
5. Lab lane, measurement: an earned Amazon rerun must log bow skill hits (the card's live check). Until fixes 1 to 4 land, a zero-write rerun will most likely repeat the Attack-only result unless a death-rebuy happens to buy a launcher.
6. Not the cause, no change: skill points, hotkey map (the unapplied town-portal slot warning is the same in both runs; it is a separate, cosmetic finding), profile bands.

## 5. Open questions (U)

- Whether the older default table `amazon_bow_normal30` would have done better: it has `main_attack` rows but `slotsFor` still bans launchers, so probably only the rebuy would fetch a bow (U; no run of it was read here).
- Why the L corpse retrieval took 16 s and the others 3 to 4 s (only the effect is read).
- Whether the Amazon's start Javelin should stay equipped until a bow is bought: `Javelin` skills (Poison Javelin, Lightning Bolt) are in the javelin profile row, not the bow row, so the start javelin does not serve the Fire Arrow order either way (U).
