# Barbarian level plan proposal, Normal Act 1 to 2 (clvl 1 to 25)

Author: d2-sme agent (advice, docs only). Tags: V = read in a file this run, EXP = veteran experience, not looked up, U = unsure. Classic 1.14d. Nothing here is verified live; no shipped data is edited.

## 1. What runs today (V)

- `internal/plandata/levelplan-normal.json`: class `barbarian` has 16 slices (`build: barbarian_melee_normal30`) but `active: false` (review only). Its Stony Field slice is entry 7 exit 12, Cold Plains 4 to 8, caves 6 to 9, Dark Wood plus Black Marsh ("woods") 9 to 13, Tamoe 10 to 14, Catacombs 13 to 18.
- Because the class plan is inactive, `ApplyFarmBand` (`internal/bot/plan_farmband.go`) gives the Barbarian the `martial` family bands of `internal/plandata/farmband.json` (families: paladin, barbarian, amazon, assassin). All 16 normal martial rows say "copied from the shipped Paladin level plan v3 row". That is the log line the owner saw. So Stony Field was window 5 to 8 (kit 6) instead of the Barbarian row's 7 to 12.
- A class-specific row set needs a new family in `farmband.json` (`"barbarian": ["barbarian"]`, removed from `martial`; `Families` rejects a class in two families, farmband.go line 79) and a `difficulties.normal.barbarian.bands` list. A family with no bands for a difficulty errors (farmband.go line 162). No Go change otherwise. Code and tests that name the martial list (`internal/plandata/farmband_test.go`, `plan_farmband_test.go`) may need the new family: U, a worker checks.
- Config hash: V `tablesHash()` in `internal/effcfg/effcfg.go` hashes every file in the embedded `plandata.FS`, so editing `farmband.json` moves `plan.tables_hash`. It belongs in 0.1.9 Group 2 with fresh G1 to G5 evidence, as the brief says.
- `early10` guard: I found no `early10` string in the Go sources (grep of internal, V); I cannot say what it names. `route.monasteryMinLevel` default 10 (V `internal/env/tuning_route.go` line 104) holds the Andariel road, so no band below needs to enforce it.

## 2. Veteran reasoning (EXP unless tagged)

- Clvl 1 to 5: Hand Axe 3 to 6, Bash is the only attack skill; Double Swing (clvl 12) and Frenzy (clvl 24) are far off (U on exact skill requirement levels). Life about 55 plus 2 per clvl: clvl 5 is about 63, about the same as a Paladin, but a Paladin has auras and Sacrifice-class skills early and the Barbarian does not. Bot dps 9.5 at clvl 5 is the proof: a Stony Field pack (Rakanishu superunique, mlvl about 6, 4x life) is a long fight.
- The first real power spike is points in Sword/Axe Mastery plus a better weapon (any 2 one-handers or a found sword), and the free Rogue after Blood Raven. A Rogue (Kashya, quest reward) takes about a third of the damage burden at clvl 6 to 10; before that the Barbarian is alone. Whether to hire is a player/gear decision (gold); the plan below uses `no_merc_add`-like thinking only through a wider window, since farmband has no merc key.
- Human routing: Blood Moor to clvl 4, Den once (Akara skill point), Cold Plains to 7, Stony Field from 7 or 8 (the rakanishu pack and Cairn waypoint), caves for filler, Blood Raven at 7 to 8 with 4+ healing potions, Black Marsh and Dark Wood from 8 to 9, Tamoe 10, Cellars/Catacombs from 13.
- Zone shadow numbers need=1.5, stay=1.2: the log said bad=1.29 low=0.85 at clvl 5 (risky: 1.29 is under need 1.5). Stony Field entry at clvl 7 adds about 2 levels of life (+4 life plus whatever Vit) and one more mastery point, so the shadow should read bad about 1.0 or lower and word `ok` or `warn`: U, never simulated; verify live (section 5).

## 3. Proposed rows (JSON shape of farmband.json; `tag` per row, risk in `why`)

Windows are inclusive minLevel to maxLevel. Rows differ from the copied Paladin ones where marked.

| id | areas | min-max | kit | vs shipped | tag | risk |
|---|---|---|---|---|---|---|
| blood_moor | 2 | 1-4 | | exit 3 to 4 (Bash hits slow; XP 156/min vs CP 436 matters less than survival) | EXP | low |
| cold_plains | 3 | 4-8 | 5 | entry 3 to 4, kit 4 to 5 | EXP | low |
| stony_field | 4 | 7-10 | 8 | entry 5 to 7, exit 8 to 10, kit 6 to 8 | EXP | the stall fix; Rakanishu floor 6 (V boss1-trace, Paladin) so Barbarian 7 |
| caves | 9, 13 | 6-9 | | same (Cave 1 mlvl low; filler while Stony Field is "risky") | EXP | low |
| black_marsh | 6 | 8-11 | | entry 7 to 8 | EXP | medium |
| dark_wood | 5 | 9-12 | | entry 8 to 9, exit 11 to 12 (Treehead floor 8 Paladin) | EXP | medium |
| tamoe | 7 | 10-14 | | entry 9 to 10, exit 13 to 14 | EXP | medium (Highlands: no merc) |
| jail | 29 | 13-16 | | entry 11 to 13 (Barracks mlvl 11 to 12; monastery floor 10 only opens the road) | EXP | medium |
| catacombs | 35, 36 | 14-19 | | entry 12 to 14, exit 18 to 19 | EXP | medium; Andariel floor 15 to 17 with life 260 (V docs/sme/class-barbarian.md section 10) |
| forgotten_cellars | 24, 21, 22, 23 | 16-22 | | entry 15 to 16 | EXP | medium |
| catacombs_late | 36, 35, 34, 33 | 16-24 | | entry 15 to 16 | EXP | medium |
| rocky_dry_hills | 41, 42 | 17-24 | | entry 16 to 17 | EXP | Act 2 mlvl 14 to 15 |
| far_oasis | 43 | 18-25 | | entry 17 to 18 | EXP | |
| lost_city | 44 | 20-26 | | entry 19 to 20 | EXP | |
| claw_viper_temple | 58, 61 | 22-27 | | entry 21 to 22 | EXP | |
| ancient_tunnels | 65 | 23-28 | | entry 22 to 23 | EXP | |

