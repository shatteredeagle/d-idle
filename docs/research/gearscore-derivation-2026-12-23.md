# Gear scores: what SoloLeveling does, what we do, and how to derive our own (card slstudy, TASK-75484)

> status: research, 2026-12-23. Design only: no code and no data changed. Consumer cards: section 6. Ideas and data facts only from the GPL prior art, no code copied.

Tags: V = read in the named file at the named line during this card; U = not verified, an inference, or a proposal. Classic 1.14d is the target; Koolo is a D2R bot and is flagged where used.

Short names: KS = `~/d2d-lab/priorart/Kolbot-SoloPlay/libs`; DT = `KS/SoloPlay/Functions/DynamicTiers.js`; BF = `KS/SoloPlay/BuildFiles/`; BH = `~/d2d-lab/priorart/SoloPlay-bh/Core/DynamicTiers.js`; KO = `~/d2d-lab/priorart/vietdungdev_Koolo-DiobyteVersion/internal/action/autoequip_tiers.go`; GS = `internal/gearscore`; AD = `internal/leveler/gearscore.go`.

## Summary

1. SoloLeveling's score is a flat weighted sum with hand-written constants. The build drives exactly four inputs: the `caster` flag, one skill tab, two hand-written skill lists and an optional stat list. Nothing is computed from skill points, synergies, breakpoints or the stat plan (V, section 1).
2. Our `weights.json` copies those constants faithfully, but the adapter already departs from SoloLeveling in three places, and one source note is the wrong way round (V, section 2).
3. We already own the parts a derivation needs: game-derived skill damage and cast and attack frame data, and a survival margin model (`internal/power`). A derived score is the change in that model when the piece is worn, so +skills, FCR, IAS, life, resist, block and belt size need no stat weights (U design, section 3).

## 1. SoloLeveling's score

`tier = 1 + general + resist + build + skills + chance-to-cast + charges` (V DT:529-535). A quest item or an empty runeword base scores -1 (V DT:537-550).

| Part | What it is | From the build? | Source |
|---|---|---|---|
| General | life 0.5, mana 0.5, defence 0.05, strength 1, dexterity 1, magic find 1, hit recovery 3, block 2, run speed 1, belt 1.55 per slot, cannot-be-frozen 25 (times 4 for melee) | only the times 4, by `caster` | V DT:187-200, 281-307 |
| Life and mana terms | life = vitality + max life + per-level life; mana = energy + max mana + per-level mana | no | V DT:302-303 |
| Resist | fire 3, lightning 3, cold 1.5, poison 1, counted only up to cap headroom net of the replaced piece; absorb 2.7, damage reduction 2 (percent times 2), magic 3 (percent times 2) | no | V DT:177-185, 310-363 |
| Build weights | two fixed rows. Caster: FCR 5, IAS 0, life regen 2, mana recovery 2.2, no damage terms. Melee: FCR 0.5, IAS 4, min and max damage 3, elemental 1, attack rating 0.2, crushing blow 4, open wounds 1, deadly strike 1.5, leech 4 and 2 | `caster` picks the row | V DT:202-233, 366-404 |
| Class overrides | Assassin FCR 2 and IAS 4 in the caster row; Amazon +50 for replenish quantity; -400 for Spirit on a melee build | class literal in code | V DT:204-205, 370, 426-428 |
| Skills | all 200, class 175, the build's tab 125 (a quarter on a melee weapon); each level of a listed skill 45 + 30 = 75 because both weights loop over both lists | tab and the two lists are named in the build file | V DT:271-277, 407-424 |
| Useful stats | the build's `usefulStats` (pierce, mastery) at face value, weight 1 | list in the build file | V DT:380; BF sorceress.BlovaBuild.js:13 |
| Chance to cast, charges | a fixed table of 23 skills times trigger type; teleport charges +50 when the hero cannot teleport | `caster` only | V DT:235-269, 371, 433-527, 117-174 |
| Final gear | named end-game pieces get 100000 (or 5000 to 150000) plus the score, per final build | hand list per build | V BF paladin.HammerdinBuild.js:50-74 |
| Candidate set | per-class item type and quality filter (Barbarian swords only, Paladin one-handed scepter, mace, sword, knife) | class config file | V KS/config/Barbarian.SoloPlay.js:139-140, Paladin.SoloPlay.js:141 |
| Equip rule | equip when the tier is strictly higher than the worn tier and level, strength and dexterity allow; two-handed must beat both hands together | no | V KS/SoloPlay/Functions/ItemOverrides.js:178-185, 187-215 |

Answers to the brief's sub-questions:

