# gswire study: real data for the derived gear-score interfaces

> status: study for card gswire (TASK-75533, step one, doc only) and lab card gsarm (TASK-75505). No code, data or knob changed. Tags: V = read in the repo at the cited file:line on the tip of agent/gswire (which holds origin/main as of 2026-12-23), U = unverified or judgment. Owner decision 2026-12-23: the derived score must MATCH SoloLeveling first (about 90 percent agreement on `internal/gearscore/testdata/corpus.json`) and diverges only where earned runs show ours does better; nothing here changes that.

## 0. What is on main (V)

- Four interfaces in the hero package `internal/gearscore`, none implemented outside tests: `SkillModel` (`derive_skills.go:23-32`), `RateModel` (`derive_rates.go:40-44`), `ManaModel` (`derive_mana.go:23-38`), `MarginProvider` (`margin.go:8-10`).
- Scorer entry points: `Score` (`score.go:234`), `ScoreWithSkills` (`derive_skills.go:214`), `ScoreWithRates` (`derive_rates.go:140`), `ScoreWithMana` (`derive_mana.go:167`), `ScoreDerived(sw, rw)` (`derive_rates.go:145`). All go through the private `score(it, h, replaced, sk, rt, mn)` (`score.go:240`).
- Real implementation of one interface: `powerMargin` in `internal/leveler/gearmargin.go:12-47` (V), built by `newPowerMargin(model, baseHero, archetype, pack)` (`gearmargin.go:21`), unused so far (comment line 11: "Nothing consumes it yet").
- Two gaps found in the hero package itself (V, grep of `MarginProvider|func (w \*Weights)` over `internal/gearscore`): (a) no method of `Weights` takes a `MarginProvider`; the interface is declared and nothing calls it; (b) no entry point combines the skill, rate and mana weights: `ScoreDerived` takes skills and rates only, `ScoreWithMana` takes mana only. The leveler cannot get a full derived score without a hero-lane card for both (see section 6).

## 1. Where a derived scorer plugs in (V)

- Knob: `leveler.gearScore`, Default 0, Min 0, Max 1, `NoHandicap` (`internal/env/tuning_leveler.go:15`; field `GearScore int` at `:8`).
- Only reader: `func (l *Leveler) gearScoreOn() bool { ... GearScore > 0 }` (`internal/leveler/gearscore.go:55-57`). Any value above 0 is "on"; the code never tests the value 1 specifically. Callers: `equip.go:64` (worn gear and pack) and `shop.go:188` (vendor stock), both call `rescoreGear`.
- `rescoreGear` (`gearscore.go:197-251`) builds one `Weights` (`gearscore.Default()`), the build info (`buildInfo`, `:70-100`), the hero (`heroOf`, `:184-189`), then for worn items `w.Score(it, h, &it)` and for candidates `w.Score(it, h, rep)` where `rep` is the item worn in the candidate's first slot. The derived path is a branch at exactly these two `w.Score` calls: build once per `rescoreGear` call a `derived` struct holding `SkillWeights`, `RateWeights`, `ManaWeights` and the margin provider, then call the derived scorer instead of `w.Score`. The three weight structs depend on the build and character, not on the item, so they are computed once per call, not per item.
- `gearItem` (`:126-178`) already maps a candidate to `gearscore.Item` for both paths; the derived path needs no new item fields (FCR, IAS, Mana, ManaRegen, Energy, ManaPerLevel, ManaAfterKill are filled at `:110-111` and used by the derive tests; `ManaAfterKill` has no `fillStats` line, see section 4 U).

## 2. Per interface

### 2.1 SkillModel (derive_skills.go)

Methods: `Offence(class, skill string, level int, synergyPoints float64) (float64, error)`, `Synergies(class, skill) ([]string, error)`, `Tab(class, skill) (int, error)`. Plan input `SkillPlan{Class, Build, Attack, Points map[string]int}` (`derive_skills.go:35-40`).

Per item the leveler supplies nothing (weights depend on the build): per build it supplies the plan, i.e. skill points at the end of the table and the main attack.