Quest rows (Den, Blood Raven, Cain, Countess, Smith, Andariel) are not in farmband.json; the journey and campaign floors own them. Recommendation for the main agent: Blood Raven at clvl 7 with 4+ healing potions and two one-handers (V docs/sme/class-barbarian.md section 10 gives 5 to 7), Andariel at clvl 15 to 17 with life 260.

Entry rule of thumb used: Barbarian entry = Paladin entry + 1 to 2 for Normal Act 1 (EXP: no auras, no ranged option, weak Bash dps until Double Swing and Mastery points). Exits are shifted by the same amount so the bands stay monotone and no gap opens (the hour4 gap).

## 4. Paste-ready JSON

```json
{"id":"blood_moor","areas":[2],"minLevel":1,"maxLevel":4,"tag":"EXP","why":"Barbarian: the only field of clvl 1 to 3; Bash at hand-axe damage clears slowly, so one level more here"},
{"id":"cold_plains","areas":[3],"minLevel":4,"maxLevel":8,"tag":"EXP","kitLevel":5,"why":"Barbarian: entry 4 (Paladin 3), kit 5; Bishibosh floor 5 (V boss1-trace)"},
{"id":"stony_field","areas":[4],"minLevel":7,"maxLevel":10,"tag":"EXP","kitLevel":8,"why":"Barbarian: entry 7 (Paladin 5); shadow word risky at clvl 5 in the Neo log (bad 1.29 vs need 1.5); Rakanishu floor 6 (V boss1-trace) plus no auras"},
{"id":"caves","areas":[9,13],"minLevel":6,"maxLevel":9,"tag":"EXP","why":"filler while Stony Field is not open; same window as the Paladin row"},
{"id":"black_marsh","areas":[6],"minLevel":8,"maxLevel":11,"tag":"EXP","why":"Barbarian: entry 8 (Paladin 7)"},
{"id":"dark_wood","areas":[5],"minLevel":9,"maxLevel":12,"tag":"EXP","why":"Barbarian: entry 9 (Paladin 8); Treehead floor 8 (V boss1-trace)"},
{"id":"tamoe","areas":[7],"minLevel":10,"maxLevel":14,"tag":"EXP","why":"Barbarian: entry 10 (Paladin 9)"},
{"id":"jail","areas":[29],"minLevel":13,"maxLevel":16,"tag":"EXP","why":"Barbarian: entry 13 (Paladin 11); first Barracks level"},
{"id":"catacombs","areas":[35,36],"minLevel":14,"maxLevel":19,"tag":"EXP","why":"Barbarian: entry 14 (Paladin 12), exit 19"},
{"id":"forgotten_cellars","areas":[24,21,22,23],"minLevel":16,"maxLevel":22,"tag":"EXP","why":"Barbarian: entry 16 (Paladin 15)"},
{"id":"catacombs_late","areas":[36,35,34,33],"minLevel":16,"maxLevel":24,"tag":"EXP","why":"Barbarian: entry 16 (Paladin 15)"},
{"id":"rocky_dry_hills","areas":[41,42],"minLevel":17,"maxLevel":24,"tag":"EXP","why":"Barbarian: entry 17 (Paladin 16)"},
{"id":"far_oasis","areas":[43],"minLevel":18,"maxLevel":25,"tag":"EXP","why":"Barbarian: entry 18 (Paladin 17)"},
{"id":"lost_city","areas":[44],"minLevel":20,"maxLevel":26,"tag":"EXP","why":"Barbarian: entry 20 (Paladin 19)"},
{"id":"claw_viper_temple","areas":[58,61],"minLevel":22,"maxLevel":27,"tag":"EXP","why":"Barbarian: entry 22 (Paladin 21)"},
{"id":"ancient_tunnels","areas":[65],"minLevel":23,"maxLevel":28,"tag":"EXP","why":"Barbarian: entry 23 (Paladin 22)"}
```

Also in the file: `"families": {"martial": ["paladin","amazon","assassin"], "barbarian": ["barbarian"], ...}` and `difficulties.normal.barbarian = {"bands": [...]}`.

## 5. Verification and what is missing

- Live: a fresh Barbarian log should show `farm band stony_field: Barbarian: entry 7`, no Stony Field before clvl 7, zone shadow word below `risky` at entry, deaths 0 over the band; compare with the Neo log (clvl 5, bad=1.29).
- Not checked: whether a Rogue hire (Kashya) happens in the bot and when; Barbarian skill requirement levels (U); `early10`; simulation of XP/min with the shifted bands (levelplan sim, `internal/levelplan`, could price the one-level delays).
- Gap in docs/sme: no Barbarian Normal Act 1 per-level damage table (hand axe vs found weapons), so entries are judgments, not computed.
- Consumer: 0.1.9 Group 2 (data change, moves `tables_hash`; G1 to G5 fresh evidence).