- **How a build's skills drive +skills weight:** they do not. `wantedskills` and `usefulskills` are written by hand per build file (V BF paladin.StartBuild.js:10-11) and are independent of the `skills:` point list. Hammerdin puts 20 points in Vigor, which is in neither list (V BF paladin.HammerdinBuild.js:11-12, 38). Whirlwind lists Bash as wanted and gives it no points, while Sword Mastery and Battle Orders get 20 and are in neither list (V BF barbarian.WhirlwindBuild.js:10-11, 21, 27). A regex scan of the 45 build files found 181 of 246 listed skills in the same file's point list (U: the scan misses conditional lists).
- **Breakpoints:** none. "breakpoint stats" is a comment above linear weights (V DT:203, 212). The newer fork carries a to-do "Breakpoint scoring similar to how res is scored" (V BH:354).
- **Tier thresholds:** none per level. The only thresholds are "strictly greater" and the final-gear offsets above. The score is level independent except per-level life and mana.
- **Hand-tuned or derived:** every number is a hand constant. Only the resist headroom is computed from the hero's state.

Three things show the constants are not calibrated truth:

- Kolbot-SoloPlay names the variable `canTele = !Pather.canTeleport()` and then tests `!canTele`, so cannot-be-frozen and run speed count only for a hero who CAN teleport (V DT:283, 285, 292). The newer fork reverses it (V BH:370, 378).
- In the newer fork the melee stat sum is a `reduce` whose result is thrown away, so attack rating, crushing blow, open wounds, deadly strike, both leeches and the demon and undead terms add nothing (V BH:515-528).
- The resist cap is 175 on every difficulty in Kolbot-SoloPlay (V DT:336); the fork uses 80 adjusted for the next difficulty's penalty and adds hardcore weights (V BH:216-240, 428).

Other prior art:

| Source | Item scoring | Worth learning |
|---|---|---|
| Koolo (D2R, not 1.14d) | the same four-part sum with per-class modifier rows and fixed scores for named uniques (V KO:17-110) | key skills come from the hero's own points (skills above 1 point, V KO:583-590) and the tab from the page with most points (V KO:689-705): a derivation of two SoloLeveling hand inputs |
| SoloLeveling (older checkout) | earlier `DynamicTiers.js` with different numbers (V `docs/research/sololeveling-deep-read-2026-12-05.md`:97-99 against DT:178-229) | the numbers drift between versions without a stated reason |
| kolbot, jaenster-kolbot, horde, kolbot-autoplay, d2bot-with-kolbot-sonic | `[tier]` is a number written in pickit lines, no formula (U: file names matched a grep, not read) | nothing to score with |
| botty, D2NG, D2BotNG, the rest | no gear score found by the grep (U) | none |

## 2. Ours today (after gswtsl and gsadapter)

| Piece | State | Source |
|---|---|---|
| Formula | SoloLeveling's four parts as one sum; resist headroom with a difficulty-aware cap (ours) | V GS/score.go:231-293 |
| Weights | every mapped number cited to a DT line | V GS/SOURCES.md:9-23, GS/weights.json:4-18 |
| Build row | 32 `sololeveling_*` ids mapped to class and `caster`; unknown class, build or slot is an error | V GS/weights.json:24-57, GS/score.go:198-226 |
| Key skills | every skill the build table buys points in | V AD:91-98 |
| Tab | the page holding most of the table's points | V AD:102-107 |
| Not mapped | chance to cast, charges, useful stats, replenish, ignore target defence, runeword-base -1, final gear, charms, secondary; merc row is our own guess | V GS/SOURCES.md:25-26 |
| Equip margin | 10 percent plus 1, tuned for the old `scoreOf` | V `internal/leveler/score.go`:366-369, `docs/gear-score-equip.md`:7 |
| Knob | `leveler.gearScore` (0) | V `docs/knobs.md`:676 |

Departures from SoloLeveling that the sources file does not list, or lists wrongly (all V):

1. **Life and mana terms are short.** The adapter fills life and mana from stats 7 and 9 only (V AD:174, `internal/leveler/score.go`:50). Vitality, energy and per-level life and mana are part of SoloLeveling's terms (V DT:302-303).
2. **Key skills are already derived, not emulated.** We count every skill the table buys (V AD:91-98); SoloLeveling counts its two hand lists. For Hammerdin we would score +Vigor, SoloLeveling would not.
3. **The teleport condition note is inverted.** GS/SOURCES.md:10 says SoloLeveling counts run speed "only when the hero cannot teleport"; the file read literally does the opposite (V DT:283-292). Our always-count rule matches the newer fork's intent, not the cited file.
4. **A table the weights do not list scores as the class default without an error** (V AD:71-74, 84-86). That is a quiet fallback inside one class (U whether the build-flexibility rule allows it).
5. Linear FCR (V GS/score.go:255) although `internal/gear/score.go`:43-63 holds a per-class FCR breakpoint table (S per that file) used by the old scorer.

## 3. A derivation method

Idea: stop weighing stats. Score a piece by what it does to the hero in the model we already trust for readiness.