| data | exists | missing | how cheap |
|---|---|---|---|
| Damage of one use at level L with synergy points P | V `power.SkillData.Estimate(class, Attack)` (`internal/power/skilldamage.go:285`) returns `OffenceDPS.PerUse`; data `internal/power/skilldamage.json` (131 skills, V counted) with the per-level elem/phys ranges and synergy sets (`skilldamage.go:20-26`) | `Estimate` needs a weapon average for weapon skills (`:312-316` returns FlagWeaponUnread, DPS 0, no error) so `Offence` for Zeal, Smite, Frenzy would return 0 and the derivation would fail with "no damage" | S: pass a nominal weapon average (the worn weapon's `AvgDamage`, `gearscore.go:137`) in the adapter; spells need none |
| Unit of "Offence" | `OffenceDPS.PerUse` is damage per use, the same for every call | none | free |
| ErrNoDamage for auras, buffs | `Estimate` returns an error ("deals no damage", `:327`) rather than a sentinel | adapter must map that case to `gearscore.ErrNoDamage` (e.g. when the skill has no elem/phys data or `rangeAvg` sums to 0) | S |
| Synergies of a skill | V `data.Skill.Synergies()` (`internal/data/skills.go:168`, parsed from `DmgSymPerCalc`/`EDmgSymPerCalc`) | `skilldamage.json` itself has no synergy name list (only the sets none/all1/all20), so use `l.e.Data.SkillByName` | S, data is already in `leveler` (`gearscore.go:92` uses `l.e.Data.SkillByName`) |
| Tab of a skill | V `data.Skill.Page` (`skills.go:19`, 1 to 3, 0 if none); also the test file `internal/gearscore/testdata/skilltabs.json` (V exists, test only) | none; skills with Page 0 are an error in the derivation (`derive_skills.go:90-92`) | free |
| Class code | V `SkillData.ClassCode` (`skilldamage.go:117`) | none | free |
| Skill plan (points per skill, main attack) | V `leveler.Build.Rows[].Skills` (`build.go:32-45`); `buildInfo` already walks them (`gearscore.go:89-97`); main attack V `gear.MainAttackAt(build, clvl)` (`internal/gear/gear.go:435`), used by `combat/gearcheck.go:85` and `bot/diffready.go:199` | cumulative points per skill up to the hero level (a sum over rows with `Clvl <= level`; quest points need the quest flag, U: ignore quest-tagged rows or count them as bought); `gear` is imported by `leveler` already (`build.go:16`) | S |
| Skills above 20 / synergy cap | `SkillData` clamps level to `len(sk.Levels)` (`:288-291`) | none | free |

Note: `SkillUnit` 2250 is a calibration (U, `derive_skills.go:57`), outside this study.

### 2.2 RateModel (derive_rates.go)

Method: `Ticks(RateQuery{Class, Skill, WeaponClass, WSM, FCR, IAS}) (ticks int, kind string, err error)`. Plan `RatePlan{Class, Build, Attack, WeaponClass, WSM, HaveFCR, HaveIAS}`; `HaveFCR/HaveIAS` are the totals from the other slots, so the leveler computes them per slot (total worn minus the replaced piece), unlike the weights of 2.1.

| data | exists | missing | how cheap |
|---|---|---|---|
| Frames by class, mode, weapon class | V `SkillData.Frames(class, mode, wclass)` (`skilldamage.go:128`), table `frames` in `skilldamage.json` (e.g. ama A1/1HS 16, KK, S1) | none | free |
| Attack ticks | V `AttackTicks(frames, ias, wsm)` (`:144`) | none | free |
| Cast ticks (plain vs sequence) | V `CastTicks(frames, fcr, sequence)` (`:153`) | none | free |
| Min delay | V `Skill.DelayFrames` (`:38`), applied in `Estimate` (`:359`) | `Estimate` computes ticks internally and returns only `Seconds`; there is no exported "ticks of skill S" function. Adapter options: (a) re-implement the 15 lines (`mode := SeqTrans or Anim; frames; Cast/AttackTicks; max(delay)`, `:337-360`) using exported `Frames`, `CastTicks`, `AttackTicks` and `Skill` fields: all are exported, so no change to `internal/power` is needed; (b) call `Estimate` with a dummy weapon and divide `Seconds` by `TickSeconds` | S (a), XS (b); (b) is lossy for weapon skills with `WeaponUnread` | S |
| Rate kind of the skill | V `Skill.RateKind` ("cast" | "attack" | "attack_sq"); the interface wants `cast` or `attack` | adapter maps `attack_sq` to `RateAttack`; note `Estimate` flags the sequence rate as U (`FlagSequenceRate`, `:352`) | XS |
| Weapon class and WSM of the wielded weapon | V `data.Items[].WClass` (`internal/data/items.go:105`, loaded `:149`) and `.Speed` (`:92`, weapons.txt `speed`) | the class string case (items.txt gives "1hs", the frame table is keyed "1HS", U: uppercase it) and the weapon class of hand-to-hand/no weapon ("HTH"); `gearItem` does not carry them into `gearscore.Item`, but the adapter reads the worn weapon unit instead | S |
| Worn FCR / IAS | V `d2.Player` has gear totals? no: V `fillStats` sets per-item `FCR`, `IAS` (`gearscore.go:109-110`, stats 105 and 93, `power/hero.go:28-29`) so totals are the sum over `eq` items | totals of the other slots = sum of `gearItem(...).FCR/IAS` over `eq` except the replaced slot; no existing helper | S |

U: IAS on a weapon skill also depends on the weapon's own IAS and skill-specific IAS tables; the model uses total IAS and the WSM of the weapon. That is the model's own simplification (`derive_rates.go:8-16`), not a data gap.

### 2.3 ManaModel (derive_mana.go)

Methods: `ManaPerUse(class, skill, level)`, `Pool(class, charLevel, energyPoints)`, `PerEnergy(class)`, `RegenPerSec(class, pool)`, `PotionMana(class)`. Plan `ManaPlan{... Rates RateWeights, WindowSeconds, Kills, ManaPotions, HaveMana, HaveRecovery ...}` (`derive_mana.go:44-61`).

| data | exists | missing | how cheap |
|---|---|---|---|
| Mana per use at level | V `Skill.Mana []float64` per level in `skilldamage.json` (`skilldamage.go:39`, used `:366`); also V formula `data.Skill.ManaCost`-style at `skills.go:160-162` (`max(MinMana, (Mana+LvlMana*(lvl-1)) << ManaShift / 256)`) | none | free |
| Pool: start mana and per-level and per-energy gains | V `reach.Class{StartMana, ManaPerLevel, ManaPerEnergy}` (`internal/reach/reach.go:33-41`, charstats.json; the formula at `:119` `StartMana + ((lv-1)*ManaPerLevel + ene*ManaPerEnergy)/4`) and V `data` charstats rows `ManaPerLevel`, `ManaPerEnergy` (`skills.go:190-191`, `:235-236`) | the file comment says `StartMana` is S, not V, except the Sorceress (`reach.go:30`); `EnergyPts`: stat points put in energy come from the build table `Row.Attr[Ene]` (`build.go:20-26`) sum | S |
| PerEnergy | V as above | none | free |
| Natural mana regeneration per second | NOT FOUND. grep for `regen` over `internal/reach`, `combat/resource.go`, `d2`, `combat/classdata` finds only an estimate comment (`combat/resource.go:202`: "U regeneration figure") | no data file and no function. In classic 1.14d mana fills by a rate tied to max mana (U: from memory, roughly the whole pool in 100 seconds scaled by the recovery bonus, not verified against game.exe here) | M: needs a probe or a decomp reading; until then a stated constant (U) in `internal/leveler`, flagged |
| Mana potion restore | V constant `PotionMana` is a belt-column kind (`internal/resource/beltspec.go:122`), not a restore amount; no restore value found in `internal/data` (grep `PotionMana|manapot` only `resource/`) | amount per potion tier (U) is not in a table the adapter can read | M: potion restore amounts are in the game's misc.txt (U: not checked whether `internal/data` loads the `mana` fields); else a constant per tier flagged U |
| Window seconds, kills, potions carried | NOT FOUND as data. Closest: the leveler's trip cadence is a plan matter | all three are plan parameters the derived path invents (U) | S per number, but they are judgment: set them in one data table, not literals |
| HaveMana, HaveRecovery of other slots | V per-item `Mana` (`gearscore.go:158`) and `ManaRegen` (`:110`); totals by summing `eq` | helper to sum | S |
| Level, energy points | V `p.Level` (`heroBuild.level`, `gearscore.go:36`), energy points from the table | none | S |

The mana path needs the rate path first (`plan.Rates.BaseTicks`), so order is skills, rates, mana.

### 2.4 MarginProvider (margin.go)

Method: `ItemMargin(h gearscore.Hero, it gearscore.Item, worn *gearscore.Item) (float64, error)`.

| data | exists | missing | how cheap |
|---|---|---|---|
| The real provider | V `powerMargin` (`internal/leveler/gearmargin.go:12-47`), `SwapMargin` (`internal/power/gearswap.go:36`), `GearDelta` mapping (`gearmargin.go:28-38`: life, mana, defence, block, resist, weapon damage) | its stated gaps (`gearmargin.go:11`, U): elemental damage, leech, skills and speed stats of an item count 0 | none beyond the stated limits |
| power.Model | V `power.NewModel(danger.Params)` (`power/margin.go:38`) | where the leveler gets `danger.Params` (a bot-lane import; `leveler` already imports `power`) | S |
| Base hero in model units | V `power.HeroFromPlayer(p, merc, potions)` (`power/hero.go:104`) | the merc sheet and potion count are bot state (`d2.MercSheet`); pass nil and 0 and flag the quality as default, as `Hero.Quality` already does | S |
| Archetype | V `Profiles.Resolve(BuildSpec)` (`power/archetype.go:28`; unknown class or skill is an error) and `Profiles.Archetype(id)`; build spec from the same plan as 2.1 plus `Attack`, `Contact` | `BuildSpec` fields from the table: the same plan | S |
| Pack (the reference encounter) | V `power.PackOf(zone, encounter, ...)` (`power/zone.go:63`), `BossPack(boss)` (`:166`) | which zone or boss a gear decision is measured against: not defined. The hero is in town or on the way to an area; the natural choice is the area the leveler is about to farm (U) | M: a decision, not data; start with the next quest boss or area of the plan, defined in one place |
| Consumed by a scorer | NOT consumed: no `Weights` method calls `MarginProvider` (section 0 gap a) | a hero-lane method such as `ScoreWithMargin` or a combined derived result | M, hero lane |

## 3. What the leveler supplies per item and per decision (V)

Per candidate item: `gearscore.Item` from `gearItem` (`gearscore.go:126-178`); per worn replaced item: the same via `l.gearItem(old, slot, gb)` (`:224`). Per hero: `heroOf` (`:184`). Per build (once per `rescoreGear`): the `Weights`, `heroBuild` (`gearscore.go:30-38`), and for derived: plan points and the main attack at the hero level. Nothing in the pipeline is per-skill-per-item.

## 4. Smallest adapter design: `internal/leveler/gearwire.go`

One new file, no class literals, builds are data, an unknown class or table is an error naming it (AGENTS.md build flexibility).

- `type derivedScorer struct { w *gearscore.Weights; sw *SkillWeights; rw *RateWeights; mw *ManaWeights; mg gearscore.MarginProvider; ... }` plus `func (l *Leveler) newDerived(p *d2.Player, gb heroBuild, eq map[int]Cand) (*derivedScorer, error)`.
- `type levelerModels struct { sd *power.SkillData; data *data.DB }` implementing `SkillModel`, `RateModel` and `ManaModel` (one struct, three method sets, as the interfaces do not clash: `Offence`, `Synergies`, `Tab`, `Ticks`, `ManaPerUse`, `Pool`, `PerEnergy`, `RegenPerSec`, `PotionMana`).
  - `Offence`: `sd.Estimate(class, power.Attack{Skill, Level, SynergyPoints, WeaponAvg, ...})` returns `PerUse`; map a no-damage error to `gearscore.ErrNoDamage`; weapon average is the worn weapon's.
  - `Synergies`/`Tab`: `data.SkillByName(...).Synergies()` and `.Page`.
  - `Ticks`: composed from `sd.Frames`, `CastTicks`, `AttackTicks`, `Skill.DelayFrames` (all exported).
  - `ManaPerUse`: `Skill.Mana[level-1]`. `Pool`, `PerEnergy`: `reach.LoadTables()` classes.
  - `RegenPerSec`, `PotionMana`: no data today (section 2.3): return an error naming the missing table until a data file exists, so the arm cannot silently use a guess. A derived path that errors is logged and falls back as for any `rescoreGear` error: today `equip.go:120-124` logs "no swaps planned" and plans none; gsarm's regression rule "a build that errors where arm B scored" counts that.
- The plan inputs (`SkillPlan`, `RatePlan`, `ManaPlan`) are built from `Build.Rows` and `gear.MainAttackAt(build.Name, level)` with the build id of `buildInfo` (`gearscore.go:79-85` already errors on a build the weights do not list).
- `powerMargin` is reused as is; construct with `power.NewModel`, `power.HeroFromPlayer`, `Profiles.Resolve`, one pack.
- Pure functions plus tests: two classes (Sorceress and Paladin have test data, `derive_*` comments), plus fakes like the derive tests.

Hero-lane prerequisites, to hand over before step two (not edits here): (1) a `Weights` method taking skill, rate, mana weights and an optional margin together; (2) `ManaAfterKill` fill (`it.ManaAfterKill` is read at `derive_mana.go:166` but `fillStats` never sets it: V by reading `gearscore.go:106-123`; stat id not checked, U).

## 5. leveler.gearScore = 2

- Today the knob row is Min 0, Max 1 (`tuning_leveler.go:15`) and the only reader tests `> 0` (`gearscore.go:55-57`), so value 2 would behave exactly as 1 until code reads it; Max 1 would reject 2 in the knob validation (U: not run, validation exists for Min/Max by field names in `env.Knob`).
- Proposed meaning (U, design): 0 `scoreOf`; 1 SoloLeveling-weights score (today's path); 2 derived score (skills, rates, mana and margin), with the weights score still computed and logged next to it. Smallest code change: `gearScoreOn()` stays `> 0`; add `gearScoreDerived()` = `GearScore >= 2`; branch inside `rescoreGear` at the two `w.Score` calls (`gearscore.go:225,243` region). Widen `Max` to 2 and rewrite the Desc.
- Does widening Max move `release/gates.json` `config_hash`? V: no. `release/gates.json:3` has `config_hash 91c76e41246d`; running `nice -n 19 go run ./cmd/effcfg --app` here (read-only, no edit) prints `91c76e41246d`, equal. The hashed knob record is `KnobValue{Value, Source}` only (`internal/effcfg/effcfg.go:65-68`): the hash is over knob values and their layer, not over Min, Max or Desc (`grep Max|Desc|Min` in effcfg.go finds nothing). A change of Max or Desc with Default 0 therefore leaves the hash equal (V by reading the struct; U: I did not run it on a scratch change, as the brief says prefer reading). It would move if (a) the default changes, (b) a new knob row is added (each knob appears as a dump entry; `config-scope-2026-12-10.md` section 1.3 and its knob-deletion note state a deleted knob changes the hash, so an added one does too, S), or (c) an automation row sets the knob. So for step two: reuse the knob, do not add a logging knob, and the card's "CFG-likely" caution does not apply to a Max widening alone. `docs/knobs.md` is generated and a test (`tools/knobdump`) fails on drift: regenerate it in the same commit.
- Which code path reads the value at run level: the scenario layer reads `KnobGearScore` as a bool (`internal/scenario/runlabel.go:28,38,167`, `predict.go:42`, `cmd/d2scenario/run.go:1518` via `KnobOn(knobs, ..., false)`), which counts 2 as on. The earned-hero label requires it on (`runlabel.go:167-168`), so a gsarm row with `gearScore 2` stays labelable. But the record field `gear_score` is a bool (`runlabel.go:38`): it cannot tell arm A (1) from arm C (2). Step two should carry the value (a number or a mode string) in the run record, or the arm cannot be told apart from the log alone (U: the lab card owns `levelfresh.json`, a commons path).

## 6. What the gsarm arm needs

Arm design from the card (V `task-75505` description): a third arm next to `level.fresh-andariel-a` and `-b`, same seeds, derived score on, zero writes after the start, two classes at least. Comparison readings: G1 reading, deaths, game minutes to the same level, equip swaps per hour, errors where arm B scored, agreement.

Needs from the bot (step two, code):

1. Row: `leveler.gearScore 2` (and `resource.gearDecisions 1`, per `runlabel.go:167`) in `tools/provingground/scenarios/levelfresh.json`, two classes. Lab lane owns it.
2. A log line per gear decision with both scores, since nothing logs them today: V `rescoreGear` writes no log; `shop.go:191` logs only the chosen item and its score (`l.logf("buying", ...)`), `equip.go:234` logs the swap only. Proposed (U, design): one `l.logf("gearscore", "slot", name, "item", id, "weights", w, "derived", d, "margin", m, "replaced_weights", .., "replaced_derived", ..)` per scored candidate when the derived path is on, or one line per decision (the swap or buy chosen) plus the loser. Cheapest: log at rescoreGear for every candidate (a few per equip pass), and a summary of rejected-by-derived but accepted-by-weights. The same line gives the agreement count and swaps per hour without a new tool.
3. Agreement is a corpus measure, not a run measure: the corpus test reports it (`internal/gearscore/corpus_test.go:160`, "reported, not enforced"); for the arm, the equivalent live reading is the share of decisions where derived and weights pick the same item (from the line in 2).
4. Writes after start: nothing in the derived path writes memory (read-only inputs); the arm's gate is the runner's standing rule.

## 7. Open questions for the coordinator

- Regeneration and mana potion restore data: no source on main (section 2.3); decomp or probe card, or a flagged constant table.
- Reference pack for the margin (which zone or boss), and the window, kills and potion numbers of the mana plan: judgment, one data table.
- A hero-lane card for the combined scorer and the margin consumer (section 4).
- `gear_score` as a bool in the run record versus a number (section 5).
