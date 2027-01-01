# Legit-constrained test heroes: plan and spec (2026-11-28)

> status: proposal, owner answers recorded 2026-11-28 (card specfix) (card herogen, TASK-1152, owner request 2026-11-28). Nothing here is built; no game, no lab slot and no sandbox was touched. Consumer cards: the six proposed in section 7. Current process doc for test heroes stays docs/process/test-heroes.md.

Tags: V = read in the repo or run today (how is named), S = another doc or common game knowledge, not checked by us, U = unverified. Opinion is marked (opinion).

Inputs read (V): docs/research/d2-tooling-landscape-2026-11-28.md (branch `agent/d2tools`), docs/probes/hero-kit-plan-2026-11-28.md, docs/process/test-heroes.md, data/heroes/*.json, tools/hero-kit/herokit.py, docs/probes/clone-sandbox-2026-11-28.md, docs/probes/test-characters.md, docs/process/gamecode-guard.md, internal/savesafe, internal/cheat/d2s, internal/saves, internal/data, internal/skilltree, internal/points, internal/scenario/hero, internal/plandata/build-sorceress_normal30.json, docs/plan/data/quest-points.json, docs/cheats.md (lab verbs), docs/process/proving-ground.md (pre block, earned saves). No decompiled-code repository was opened (owner answer 7 below now allows read-only reference use, see 6).

## Owner answers 2026-11-28

| # | question | answer | effect on this spec |
|---|---|---|---|
| 1 | sub-tag `CHEATED constrained` and rule E6 | YES. Only played, lab-played or CHEATED-constrained heroes run in long-lived sandboxes (never plain created ones). Constrained proves mechanics only, never behaviour | section 11, test-heroes.md E6 |
| 2 | item from the vault or an item verb | leaves a hero `played` | item audit must allow vault-recalled and verb-made items; they are not findings |
| 3 | real game.exe zero-write saves in a corpus | YES, lab-only reference corpus, kept out of the repo and out of public CI | tier T3 of section 5 |
| 4 | d2d and game.exe disagree | the ORIGINAL GAME wins; log it as a fork issue | triage 2.5(c) |
| 5 | fork source plus own summary for a quest-reward constant | enough for V; a real save later upgrades it to verified-by-save | card 1 evidence rule |
| 6 | hardcore, classic, ladder | HARDCORE is earmarked for much later, not out of scope; NON-EXPANSION (classic) and LADDER are ALWAYS out of scope unless the owner says otherwise | H2, risk table |
| 7 | decompiled-code repositories (redivivus, d2-114d-codex) | READ-ONLY REFERENCE: read to confirm how things should work, never copy code or data into the repo; redivivus is a recreation, not the original, so anything from it is a hint tagged U unless a second source agrees | section 5.7, 9.8, gamecode-guard.md |

## 0. Verdict in eight lines

1. Build a RULES ENGINE, not a save writer. `internal/legit` audits a hero and computes budgets; generation is a constrained PLAN of lab verbs that the game itself executes and saves. Do not synthesise `.d2s` bytes (section 9).
2. Phase 1 is small: header, experience, stat and skill budgets, per-skill rules, gold caps, quest and act consistency. About 400 lines of Go and two cards. It needs no item parser.
3. Phase 1 closes ZERO ledger rows by itself. It makes the evidence of K1 defensible (an automatic E5 check), keeps K2 from being IMPOSSIBLE, and gives the lab a fork-fidelity oracle. The ledger's bottleneck is still code and scenarios (hero-kit plan finding 4), not heroes.
4. The repo cannot parse items in a save today: `internal/cheat/d2s` keeps the item section as raw bytes (V `ItemSection()`). Every item rule waits for an item reader (card 5, size L) or uses the live inventory read.
5. Quest rewards and gold caps are NOT in any table we extract (V: no reward column in internal/data; the numbers live hand-written in two JSON files that disagree, section 10). They need their own verification step.
6. "Legit" has to be judged against game.exe rules, but every sandbox save is written by d2d. A played hero that fails the audit is one of three things (wrong record, wrong rule, fork deviation), not always the first. Rule E5 needs that triage (section 2.5).
7. A constrained-created hero stays CHEATED and mechanics only. The generator never upgrades an evidence class (owner point g).
8. Lab-played remains the only route to combat evidence beyond Act 1. It needs scenario rows for Sorceress and Paladin and the `pre.from_save` wiring, and the bot does not yet clear Act 1 reliably in the lab. No generator fixes that.

## 1. Problem and what "legit" means

Problem (owner points a to g): past Act 1 a hero's gear, spec and history decide combat. A hero made by setup writes can hold a state no player could reach (too many points, a skill without its prerequisite, gear above its level, an Act 2 item with Act 1 quests open). Such a hero tells nothing about a real run and can mislead even a mechanics test (a rule fires on a state that never occurs). We want created heroes that are at least POSSIBLE, built reproducibly, and played heroes that are PROVEN free of impossible state.

Definition. A hero state is **legit** when every rule of the catalogue below that could run returned no finding of severity `impossible`. It is a statement about the END STATE only. It says nothing about history (kills, drops, deaths), which is why it never changes the evidence class.

Severities:

| severity | meaning | effect |
|---|---|---|
| `impossible` | no sequence of play reaches this state; only rules with status V may emit it | created: refuse the plan, or tag IMPOSSIBLE; played: triage (2.5) |
| `implausible` | reachable but outside what a player or the bot does (level band for the act, resist far under the SME floor) | warning in the record; a combat row may not cite the hero without saying so |
| `unchecked` | the rule could not run (items not read, table missing, rule status U and it failed) | listed; never silently dropped; never counted as a pass |
| `info` | a fact for the record (unspent points, unread Book of Skill) | none |

Rule status: every rule carries V, S or U in the registry (code, tested). A rule with status S or U that fails emits `unchecked` with the text "failed, rule unverified", never `impossible`. A rule is promoted to V only by the method named in its row.

### 1.1 Rule catalogue

Sources: `charstats`, `skills`, `experience`, `difficultylevels`, `hireling`, `armor/weapons/misc`, `itemtypes`, `inventory`, `belts`, `levels`, `magicprefix/suffix`, `uniqueitems`, `setitems` are tables extracted at runtime by `internal/data` (V: column lists in skills.go, items.go, monlevel.go, extra.go). "save" = fields `internal/cheat/d2s` already decodes (V: stats 0 to 15, 30 skill bytes, 48 quest words and waypoint masks per difficulty, class, level, status, progression). "const" = a number that is in no table and must be verified on its own.

Phase 1 rules (no item reader needed):

| id | rule | source | computed as | status | unit-test oracle |
|---|---|---|---|---|---|
| H1 | file is a valid save | `savesafe.Valid` | precondition; not a legit rule | V | existing savesafe tests |
| H2 | class 0 to 6; expansion, softcore, non-ladder; else `unsupported` (never judged by softcore expansion rules; hardcore is earmarked for much later, classic and ladder are always out of scope unless the owner says otherwise) | save status byte | flag test | V layout (docs/saves.md) | fresh save passes; hardcore flag gives `unsupported` (hardcore is earmarked for much later; classic and ladder stay out of scope) |
| H3 | header level equals stat 12 | save | equality | S | mutation: change one, caught |
| H4 | experience fits the level | `experience` class column | `ToReach(L) <= exp < ToReach(L+1)` (`data.Experience`) | table V, rule S | L 1 exp 0; the clvl 19 clone; mutation exp+1 level |
| P1 | stat budget | `charstats` str, dex, int, vit, `StatPerLevel`; const: Lam Esen +5 per difficulty | `sum(4 stats) + unspent(stat 4) == sum(base) + StatPerLevel*(L-1) + 5*lamEsenGranted`; `>` is impossible, `<` is `unchecked` (points lost cannot happen either, but the quest bit is U) | table V, const S | Sorceress and Paladin L 1 (base totals 80 and 85 per data/heroes/rules.json, S), plan table at clvl 24 spends 115 (V counted today) |
| P2 | no stat under the class base | `charstats` | per stat `>=` | V table, S rule (respec restores base) | mutation: strength base-1 |
| P3 | skill budget | const: 1 per level, Den +1, Radament +1, Izual +2, each per difficulty | `sum(30 skill bytes) + unspent(stat 5) <= (L-1) + grantedMax`; equality is a second check at `unchecked` until the reward bits are V; an unread Book of Skill explains a shortfall of 1 | const S | fresh save 0; plan table at clvl 24 spends 24 with Den done (V counted); mutation +1 point |
| P4 | per skill: belongs to the class, `0 <= base <= maxlvl`, `reqlevel <= L` when base >= 1, each `reqskill1..3` has base >= 1 | `skills` charclass, maxlvl, reqlevel, reqskill | the three tests of `skilltree.CanAdd` on the end state | V (CanAdd comment: same tests as the fork's can_learn) | Sorceress Teleport without Telekinesis; Paladin with a Sorceress skill; level 21 skill |
| P5 | NOT a rule: "skill level n needs clvl reqlevel+n-1" | - | - | V that neither d2d nor game.exe enforces it (TASK-673 result, TASK-1055 retired the knob) | a hero with 10 banked points in a fresh level 30 skill passes |
| P6 | base life, mana, stamina match class, level and stats | `charstats` hpadd, LifePerLevel, LifePerVitality, ManaPerLevel, ManaPerMagic, stamina columns (quarter points); const: Golden Bird +20 life per difficulty | formula over level, vitality, energy; saved values carry 8 fraction bits | U (what the saved max value includes is not checked) | promoted by the corpus: all fresh saves and the clone's backup series must fit |
| G1 | purse and stash caps | const: 10,000 per level purse; stash 2,500,000 | stat 14 and 15 `<=` cap | S (data/heroes/rules.json says S) | lab: set over the cap with a DIAGNOSIS write on a lab slot and read the clamp |
| Q1 | act and difficulty access is monotone | save difficulty bytes, quest words, progression byte | active act <= highest act whose predecessor's "complete" word is set; difficulty d needs the last quest of d-1 | words 1, 2, 3, 4, 10, 20, 25, 37, 40 V, the rest S, intro and "act complete" words U (progress.go) | fresh save; clone (Act 1); mutation: active act 2 with Andariel open |
| Q2 | no active waypoint in an act not reached | save waypoint masks | bit order of `waypointTable` | bit 0 V, order S | mutation: set a Kurast bit on an Act 1 hero |
| Q3 | Rite of Passage done needs clvl 20, 40, 60 by difficulty | const | compare | S | NM-gate template at clvl 19 refused |
| Q4 | level band for act and difficulty | data/heroes/rules.json guard values | band test, severity `implausible` only | U (a guard, not a game rule) | replace the guards by bands observed on played and lab-played saves when they exist |
| M1 | merc type exists for the act and difficulty of hire; merc level <= hero level; aura as `Hireling.Aura` | `hireling`; save merc fields (not decoded yet: `internal/cheat/d2s` has no accessor, V) | lookup | table V, save offsets S | Act 2 merc on a hero that never reached Act 2 |
| R1 | NOT a legitimacy rule: resist penalty by difficulty | `difficultylevels` ResistPenalty (V loaded) | Budget reports `gear resist + 10 per Anya scroll + penalty`; compared with docs/sme/resist-floors.json it yields `implausible`, never `impossible` | table V; classic penalty U | Nightmare template with 0 gear resist warns |

Item rules (need item facts; Phase 1b reads them from the live inventory read, Phase 2 from the save):

| id | rule | source | status | note |
|---|---|---|---|---|
| I1 | worn item level requirement <= clvl | base `levelreq`; magic and rare: `data.MagicNameLevelReq`; unique and set rows; socketed gems, runes, jewels | S; `internal/itemreq` already judges live items (V package exists) | hard rule: a level never drops |
| I2 | strength and dexterity requirement | base `reqstr`, `reqdex`, ethereal and "requirements" modifiers | S | `impossible` only against base stats PLUS every bonus on worn items and charms; against base stats alone it is `implausible` (the game leaves a red, disabled item worn) |
| I3 | class restriction, body location, two-hand and shield conflict, one item per slot | `itemtypes` | S | |
| I4 | pack, stash, cube and belt geometry: no overlap, inside the grid; belt rows within the worn belt's `belts` row; only `autobelt` items in the belt | `inventory`, `belts`, `invwidth`, `invheight` | table V, rule S | owner's "belt and inventory consistency" |
| I5 | stack <= `maxstack`, durability <= max, sockets <= min(`gemsockets`, `itemtypes` MaxSock for the ilvl band) | bases, itemtypes | table V, rule S | the D2CE edit surface (tooling survey) |
| I6 | unique, set or runeword id exists and fits the base | `uniqueitems`, `setitems`, `runes` | S | |
| I7 (Phase 2) | item level ceiling: ilvl <= max(highest monster level of the areas reached + 3, clvl + 5 for shop stock, the cube and quest reward formulas) | `levels` per-difficulty monster level, const formulas | U | a CEILING only; see 4 |
| I8 (Phase 2) | affix level window: each affix `level` <= the affix level that ilvl and the base's quality level allow | `magicprefix/suffix`, base `level` | U (formula from memory) | |
| I9 (Phase 2) | quest items against quest state (the cube needs Act 2 reached, and so on) | quest words, item codes | S | small fixed list |

### 1.2 What "verify against our tables" can and cannot do

- Can: class bases, StatPerLevel, experience thresholds, skill maxlvl, reqlevel and prerequisites, base item requirements, grid sizes, hireling rows, resist penalty. All V available at runtime.
- Cannot: the quest rewards (Den, Radament, Lam Esen, Izual, Golden Bird, Anya), the gold caps, the Ancients level gate and the life formula's fixed parts. They are in game logic, not in a table (V for our extraction: `grep -il quest internal/data/*.go` finds only monsters, levels, items and price). Verification route, in order of strength: (a) a genuine real-game save that shows the reward (strongest), (b) a zero-write lab-played save on d2d, (c) the fork's own quest source read with an original summary (V "from the fork source", as TASK-673 did). Until then they stay S and their rules cannot emit `impossible`.

## 2. Architecture

### 2.1 Package and API

`internal/legit` (new, standard library only). It imports `internal/cheat/d2s`, `internal/data` and `internal/skilltree`; nothing in the save path imports it.

```go
type Severity int // Info, Unchecked, Implausible, Impossible
type Finding struct {
    Rule     string   // "P3"
    Severity Severity
    Status   string   // V, S or U: the rule's own status
    Msg      string   // names the class, skill, table and both numbers
    Source   string   // "skills.reqlevel", "const quest-rewards"
}
type Hero struct { // decoded state; Items == nil means "not read"
    Class string; Level int; Exp uint32
    Stats [4]int; UnspentStat, UnspentSkill int
    Skills map[int]int            // skills.txt id -> base points
    Quests [3][48]uint16; Waypoints [3]uint64; Active [3]byte; Progression byte
    Gold, StashGold int; Flags byte
    Merc *Merc; Items []Item
}
type Tables interface{ ... }      // the narrow part of data.DB; tests build it by hand (as points.Tables does)

func FromSave(b []byte) (Hero, error)                 // header, stats, skills, quests, waypoints; items when the reader exists
func FromSnapshot(spec, gear json.RawMessage) (Hero, error) // the template's spec_snapshot and gear_snapshot
func Budget(t Tables, in BudgetIn) (Allowance, error) // class, level, quest rewards taken per difficulty, difficulty
func Validate(t Tables, h Hero, o Options) Report     // every rule; Report lists findings and the rules that ran
func Plan(t Tables, tpl Template) (BuildPlan, error)  // the constrained recipe; refuses a template over its Budget
func Fingerprint(h Hero) string                       // canonical state hash, section 8
const RulesVersion = 1                                // bumped when any rule or its status changes
```

`Allowance`: stat points, skill points, purse cap, stash cap, the highest act and difficulty the quest set opens, the merc rows that can be hired, the resist penalty, and per skill the largest legal base level. An unknown class or table returns an error that names it (build flexibility rule: no silent Sorceress).

Not `Generate(template) -> save bytes`. `Plan` returns ordered steps, each one typed: `write` (a ledgered lab verb: level, quest record, gold), `command` (a player command the game itself validates: `cmd stat`, `cmd skillpt`, buying from a vendor), `check` (a read-back). `internal/scenario/hero` already resolves a declaration into such verbs with `Write` true or false (V hero.go); `Plan` wraps it, it does not replace it.

### 2.2 Tool

`cmd/d2legit`: `audit <file.d2s | --snapshot kit.json> [--json]`, `budget --class C --level N --quests ... --difficulty D`, `plan <kit.json>`, `fingerprint <file.d2s>`. Exit 0 clean, 1 findings of `impossible`, 2 usage, 3 tables missing. Tables come from the cache of the SAME install and overlay as the instance (`data.Stamp`, V extract.go: the stamp carries the overlay hash, so a d.idle overlay cache and a vanilla cache never mix). A hero is audited with the tables its game ran with; the report prints the stamp.

### 2.3 Hooks

- `tools/hero-kit/herokit.py validate`: calls `d2legit audit --snapshot` and `d2legit budget` when the binary and a table cache are present; without them it falls back to today's `plausibility()` and prints `legit: unchecked (no tables)`. The game numbers leave `data/heroes/rules.json` once the Go path is the default; the file keeps only the tool's own guards (`sandbox_cap`, the level bands).
- `herokit.py build` (clone) and the printed lab-played and created steps: `d2legit audit` on the staged save before `new.sh --seed-save`; the instance record gains `legit: {rules_version, table_stamp, report_sha256, fingerprint, impossible: N, unchecked: N}`.
- `d2bot ops save check --legit`: prints the audit AFTER the validity line. Separate layer: `savesafe.Valid`, `Save`, `Repair` and the backup guard never call `legit` and never change. A save that fails the audit is still backed up, repaired and loaded; legitimacy is about evidence, validity is about corruption, and a false positive must never cost a hero.
- Proving Ground: the runner calls `Plan` for a `pre` block (constrain) and `Validate` on an exported earned save (audit). Owner of that wiring: the Proving Ground card, not this one.

### 2.4 The three provenance classes

| class | mode | what legit does | failure means |
|---|---|---|---|
| played-clone | AUDIT the backup set before seeding | zero `impossible` required; report stored in the instance record | triage 2.5 |
| lab-played | AUDIT the earned save at export, beside `writes after start: 0` | same; doubles as a fork-fidelity check on a zero-write run | triage 2.5; the run is not EARNED until resolved |
| created | CONSTRAIN: `Plan` refuses an over-budget template before any write; AUDIT the saved result | clean audit gives the tag `CHEATED constrained`; findings give `CHEATED IMPOSSIBLE` | fix the template |

### 2.5 Evidence rules

E1 to E4 stay as they are. Two changes are proposed (text for the owner in section 11):

- E5 today: "a played hero that fails the plausibility check is an error: the record is wrong". That is one of three causes. Proposed: a played or lab-played hero with an `impossible` finding is HELD (cited by no row) until the finding is filed as (a) record wrong (a write happened), (b) rule wrong (fix the rule, add the save to the corpus) or (c) fork deviation (d2d let something happen that game.exe refuses; file it against the fork, and the hero is mechanics only for the affected dimension).
- E6 new: only a `CHEATED constrained` hero may be seeded into a long-running sandbox. An IMPOSSIBLE hero stays in lab drills.

What does not change: constrained is still CHEATED. It proves mechanics, never behaviour, balance, pace, parity or tuning.

## 3. Generation modes

| mode | what it is | cost | right when | wrong when |
|---|---|---|---|---|
| clone | byte copy of a valid backup set plus bot state | 10 min once the tool exists (V pal19 ran clean) | the state exists on a played hero | the state exists nowhere; "more samples" (E2) |
| fresh | `new.sh`, level 1, zero writes | 10 min | class coverage, low-level rows | anything past the hero's pace |
| lab-played | zero-write Proving Ground run, earned save exported | about 8 h wall per attempt (S test-heroes.md), not available today | combat evidence beyond Act 1 | a mechanics row that a 15 min drill closes |
| constrained-created | `Plan` on a lab slot, saved, copied in | 2 to 3 h first time (S hero-kit plan) | a mechanics slice that needs a later-act state, a gear or stat slice | any behaviour or combat claim |
| harness-prepared | the A/B harness's own clvl 12 heroes | exists | relative A/B only (the documented exception) | anything else; it should adopt `Plan` so its heroes are constrained |

Decision table by ledger row type:

| row needs | mode | may close? |
|---|---|---|
| mechanics, Act 1 state | existing sandbox or a lab scenario; no generation | yes |
| mechanics, later-act item or quest state (`bot.cubeJobs`) | lab scenario first; constrained-created when the criteria say "live" | yes (mechanics) |
| behaviour, not combat (town, UI, economy, quests) | played, played-clone | yes |
| combat behaviour, Act 1 | played, played-clone, fresh | yes |
| combat behaviour beyond Act 1 (`combat.missileDodge`) | lab-played with a spec that matches the plan (E4) | yes; constrained-created only unblocks |
| relative A/B (`bot.zoneModel`) | harness-prepared, constrained | by the harness rule only |
| difficulty gate (`bot.diffReadyV2`) | constrained-created up to the boss, the kill played | no, unblocks the mechanics half |
| class coverage (`combat.minionRead` Druid) | fresh | yes, in time |
| parity or fidelity with game.exe | fresh or played, zero writes | yes |

Lab-played rows to add (V gap: test-heroes.md section 3 lists eleven zero-write rows, none for Sorceress or Paladin): `sorceress.level-1-30`, `paladin.level-1-30`, `sorceress.earned-act2`, `paladin.earned-act2`, plus the `pre.from_save` wiring that proving-ground.md lists as not wired. These belong to the Proving Ground owner.

The constrained-created recipe (opinion, the main design choice): write as little as possible and let the game do the rest.

1. writes: level and its experience, the quest records the act needs, waypoints, gold, quest items that cannot be bought (the cube), a merc hire.
2. commands: stat and skill points in plan-table order through `cmd stat` and `cmd skillpt` (the game refuses an illegal spend; `Plan` has already replayed the table with `skilltree.CanAdd` at each level, so order legality is checked where it can be: on the plan, since a respec makes order unrecoverable from a save).
3. gear: BOUGHT from the real vendors with the written gold by the bot's own town logic, not given. Shop stock is the one gear tier a table-backed rule can call obtainable at that act and level; K2 already names shop gear as its tier.
4. `SaveExit`, `ops save check`, `d2legit audit`, fingerprint, copy in.

## 4. Item legitimacy: scope

No 1.14d legitimacy validator exists to lean on (S tooling survey; a negative search, not proof), and "could this exact item have dropped" needs the treasure class walk, the quality cascade and the affix pools.

- Phase 1 (build): no items in the save audit. Budgets and state rules only.
- Phase 1b (build when a consumer needs it): I1 and I3 on the LIVE inventory read after the hero starts (`gear_snapshot` capture of test-heroes.md step 6, shape U), through `FromSnapshot`. No new parser.
- Phase 2 (build only for a named row): a read-only item reader for the version 96 item section in `internal/cheat/d2s`, then I1 to I6 and I9 from the file; I7 and I8 as CEILINGS. A ceiling catches "ilvl 99 on an Act 1 hero" and "an affix the item level cannot roll". It does not prove an item legit, and the report must say `item check: ceilings only`.
- Phase 3 (optional, lab only): cross-parse. The same saves through our reader and an independent parser (nokka/d2s, MIT, run with `go run` outside this module; dschu012/d2s has no detected licence: call it, never vendor it), diff the fields. This is the `savexcheck` card of the tooling survey; it tests our READER, not legitimacy.

Not in any phase: the treasure class reachability proof, duplicate scanning, magic-find statistics, whole-inventory "wealth plausibility".

Settled (owner answer 2, 2026-11-28): the sandbox image carries item and vault verbs (V test-characters.md: "item and vault verbs, no lab verbs"; the vault spike created items at ilvl 30 that "are not play-obtainable"). An item recalled from the vault or made by an item verb leaves a hero `played`. So the item audit must not flag such items as findings: it either knows which items came back from the vault or the rule set allows them, and the report lists them as `info`.

## 5. Test strategy

1. Table-free unit tests (default, run everywhere): each rule against hand-built `Tables` with two classes (Sorceress and Paladin, per the build flexibility rule), one passing and one failing hero per rule. No game table in the repo.
2. Property tests on `Budget`: monotone in level; adding a taken quest reward never lowers an allowance; `Validate(hero built by spending exactly Budget)` is clean; one more point is caught; table-driven over all seven classes when a table cache is present, skipped with a message when not (the pattern main uses for `TestStarterWeapon`).
3. Golden corpus (lab only; no `.d2s` is tracked in this repo today, V `git ls-files`): tier T0 fresh level 1 saves of the seven classes; tier T1 the backup-set SERIES of the play sandboxes (up to 12 sets per hero, V hero-kit plan: the same hero at rising levels, which is what proves the budget equalities and promotes P6); tier T2 exported earned saves; tier T3 real game.exe saves with zero writes (owner answer 3: allowed, lab-only reference corpus, never in the repo or public CI). The repo holds a manifest only: sha256, class, level, source, expected verdict, table stamp. Every corpus save must audit clean or carry a filed triage.
4. Mutation suite (the validator's own gate): from each corpus save derive one mutant per rule with `internal/cheat/d2s` setters on a scratch copy (stat +1, skill +1, a skill without its prerequisite, a foreign-class skill, gold over the cap, a later-act waypoint, active act 2 with Act 1 open, level without experience). Every mutant must be caught by exactly its rule. A mutant that passes is a failed test. Mutants never leave the test's temp dir.
5. Known-bad regression: the recorded CHEATED/IMPOSSIBLE heroes of test-characters.md whose saves still exist, as expected-finding cases.
6. Cross-parse (Phase 3, lab only).
7. No game code and no decompiled source in the repo; rule comments cite tables, our own docs or "fork source, own summary". Decompiled-code repositories (redivivus, d2-114d-codex) may be read as reference only; anything taken from redivivus is a hint tagged U unless a second source agrees (docs/process/gamecode-guard.md).

## 6. Risks, unknowns, open questions

| risk | tag | handling |
|---|---|---|
| quest rewards, gold caps, Ancients gate are constants from memory | S | card 1 verifies them; until then they cannot emit `impossible` |
| d2d deviates from game.exe, so "played on d2d" can be illegit by game rules | U | triage 2.5(c); corpus tier T3; the original game wins, log a fork issue (owner answer 4) |
| d.idle overlay changes tables | V the stamp carries the overlay hash | audit with the instance's own cache; print the stamp |
| vault and item verbs in sandboxes | V | owner answer 2: such items leave a hero `played`; the item audit allows them |
| respec (once per difficulty from Akara after the Den, since 1.13: S; whether d2d implements it: U) | S/U | end-state rules only; order checked on the plan |
| 1.13 references against 1.14d | S: same file version 96; table values differ between patches | never take a number from a 1.13 tool; tables from our own install |
| hardcore | S | `unsupported` for now, not judged; earmarked for much later (owner answer 6) |
| classic (non-expansion), ladder | S | `unsupported`, always out of scope unless the owner says otherwise; classic differs in resist penalty, stash, merc gear, Act 5 |
| reward bits of the quest words | U (progress.go says U for the bit meaning) | budget uses `<=` with the largest plausible grant; equality stays `unchecked` |
| item reader bugs read as hero faults | - | Phase 3 cross-parse before any item rule becomes V |
| licences | V/S tooling survey | MIT parser run outside the module; unlicensed one called only; GPL editor: format notes only; decompiled repos (redivivus, d2-114d-codex) read-only reference, nothing copied, redivivus hints are U (owner answer 7) |
| scope creep into an item-economy simulator | - | section 9 |
| a clean audit read as "this hero is as good as played" | - | E1 unchanged; the tag keeps the word CHEATED |

Open questions for the owner: none. All seven were answered on 2026-11-28 (table `Owner answers 2026-11-28` near the top):

1. `CHEATED constrained` and rule E6: accepted.
2. Vault or item-verb items: the hero stays `played`.
3. Real game.exe zero-write saves: allowed in a lab-only corpus.
4. d2d versus game.exe: the original game wins, fork issue.
5. Fork source plus own summary marks a quest-reward constant V; a real save upgrades it to verified-by-save.
6. Hardcore earmarked for much later; classic and ladder always out of scope.
7. Decompiled-code repositories: read-only reference, never copied; redivivus hints stay U.

## 7. Milestones and cards

Sizes per docs/agents/rules-short.md (one card = one agent run of 60 to 90 minutes, about 400 lines of Go plus tests). Elapsed time is dominated by review and merge, not by the run.

| # | card | size | owner-independent? | what | depends |
|---|---|---|---|---|---|
| 1 | `legitfacts` | S, docs + offline | yes | settle the constants: quest rewards per difficulty, gold caps, Ancients gate, life and mana formula, reward bits. From the sandbox backup series (read only) and the fork source; fix the two JSON files that disagree (section 10) | none |
| 2 | `legitcore` | M | yes | `internal/legit`: Hero, FromSave, Budget, Validate with H2 to H4, P1 to P4, P6 (status U), G1, Q1 to Q4, the rule registry, table-free tests for two classes, property tests | none (1 only changes statuses) |
| 3 | `legitcli` | S | yes | `cmd/d2legit`, the herokit hook with fallback, `ops save check --legit`, the instance-record fields | 2 |
| 4 | `legitcorpus` | M, lab, read only | yes for T0 to T2 | harvest the corpus, the manifest, the mutation suite, promote rule statuses | 2; question 3 for T3 |
| 5 | `legitplan` | M | needs question 1 | `Plan`, template schema 2 (section 8), K2 re-expressed as a constrained template, shop gear by purchase, harness heroes through `Plan` | 2, 3 |
| 6 | `legititems` | L (two runs) | needs question 2 and a named consumer row | item reader, I1 to I6, I9, ceilings I7 and I8, cross-parse | 4 |
| - | `herorebuild` | S, lab | yes | the determinism experiment of section 8 | 5 |
| - | Proving Ground rows and `from_save` | theirs | - | the four rows of section 3 | - |

Realistic calendar (opinion): cards 1 to 3 in one day, card 4 the next, card 5 in the same week if the owner answers question 1; card 6 only on demand.

### Build first: cards 2 and 3 (with card 1 in parallel)

What they give, tied to the kits of the hero-kit plan:

- K1 (played clone, closes `bot.checkpointEnable` and `bot.portalGuard`, unblocks eight): an automatic, recorded audit of the backup set. No new row closes; the two closes and the later 24 h windows become harder to challenge.
- K2 (created Sorceress, closes `bot.cubeJobs`, unblocks three): the template is checked against a real budget before the 2 to 3 h build. K2's blockers stay the cube log line, the scenario and its two risk checks.
- K3 (NM gate): `Budget` answers what a Nightmare-eligible hero may hold (points per difficulty, Q3). Still do not build K3.
- The 16 "no help" rows: still no help.
- Outside the ledger: every lab-played export gets a fork-fidelity audit for free, and the harness's prepared heroes can be shown to be constrained.

## 8. Reproducibility spec

Template schema 2 adds to schema 1 (test-heroes.md section 4): `quests_taken` per difficulty (so budgets are computed, not guessed from the act), `writes` typed as write or command, `gear_source` (`shop`, `given`, `played`), and `legit_expect` (`clean`).

An instance record must carry:

| field | why |
|---|---|
| `template_sha256` (canonical JSON: sorted keys, no whitespace) | same input |
| `bot_commit`, `legit_rules_version` | generator version |
| `table_stamp` (`data.Stamp`: install identity, schema, overlay hash) | table version |
| `plan_table` id and file sha256 | the spec it spent by |
| `lab_build` (fork commit, which must be on the fork's private remote), sandbox image tag | the game that wrote the save |
| `seed`, clock mode | run inputs |
| `verbs_sha256` (the ordered verb lines) and the ledger file reference | what was written |
| `save_sha256` per file of the set | level L1 |
| `fingerprint` | level L2 |
| `legit` (report hash, counts) | the audit |
| source: backup `<unix>` (clone) or run id and manifest (lab-played) | provenance |

Two levels of equality:

- L1, byte equality: the sha256 of every file of the save set.
- L2, state equality: `Fingerprint` = sha256 over the canonical decoded state: class, level, experience, the four stats, unspent points, the 30 skill levels, quest words, waypoint masks, active act per difficulty, gold, merc type, and (when read) the sorted item list by code, quality, item level, location and affix ids. Excluded: the last-played time, the map seed, per-item ids and seeds, the checksum (S: these are the fields the format notes name as varying; U for our builds).

What a rebuild must prove:

| class | "rebuild" means | proof |
|---|---|---|
| played-clone | reseed from the SAME backup set | L1 against the recorded hashes (V today for pal19's source set) |
| lab-played | recopy the SAME export manifest | L1. A rerun of the scenario is a NEW hero with a new record unless card `herorebuild` shows runs are deterministic |
| created | rerun the template | L2 required: same fingerprint, same audit. L1 only if card `herorebuild` shows it: build one template twice on the lockstep clock with one seed and diff the bytes; if only the excluded fields differ, L1 is not achievable and L2 is the contract (U today) |

Snapshot semantics: the savesafe backup sets are the snapshots (test-heroes.md section 9). A flip window that may be replayed names the set `<unix>` it started from; "rebuild" reseeds that set, "regenerate" reruns the template and compares L2.

## 9. What not to build

1. A `.d2s` synthesiser or item writer. The game writes saves; we plan and audit. A hand-written item bitstream is the best way to make an impossible hero that passes its own author's validator.
2. A proof that an item could drop (treasure class walk, affix pools). Ceilings only, and only in Phase 2.
3. A per-level skill cap rule (P5): it is not a game rule.
4. A legitimacy "score", or any path by which a clean audit raises an evidence class.
5. Hard level bands per act. They are guards (`implausible`).
6. A duplicate-item scanner, a rename tool, a save editor UI.
7. Game numbers duplicated in Python. One Go engine; herokit calls it.
8. A port or vendored copy of any external parser; any copying of decompiled game code or data into the repo (reading the reference repositories is allowed, owner answer 7).
9. A legit check inside `savesafe`. Never in the load, backup or repair path.
10. K3, and any created hero for a row whose first blocker is code.

## 10. Corrections to the earlier docs

1. **high**, tooling survey, proposed card `legitrules`: it puts the validator "in `internal/savesafe`". That would couple legitimacy to load-time validity. It belongs in its own package (2.1, 2.3).
2. **high**, tooling survey section 1: "our own `internal/data` has the quest table". It does not (V grep); quest words are a hand table in internal/saves/progress.go and the rewards are constants in two JSON files. Also "we already have `internal/savesafe` and must compare": savesafe checks length, signature, size and checksum only; the parser is `internal/cheat/d2s` and it does not parse items, so for items there is nothing to compare yet.
3. **high**, docs/plan/data/quest-points.json against data/heroes/rules.json: the first marks Den of Evil, Lam Esen and Golden Bird as `difficulty: normal`, the second says "quest rewards per difficulty". Game knowledge says per difficulty for all (S). One of the two files is wrong; card 1 settles it.
4. **high**, `herokit.py plausibility()`: quest points are counted by "acts before the current act" and one difficulty only (its own comment says the difficulty multiplier is not modelled). A hero that finished Radament while still in Act 2, or any Nightmare hero, gets a budget that is too small and would be tagged IMPOSSIBLE (created) or raise an E5 error (played) while being legit. Count rewards by quest taken, per difficulty (schema 2 `quests_taken`).
5. **medium**, data/heroes/k2-act2-sorc.json `skill_order`: the prose lists "Charged Bolt x8", which sums to 25 points; a clvl 24 hero with the Den done has 24. The plan table itself spends Charged Bolt x7 and 24 points (V counted from build-sorceress_normal30.json today). The prose is off by one; the template's `spec_snapshot: from plan` is right.
6. **medium**, test-heroes.md rule E5 ("the record is wrong"): one of three causes (2.5).
7. **medium**, test-heroes.md section 6 "no worn item above the hero's level": it compares the `req_level` the template's own snapshot declares, not a table value, and `rules.json` copies the class base stats that `charstats` provides at runtime. Both go away with card 3.
8. **low**, clone state set: the hero-kit plan (5.1) says copy the vault and currency and leave out deaths and the survival ledger; pal19 did the reverse; test-heroes.md section 4 states the current rule (no vault, no currency, no deaths, no ledger). Three docs, three sets: test-heroes.md wins, and the pal19 record already says what it copied.
9. **low**, hero-kit plan and test-heroes.md: "the sandbox image has no lab verbs, so `writes after start: 0` holds by construction". True for lab verbs; the image does carry item and vault verbs (V test-characters.md). Settled by owner answer 2: items from those verbs leave a hero `played`; the claim about items still needs the item rule in test-heroes.md.
10. **low**, the brief for this card named branches `agent/herokit`, `agent/herotpl` and `agent/pal19`; their docs are on main today (V), only the tooling survey is still branch-only. The owner's list "skill level requirements" should be read as P4 (required level for the first point), not as a per-level cap (P5).

11. **medium**, tooling survey and the first draft of this spec: "no reading of decompiled-code repositories" and "hardcore, classic, ladder out of scope". Superseded by owner answers 6 and 7 (2026-11-28): reading is allowed as reference only, hardcore is earmarked for later, classic and ladder stay out.

## 11. Proposed decision text (for the owner or the coordinator; not written to docs/decisions.md or an ADR by this card)

> Test heroes, legitimacy layer (proposed 2026-11-28). A hero's END STATE is audited by `internal/legit` against rules built from our extracted tables plus verified constants. Played-clone and lab-played heroes must audit with zero `impossible` findings; a finding holds the hero until it is filed as record wrong, rule wrong or fork deviation (game.exe is the reference). Created heroes are built from a plan that the engine constrains; a clean audit gives the tag `CHEATED constrained`; only played, lab-played or CHEATED-constrained heroes run in long-lived sandboxes (rule E6, never plain created ones), and constrained still proves mechanics only. An item recalled from the vault or made by an item verb leaves a hero `played`. When d2d and game.exe disagree, the original game wins and the case is a fork issue; fork source plus our own summary marks a quest-reward constant V, a real save later upgrades it to verified-by-save. Real game.exe zero-write saves may form a lab-only corpus outside the repo and public CI. Scope: expansion softcore non-ladder now, hardcore much later, classic and ladder always out unless the owner says otherwise. Decompiled-code repositories are read-only reference, nothing copied, redivivus hints are U unless a second source agrees. A clean audit never changes the evidence class: created heroes prove mechanics only. Legitimacy is separate from save validity and never runs in the load, backup or repair path. Saves are written by the game, never synthesised.

## 12. Dead ends and limits of this review

- Not run: no audit, no lab slot, no corpus harvest; every estimate is an estimate.
- Not read: the fork source (quest rewards, respec, gold caps), docs/saves.md beyond what progress.go cites, the Proving Ground runner code, `internal/itemreq` and `internal/gear` in detail, most of docs/sme.
- From memory and tagged S or U: every quest reward, both gold caps, the Ancients level gate, the respec patch level, the item-level and affix-level formulas, the list of save fields that vary between runs.