`score(item) = U(hero with item in the slot) - U(hero with the slot's current piece)`, where `U = log(survival margin) + utility`.

The margin is `internal/power`: life the hero can spend divided by life the pack takes while the hero kills it (V `internal/power/margin.go`:69-71). Its hero terms are life, potions, defence, block, resist, offence, merc and sustain (V `internal/power/hero.go`:33-42, 45-66). The offence term is computed from game-derived skill damage per level with synergy sets and from cast and attack frame counts (V `internal/power/skilldamage.go`:11-13, 144, 153, 285), with the main attack read from the build table (V `internal/power/archetype.go`:103).

| Stat on the item | Derived from | Replaces the constant |
|---|---|---|
| +all, +class, +tab, +single skill | re-run `Estimate` with the main attack's level and each synergy's points raised by what the item grants to THAT skill (tab and class membership from the skill table) | 200, 175, 125, 75, the weapon divisor, the hand skill lists |
| FCR, IAS | `CastTicks` or `AttackTicks` before and after: worth zero between breakpoints, a step at one | 5, 0.5, 4, 0, the Assassin override |
| Weapon damage, enhanced damage, attack rating | `Attack.WeaponAvg`, `DmgPct`, hit chance | 3, 3, 0.2, our `Damage x AvgDamage` |
| Life, vitality, per-level life | `MaxLife` (class life per vitality from the class traits table, U: not read) | 0.5 |
| Resists, max resist | `Resist`, `ResistMax` against the element mix of the reference packs | 3, 3, 1.5, 1 and the headroom rule (kept; it falls out of the cap) |
| Defence, block | `Defence`, `BlockPct` | 0.05, 2 |
| Belt size | `Potions` ("healing potions that can reach the belt") | 1.55 |
| Life regen, leech | `Sustain` | 2, 4 |
| Mana, energy, mana recovery | pool and regen against `ManaPerSec` of the main attack (V `internal/power/skilldamage.go`:274): a term only while the attack cannot be sustained | 0.5, 2.2, `mana_heavy` |
| Strength, dexterity | the build's stat plan: points the piece frees for vitality, and requirements it unlocks | 1, 1 |

Inputs: the build table row for the hero's level (skills, stat points), the class, the worn gear, the difficulty, and a reference encounter set. Data needed: all exists except the reference set per level band (the danger generator's packs for the areas of the next act gate, `internal/plandata/actgates.json`, U: not read) and a small utility table.

What stays a tuned constant, and how to validate each:

| Constant | Why it cannot be derived | Validation |
|---|---|---|
| Horizon: which areas ahead form the reference packs | a preference between now and later | corpus agreement plus the earned arm |
| Exchange rate for magic find and gold find against margin | value outside combat | owner choice; arm with it at zero |
| Run speed, hit recovery | movement and stun are not in the margin model | keep SoloLeveling's numbers, tagged U, until the model has the term |
| Cannot-be-frozen bonus | the chill slow is not modelled | same |
| Socket option value | future runeword, not present stats | same |
| Equip margin (hysteresis) | churn cost, not item worth | count swaps per hour in an earned run |
| Merc row | a different wearer and model | separate card, not here |
| Final-gear lists | knowledge of named items | stays data per build, optional |

A new build then needs only its catalog row and table: no weights row, no `caster` flag, no skill lists. A class or skill the data lacks is an error naming it (the estimator already does this, V `internal/power/skilldamage.go`:285-292). Tests run against two builds of different classes.

## 4. Validation plan

1. **Corpus (offline).** A fixed file of item pairs per slot, each with a hero state (class, build id, level, difficulty, worn resists). The reference pick is our SoloLeveling arm, `Weights.Score`, which already runs in tests (V GS/sololeveling_test.go:6-24). No JavaScript is executed. Pairs that depend on unmapped terms are excluded and counted.
2. **Agreement rate** per shipped `sololeveling_*` build: the share of decisive pairs (reference margin above the equip margin) where the derived score picks the same piece. Target: U, proposed 90 percent, set by the owner after the first measured run. Every disagreement is listed with both scores and filed as "ours is right" (with the model term that says why, for example an FCR point between breakpoints), "SoloLeveling is right" or "unknown". Agreement is a proxy: section 1 shows the reference has bugs.
3. **Earned arms (the real check).** A third arm next to the existing `level.fresh-andariel-a` and `-b` rows (V `tools/provingground/scenarios/levelfresh.json`:61, 123, 379), same seeds, derived score on, zero writes after the start, for two classes at least.
4. **Regression means** any of: agreement falls on a build after a change with no filed reason; the earned arm is worse than arm B on the G1 reading (Andariel kill rate, `release/gates.json`), on deaths or on game minutes to the same level, beyond the seed spread of arm B; more equip swaps per hour than arm B; any build that errors where arm B scored.

## 5. Risks and dead ends

- The margin model's defence and block terms are U until its own live checks run (V `internal/power/hero.go`:20). A derived score inherits every flaw of the model; the corpus disagreement list is the guard.
- The model has no term for movement, stun, chill or mana starvation. Those stay constants, so "no hand-tuned numbers" is not fully reachable (section 3 table).
- Multi-strike and sequence skills are flagged approximations (V `internal/power/skilldamage.go`:263-264): melee builds will be less trustworthy than casters at first.
- Unidentified items are rated from the base alone (V `docs/gear-score-equip.md`:7); derivation does not fix that.
- Import direction: `internal/gearscore` is lane hero and `internal/power` is lane bot (V `tools/lanes/check.py --lane-of`). U whether hero may import it.
- Dead end: fitting weights by regression to SoloLeveling's picks. It reproduces the hand constants, bugs included, and still needs a row per build.
- Dead end: deriving wanted and useful lists from SoloLeveling's point lists. They do not correspond (section 1).
- Dead end: per-level tier thresholds from item tables. No prior art uses them; "better than worn by a margin" is enough.
- The owner decision of 2026-12-22 is to emulate SoloLeveling for every class (V `docs/decisions.md`:284). A derived score is a new arm for comparison, not a default, until the owner decides.

## 6. Cards, ranked (at most 8)

| # | Card | Lane (labels) | Owns | Size | After |
|---|---|---|---|---|---|
| 1 | gscorpus: fixed item-pair corpus and agreement report for every weights build | hero | `internal/gearscore/` (testdata, test) | M | none |
| 2 | gssrcfix: correct the teleport note, map vitality, energy and per-level life and mana, list the key-skill and class-default departures | hero, bot | `internal/gearscore/SOURCES.md`, `internal/leveler/gearscore.go` | S | none |
| 3 | gsderiveskill: +skills worth from the skill damage data, as a second scorer behind `leveler.gearScore` 2 | hero | `internal/gearscore/` | M | 1 |
| 4 | gsderiverate: FCR and IAS by frame breakpoints | hero | `internal/gearscore/` | S | 3 |
| 5 | gsderivedef: life, resist, defence, block, belt and sustain from the margin against reference packs | hero | `internal/gearscore/` | L | 3 |
| 6 | gsmana: mana pool and recovery against the main attack's mana per second | hero | `internal/gearscore/` | S | 3 |
| 7 | gsmargin: equip margin restated for the new score scale, swap count in the run report | bot | `internal/leveler/score.go` | S | 1 |
| 8 | gsarm: derived-score arm rows for two classes, seeds of the existing arms | lab (path class commons) | `tools/provingground/scenarios/levelfresh.json` | S | 4, 5, 6, 7 |

Open question for the owner: is the derived score allowed to disagree with SoloLeveling where the disagreement list says "ours is right", given the 2026-12-22 decision?

## Appendix: files read

In the repo: `AGENTS.md`, `docs/agents/rules-short.md`, `docs/START-HERE.md` (top), `docs/gear-score-equip.md`, `docs/research/sololeveling-deep-read-2026-12-05.md` (section 2.5), `docs/decisions.md` (Current truth, the 2026-12-22 lines), `docs/backlog-howto.md` (partial rules), `docs/knobs.md` (one row), `internal/gearscore/score.go`, `weights.json`, `SOURCES.md`, `sololeveling_test.go`, `internal/leveler/gearscore.go`, `internal/leveler/score.go` (margin, stat ids), `internal/gear/score.go` (top), `internal/power/margin.go`, `hero.go`, `skilldamage.go`, `archetype.go` (signatures), `internal/data/monsterdmg.go` (signatures), `internal/plandata/build-catalog.json`, `build-sololeveling_paladin_start.json`, `data/gearTiers/gearTiers.go`, `paladin.json` (top), `tools/provingground/scenarios/levelfresh.json` (row ids), `tools/lanes/check.py` (run).

Outside the repo: the coordinator's audit note of 2026-12-22 (written before gswtsl, now partly out of date); Kolbot-SoloPlay `DynamicTiers.js` (whole), `ItemOverrides.js` (lines 95-260), `Globals.js` (1017-1062), `TownOverrides.js` (grep only), `BuildFiles/paladin.StartBuild.js`, `paladin.HammerdinBuild.js`, `barbarian.WhirlwindBuild.js` (top 60), a field grep and regex scan over all 45 build files, the seven `config/<Class>.SoloPlay.js` tier lines; SoloPlay-bh `Core/DynamicTiers.js` (180-560); Koolo `autoequip_tiers.go` (1-140, 422-453, 560-626, 689-711). Not read: `data/gearTiers` beyond one file (fixed lab loadouts, not a score), the other prior-art trees beyond a file-name grep.
