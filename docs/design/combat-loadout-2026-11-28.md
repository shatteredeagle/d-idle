# Player-built combat loadout: design spec

> status: DESIGN for the owner (card loadoutspec, TASK-1170, 2026-11-28; docs only, no Go, no game was started). Nothing here is built. Source of the direction: the user's decisions of 2026-11-28 (about 18:50 to 19:05 EST), quoted in section 1. Builds on [ADR 0020](../adr/0020-proving-ground-and-stat-skill-agency.md) (path D), [ADR 0026](../adr/0026-combat-engine-capability-table-and-grammar.md) (capability table, delivery grammar), [docs/agency.md](../agency.md), the combat engine design ([combat-engine.md](fable-review-2026-11-21/combat-engine.md), [appendix B](fable-review-2026-11-21/combat-engine-b-grammar.md)) and the loot rules model ([docs/lootrules.md](../lootrules.md)).
>
> Tags: **V** read in this tree at `1946d9d8c` or computed from its data files by me (the file is named; "V read" means the code or data says so, NOT that it was seen in a game); **S** read in another doc of this repo or on the web (named); **U** unverified: judgment, memory or a placeholder. Every price and every threshold in this doc is a placeholder tagged U.

## Amendment 2026-11-29 (user decision: no automatic skill skipping)

The user dropped the expectation breaker on 2026-11-29 (card breakerdrop): the canary's mode-1 log showed `delivery expect demoted skill=Zeal reason=mana` repeatedly, a mana shortfall read as a broken skill, so mode 2 would have switched off the Paladin's proven main attack (and own and Auto lists already ran it). Q6 below, the `demoted` row state and reason code (4.2), the breaker rail (section 7), the breaker leash of 8.4 and the breaker mitigations in section 10 are void. Instead skills are proven per class and build (the "proven completely" rows below) and a skill known broken on the d2d build or one the bot cannot cast is BLOCKED in the capability table (card blockedtier; the editor says "not supported yet"). The cast recorder stays as always-on diagnostics with a classified reason (docs/loadout.md).

## Amendment 2026-11-28 (user decisions)

Source: the user's popup answers of 2026-11-28, about 18:35 to 21:35 EST (S; the owner's decision log, not in this repo). They win over any line of this spec they touch; touched lines carry `(amended: see the amendment)`. The design itself (sections 3 to 8) is unchanged.

**Decisions**

| # | decision | effect |
|---|---|---|
| Q1 | **O3.** A play moment reveals a condition word in the picker (one-line meaning and price); gold teaches it; the first word is free at its reveal | section 6.4 stands as written |
| Q2 | **Yes.** Stash gold may pay for words. ADR 0029 widens to "player-paid management costs" (the gold respec needs the same), same guard rails, the bot's reserve protected first | the ADR edit is its own card with `allow-adr` (card A0 below); this spec edits no ADR. The bot's wealth band must account for the bot reserve |
| Q3 | **Middle option.** The word REVEAL is per HERO (this hero saw the moment); the PURCHASE is per ACCOUNT (pay once; any hero that has revealed the word can use it) | replaces "the account owns the word" of 6.4: a purchased word is usable only on heroes that have revealed it |
| Q6 | **Agreed.** The expectation breaker (`combat.deliveryExpect` mode 2) is on for OWN or AUTO loadouts only at first; all heroes after a week of sandbox logs without a false demotion. A demoted skill shows the player a plain note | L2 as written; the plain note is part of L5 (a row state: "this skill did not do what was expected and was set aside for now") |
| v1 | **Option A first**: ordered skill list plus delivery-type default tactics; conditions as words later. Every class ships a greyed-out example build in the same editor with a cue that parts unlock | as written (section 5.3) |
| demo | **DEMO BUILD PRIORITY.** ONE full build is proven completely first: the **Paladin** (Zeal, Might, Holy Fire and the rest of the shipped Paladin example), then the **Sorceress** for the delivery types the Paladin cannot prove (projectile, nova, ground) | v1 is the Paladin demo build; the four-class slice becomes later waves (cards and slice below) |

**"Proven completely"** (the exit test of the demo build, and of every later build):

1. every skill of the build has a passing scenario on a played or clean-created hero with zero setup writes after the run starts (`writes after start: 0`; a CHEATED hero proves mechanics only, never this);
2. every delivery tuple the build uses is proven in the lab (Tier P row, green, no quirk flag);
3. the editor drives the build end to end (add, remove, reorder, make mine, preview, save, the hero then plays it: scripted API calls plus headless-browser clicks);
4. the proof lands as promotion rows in the proof file (`data/capabilities/proven.json`, `skill` and `tuple` rows of 8.4) so those skills become `supported`.

Until all four hold, the build is not shown as proven anywhere and the other classes stay behind the engineering ceiling.

**Still open** (recommended defaults unchanged): Q4 slot cap 16, Q5 tab visibility, Q7 which Sorceress example, Q8 Necromancer, Druid and Assassin line, Q9 life-price rail, Q10 example update behaviour, Q11 advisor notes. Section 12 shows each answer state.

**Card order after the amendment** (details in section 9): wave 1 is the Paladin demo build: P0 proof harness and zero-write hero, L1, L0 rows the Paladin needs, L2, P1 Paladin scenarios, L4, L5, P2 promotion rows. Wave 2 is the Sorceress delivery types (P3), then L3, L8, L6, L7 and the other classes, then the words (B1 to B3, after A0).

## 0. Answer in twelve lines

1. A **loadout** is the player's ordered list of skill slots. The hero reads it top to bottom every moment and the first slot that has something to do acts. That is the whole rule a player has to learn.
2. The type the Fighter already reads is an ordered slot list: `delivery.Rotation` (V `internal/delivery/rotation.go`, read at `internal/combat/fighter.go:761`, `:1006` and `aura.go:91`). Today only the profile adapter writes it. The loadout is a second writer of the same type, so the executor change is small: one seam, not a new engine.
3. The file is `didle.loadout/1`, one per hero, names only (no ids). It either FOLLOWS a preset (the class example, another shipped build, or Auto) or holds the player's own slots. One file is active per hero; nothing else decides the cast order.
4. Today's combat profiles become presets by the existing adapter, with a golden test that the compiled preset equals `Profile.Rotation` at every level. The default for every hero is "follow the class example", which is exactly today's behaviour, so the work ships ON.
5. **How** a slot is carried out (aim, range, stance, press, upkeep check) is engine data keyed by the skill's delivery row, never by class. 137 castable skills fall into 12 delivery tuples (V, section 4.3), so the lab proves tuples, not skills.
6. v1 is option A (amended: see the amendment; the demo build is the Paladin): add, remove and reorder slots; no conditions of the player's own. The class example carries conditions (they are today's rules), shown as sealed phrases with a dotted underline: visible, movable, not editable until the word is learned.
7. Option B, the **words**: plain-language conditions the player learns one at a time. Recommended progression: play reveals a word, gold from the stash teaches it; the reveal is per hero, the purchase per account (amended: see the amendment).
8. Bad builds are allowed. The engine refuses only what it cannot play at all ("not supported yet") and never reorders, removes or second-guesses a slot. Viability lines and "unplayed" hints are off by default.
9. Survival (potions, retreat, chicken, escape hops) is not in the loadout. The editor shows it as a fixed read-only footer; sliders come later.
10. Preview is a dry run over the hero's last fights: a recorded fight tape is replayed through the slot selector and shows which slot would have fired when, and why the others did not.
11. Verification is synthetic first: the logic simulator per delivery tuple on every merge, tape replays, Proving Ground rows per tuple, scripted API calls and headless-browser clicks. No box waits for the owner to look.
12. Three findings change the plan and are raised, not papered over: no skill is `supported` today because the evidence file is empty; traps and corpse skills are not tagged the way decision 3 assumes; and Auto is weaker than the class example in known cases (section 2).

## 1. The user's decisions (binding) and what this spec does with each

Quoted from the decision log of 2026-11-28 (S; the log is the owner's, not in this repo).

| # | decision | where it lands |
|---|---|---|
| 1 | The player must be able to play BAD builds. The bot never blocks or rewrites a player's choices and plays what the hero actually has as competently as it can. Viability lines and "unplayed" hints are hidden by default (game knowledge is earned) | sections 3.4, 5.6, 7; card L8 |
| 2 | Player-built loadout: a WYSIWYG skill-bar-like editor, an ORDERED LIST of slots (skill plus how it is used), first applicable slot fires. Profiles become PRESETS; the planner's derivation becomes the "Auto" preset | sections 3, 4, 5 |
| 3 | Tactics come from the skill's DELIVERY TYPE as data, so the lab proves delivery types, not each skill. No skill ids or class literals in Go | sections 4.3, 4.4, 8 |
| 4 | v1 = option A (ordered list plus delivery-type default tactics), then a natural PLAY PROGRESSION to option B (plain-language conditions, "words"); gold is the likely cheap route; every class ships a BASIC EXAMPLE BUILD in the same editor, editable parts greyed with a cue | sections 5, 6 |
| 5 | Survival is NOT part of the build in v1, editable LATER as sliders. Unsupported skills are an engineering ceiling; the editor says plainly "not supported yet" | sections 5.5, 7, 8.4 |
| 6 | Preview: a dry run like the loot filter's (replay a recent fight log, show which slot fired when) | section 4.6 |
| policy | Dismiss "user has seen it work live" conditions where a synthetic check exists | section 8 |

## 2. Findings that the plan must absorb (ranked)

| rank | finding | evidence | recommendation |
|---|---|---|---|
| high | **No castable skill is `supported` today.** The tier is computed: `supported` needs a row in the evidence file, and the file has zero rows. Every castable skill with a driver is `experimental`; only passives are `supported` | V `data/capabilities/proven.json` (`"rows":[]`), `internal/delivery/delivery.go` `TierOf` | The editor shows two states only: usable, and "not supported yet" (no driver). The experimental and supported split stays an engineering fact (section 8.4). Do not build UI on a three-tier display that would show everything as second-class |
| high | **ADR 0026 item 6 says experimental skills run behind the expectation breaker, but the breaker is off by default.** `combat.deliveryExpect` defaults to 0; the breaker is mode 2 | V `docs/knobs.md` row `combat.deliveryExpect` (0) | A player loadout makes experimental skills first-class, so the breaker has to be on wherever a loadout is not "follow the class example". Card L2 turns mode 2 on for own loadouts and Auto; open question Q6 |
| high | **Decision 3 assumes the table tags trap, pet and the rest; it does not for traps and corpses.** No row has shape `trap` (the five sentries are `ground` with driver `attack`, while the engine lays traps from the profile's `traps` list); no row has target `corpse` (Corpse Explosion is `point`); no row carries an `exclusive` group (buff alternatives are profile groups) | V computed from `data/capabilities/capabilities.json`; V `internal/combat/classdata.go` (`Traps`, `Buffs`) | Card L0 fixes the rows before any class with traps, corpses or minions gets an own loadout. It does not block v1 (section 9) |
| high | **Three classes are not driven by the slot list today.** Necromancer summons, curses and corpse casts, Druid pets and Assassin traps run in side loops fed by profile blocks (`necro`, `minions`, `traps`, `marks`), not by rotation slots | V `internal/combat/classdata.go` (Profile fields), [combat-engine.md](fable-review-2026-11-21/combat-engine.md) section 0 item 3 (S) | Own loadouts for these classes wait for cards C1 to C3 (the side loops read slots). Until then their editor shows the example read-only with the plain line "your hero follows its example for now" (an engineering ceiling, same wording family as "not supported yet") |
| medium | **Auto is not a safe default.** The planner agrees with the profile in 30 of 40 checkpoints; it prefers Sacrifice over Zeal, has no pet damage and emits no conditions | S `docs/agency.md` section 4; V `internal/agency/rotation.go` (no `When` is written) | The default is the class example, not Auto. Auto is a preset the player may pick, labelled "the hero's own guess" |
| medium | **A flat ordered list is not the same as level bands.** A profile picks one band by level and required skill, and bands order the same skills differently (the Blizzard profile's low band leads with Charged Bolt, its high band lists Ice Bolt before it) | V `internal/combat/classdata/profiles.json` (profile `sorceress/blizzard`) | Presets keep stages (section 3.2); a player's own loadout is one list. Copying an example takes the stage the hero is in |
| medium | **Profile rules that override a choice exist today**: `avoid` (Sacrifice on all three Paladin profiles; Lightning and Chain Lightning on two Sorceress profiles, both also driverless rows), the life-price rule with the `combat.sacrifice*` knobs, the gear filter. No shipped profile lists a `lifePrice` skill, so that rule has code and no data | V computed from `profiles.json`; V `internal/combat/fighter.go` `attackSkills`, `lifeprice.go` | `avoid` does not apply to an own loadout (decision 1), so a player CAN slot Sacrifice. The life cost then needs its rail as data on the skill row (card L0) before the Paladin gets an own loadout with it; life price and gear checks make a slot "not applicable right now", never remove it (section 7, Q9) |
| medium | **Seven castable rows have a driver and no use block**: Teleport (move rows carry it), two Assassin rows, and four Amazon rows of which two are passives tagged as damage | V computed from the table (rows listed by card L0) | Not slottable until L0 gives them a use block or the passive driver; the editor treats them as "not supported yet" meanwhile, except Teleport, which the move lane handles |
| medium | **Gold as the price of a word is a new write purpose.** ADR 0029 allows the stash-gold payment for a vault cost only; the respec design already asks for the generalisation | S `docs/decisions.md` current truth (vault gold payment), [autoalloc-and-currencies](autoalloc-and-currencies-2026-11-21.md) section 2 | v1 (option A) needs no payment. Option B needs the owner's go for "player-paid management costs" (Q2) |
| low | The viability line and the build line are shown on the Points page today | S `docs/agency.md` section 1 | Card L8 hides them behind a per-account setting, default off |
| low | Tactic rows keyed by skill (aims, moves, presses, corpse aims) never disagree between two profiles: 10 distinct rows, 0 conflicts | V computed from `profiles.json` | A skill-keyed tactics index (card L7) is safe to build from today's data |

No contradiction between the seven decisions was found. The nearest is decision 1 ("never blocks") against decision 5 ("not supported yet"): the second is the engine's ceiling, stated as such, and it limits only what can be slotted, never where points go (ADR 0020).

## 3. The data model

### 3.1 Goals and non-goals

Goals: one ordered list per hero that the Fighter executes faithfully; presets and the player's own list in one schema and one editor; no class, skill id or skill name in Go; today's behaviour reproduced exactly while a hero follows its example; every later step (words, sliders, more classes) is data plus a small engine predicate.

Non-goals for v1: conditions authored by the player (option B); survival sliders; target priority as a player control; per-zone or per-boss loadouts; sharing a loadout as text; a second weapon set; anything on the Game.exe backend (frozen, `docs/decisions.md`); changing where points go (the build file's job).

### 3.2 The file `didle.loadout/1`

JSON, strict decode like the build file (unknown field, wrong schema, trailing data are errors; V the convention in `internal/buildfile/README.md`). Names only.

```json
{
  "schema": "didle.loadout/1",
  "class": "sorceress",
  "follow": "",
  "name": "Cold, my way",
  "slots": [
    {"skill": "Frozen Armor"},
    {"skill": "Static Field", "when": [{"word": "tough"}, {"word": "opening"}], "sealed": true},
    {"skill": "Blizzard"},
    {"skill": "Ice Bolt"}
  ]
}
```

| key | meaning |
|---|---|
| `class` | the class name; a file loaded for another class is an error that names both (never a fallback) |
| `follow` | empty = the player's own `slots`; `example` = the class example; `preset:<id>` = another shipped preset; `auto` = the planner's derivation. With `follow` set, `slots` must be absent |
| `slots[]` | ordered; `skill` is the capability table name. The slot's USE is not stored: it is the skill's delivery purpose (section 4.2). A skill may appear in more than one slot once words exist (two phrases for one skill) |
| `when[]` | a conjunction of words (section 6.1), each `{word, n?}`. Absent in a v1 own slot |
| `sealed` | the phrase came from a preset and uses a word the account has not learned: it may be moved or removed, not edited. Written by "Make it mine", cleared when the word is learned |
| `stages[]` | presets only: `{fromLevel, requires, slots}`, the first stage reached whose `requires` skill is known wins (today's band rule, V `classdata.go` `Band`). An own loadout has no stages |

Not in the file, on purpose: hotkeys (generated, section 4.5), tactic numbers (section 4.4), survival thresholds (section 5.5), the hero's points.

Validation codes (the editor shows the plain text, the API returns the code): `class_mismatch`, `skill_unknown` (not in the table), `skill_other_class`, `skill_unsupported` (no driver), `word_unknown`, `word_locked` (in a non-sealed slot), `word_not_for_use` (a word that cannot apply to this slot's use), `too_many_slots`, `follow_unknown`, `follow_with_slots`. A slot whose skill the hero has not learned is NOT an error: it is simply never applicable, so a player can lay out a loadout ahead of the points.

### 3.3 One source of truth

| question | answer | where |
|---|---|---|
| what does the hero cast, in which order | the hero's active loadout file | state dir, one file per hero beside the hero's other files (the per-hero store pattern of the loot rules, S `docs/lootrules.md` 13.3) |
| what is the class example | compiled at load from `internal/combat/classdata/profiles.json` by the existing adapter; not a second hand-edited file in v1 | `Profile.Rotation` (V `internal/combat/rotation.go`) |
| what is Auto | `agency.Plan.Rotation()` (V `internal/agency/rotation.go`), compiled each time the allocation changes | section 4.7 |
| how is a slot carried out | the skill's delivery row plus the tactics index | `data/capabilities/capabilities.json`, section 4.4 |
| where do points go | the build file `didle.build/1`, which deliberately names no combat line (S `internal/buildfile/README.md`) | unchanged |

Relation to `didle.build/1`: orthogonal. A build file answers "which points"; a loadout answers "how the hero fights with the points it has". A shipped guide build MAY name the preset that suits it (`loadout: preset:<id>`, an optional hint the picker shows as "comes with a loadout"); picking the build never changes the active loadout without the player's tap. The build lock of the automatic allocator (user decision 2026-11-21) locks points, not the loadout: a loadout is free to change at any time, at no price.

End state (cleanup card, not v1): the bands, buffs, aura ladders and `avoid` lists leave `profiles.json` for `data/loadouts/presets/*.json` in this schema, and the profile file keeps only what is not a cast order (4.4). Until then the adapter is the single writer for presets, so there are never two hand-edited copies.

### 3.4 What "faithful" means, exactly

1. The hero never casts a skill that is not in the active list, except the plain attack, which is the fixed last row of every loadout (the engine already falls back to it when nothing else is usable, V `fighter.go` `attackSkills`, `fight.go` "no bound attack skill, swinging the basic attack").
2. The hero never skips a slot because another would be better. It skips a slot only when the slot has nothing to do or cannot be done right now (section 4.2), and the reason is recorded for the preview.
3. The engine never edits the file. A preset update changes what a FOLLOWING hero does; it never touches an own loadout.
4. Nothing is hidden: the read-only footer lists every rail that can make a slot wait (section 7).

## 4. The executor

### 4.1 The seam

Three call sites ask the profile for its rotation today (V `fighter.go:761` upkeep groups, `fighter.go:1006` attack order, `aura.go:91` aura ladder). They become one method, `rotationFor(player)`, which returns the compiled loadout when the Fighter has a loadout provider and the profile's rotation otherwise. The provider is a function value set by the wire code (the pattern of the other Fighter hooks); `internal/combat` does not import the store.

`loadout.Compile(file, caps, hero, learnedWords) (delivery.Rotation, []Note, error)` lives in a new leaf package `internal/loadout`, which imports `internal/delivery` only. `internal/combat` keeps the preset adapter and hands presets to the package as rotations, so there is no import cycle (the reason `delivery` is a leaf, S combat-engine.md 2.2).

Mode 2 of the planner ("drive") is deleted (V status banner of `docs/agency.md`); this seam is its replacement and the reason it was superseded.

### 4.2 First applicable slot: the rule in one table

The slot's use is its skill's delivery `purpose` (V closed set in `internal/delivery/delivery.go`). The player sees the plain label.

| purpose | label in the editor | the slot has something to do when | acts on |
|---|---|---|---|
| `damage` | Attack | a target is chosen and the skill can be delivered to it | the action lane |
| `upkeep`, observe `state` or `clock` | Keep up | the buff is not on the hero (or its clock ran out) and no skill of the same exclusive group is up | the action lane |
| `upkeep`, observe `minions` | Summon | fewer of that minion stand than wanted | the action lane |
| `upkeep`, observe `aura` | Aura | always (an aura is a selection, not a cast) | the aura lane |
| `mark` | Curse | the target (or pack) does not carry the mark | the action lane |
| `move` | Move | the stance wants a gap closed (a gap closer) | the move lane |
| `utility` | Use | its word holds (no default trigger: without a word it is never applicable, and the editor says so on the row) | the action lane |

One list, three lanes. A cast costs the hero's action, an aura is the right-hand selection that stays on, a move is a step. The first-match rule runs per lane, in list order: the first applicable action slot casts, the first applicable aura slot is the active aura, the first applicable move slot is the gap closer. Order ACROSS lanes means nothing, and the editor draws the lanes so (section 5.2). This is the one place the model is more than "one list", and it is a property of the game (U: the claim that a player finds three lanes natural is judgment; the headless tests check the mechanics, not the feel).

Consequences the player can use without knowing any word: a Keep-up slot above the attacks is cast in the middle of a fight the moment it drops; the same slot below the attacks is refreshed only when nothing is left to hit. That maps the engine's "vital upkeep" flag (S combat-engine.md 3.2 item 1) to position in the list, which is the WYSIWYG answer to "when does my armor get recast".

"Cannot be done right now" is a closed list, each with a reason code that the tape records: `not_learned`, `no_mana`, `cooling` (the skill's own delay, V `fighter.go` `skillReady`), `immune` (the target is immune to the skill's element), `out_of_reach` (approach is under way; an Attack slot that is approaching still HOLDS the lane, it does not fall through, else a melee hero would never close), `gear` (the gear filter, V `gearFilter`), `life_price` (section 7), `demoted` (the expectation breaker, V `expectDemoted`), `word_false` (option B), `rail` (a survival or loop rail took the tick).

### 4.3 Tactics come from the delivery tuple

The 137 castable skills with a driver reduce to these tuples (V computed from the table: purpose, target, press, stance, observe, driver):

| n | tuple | default tactic (what the engine does with a slot of this kind) | driver state today |
|---|---|---|---|
| 24 | damage, unit, tap, contact | approach to reach, swing at the ranked target | V live for the plain swing and Zeal-style left skills (S docs/combat.md) |
| 22 | damage, unit, tap | keep inside range minus margin, cast at the target | V live for a targeted missile (S combat-engine.md 0.1) |
| 15 | damage, point, tap | aim row if the skill has one, else the target's cell | aim rows behind `combat.deliveryUpkeep` 2 (dark, V knobs.md); scenario authored, not run (S combat-drills-2026-11-27) |
| 4 | damage, self, tap (novas) | cast when hostiles stand inside the skill's radius | Frost Nova rule is live code keyed by name today (S combat-engine.md 0.3) |
| 2+2+1 | damage, repeat (unit contact, unit, point) | hold in slices, survival runs between slices | press rows, shadow or mode 2 (V `press.go` log lines) |
| 20 | upkeep, self, state | cast when the state is absent; retry when a hit cuts the cast | V live for one armor (S docs/capabilities.md) |
| 20 | upkeep, self, aura | select on the right hand, re-check on a timer | S live for the Paladin ladder (docs/combat.md) |
| 15 | upkeep, self, minions | raise until the census reaches the wanted count | side loops (necro, druid), driver behind the knob |
| 3 | mark, point, state | cast on the pack, remember by state or by clock | side loop (necro) |
| 2 | utility, self | only with a word | none by default |
| 6 | a driver and no use block (two Assassin, four Amazon rows) | not castable by the generic loop | data gap, card L0 |
| 1 | move (Teleport) | gap closer or escape per the move row | nav feature plus move rows |

Proof obligation (decision 3): one scenario set per tuple, run with two skills of two different classes where the table has them (the AGENTS.md two-build rule). A skill whose row carries a quirk flag (`delivery.quirk: "<why>"`, new, optional) needs its own row; everything else inherits its tuple's evidence (section 8.4).

### 4.4 What stays profile data, what moves, what becomes generated

| today in `profiles.json` | in the loadout world | when |
|---|---|---|
| `bands[].attack`, `requires`, `minLevel` | preset stages (adapter now, preset files at cleanup) | L1 |
| `buffs` groups | Keep-up slots; the group is the skill's `observe.exclusive` in the capability row | L0 for the data, L1 for the adapter |
| `aura`, `bands[].aura` with rest and fight life lines, crowd flag, element | Aura slots with sealed words (`resting`, `life below`, `groups`, `not immune`); the numbers are the phrase's `n` | L1 (they are `delivery.When` fields today, V) |
| `avoid` | applies to presets only; an own loadout ignores it | L1 |
| `lifePrice` | a safety rail on the skill row (`delivery.gates.lifeCost`, new), section 7 | L0 |
| `aims`, `corpseAims`, `moves`, `presses` (skill-keyed rows) | the tactics index: one row per skill name, taken from any profile of the class (0 conflicts today, V), default by tuple when a skill has none ("a point skill without a row is cast at its target's cell", V `classdata.go`) | L7 |
| `melee` block, `stance` | stance records by the firing slot's `reach.stance` (`contact`, `insidePack`, `behindArmy`), numbers as data with today's values (S appendix B section 5) | L7; U until then: an own loadout uses the class default profile's block |
| `necro`, `minions`, `marks`, `traps`, `upkeep` | read from slots by the drivers; per-skill facts (census kind, cap, state number) move to the capability row or come from the game tables | C1 to C3 |
| `layout` (F keys) | generated from the loadout by `internal/hotkeymap` (V package exists, U live). On the product backend the engine casts by skill id and needs no key (V `fighter.go` `attackSkills` swinger branch, `castsByID`) | L2 uses cast-by-id; the hotkey write is not on the v1 path |

Until L7 lands, an own loadout resolves tactic rows from the hero's class default profile. That is a quality gap for a skill no profile of the class ever listed (it gets the tuple default), not a correctness gap.

### 4.5 Slots and keys

The cap is 16 slots (U as a product number; it is the game's own hotkey count, V `internal/hotkeymap` header, so the hero never needs more keys than the game has). The longest shipped attack list is 6 and the widest layout is 8 (V `profiles.json`), so every example fits in half the bar. Slots are NOT a progression gate: a slot cap below what the hero owns would make the bot ignore skills the player bought, which is decision 1 broken by the back door (section 6.3, option O4).

### 4.6 The fight tape and the preview

There is no record today from which "which slot fired when" can be replayed: the tick line is once a second and carries no slot inputs (V `docs/design/ticklog-t4.md`), and the cast log is per cast, not per decision (V `internal/combat/castlog.go`). The preview needs its own small record.

**Fight tape** (card L3): a ring of the last 20 fights per hero (U number), each a list of decision records written by the Fighter at the moment it chooses, at most one per poll: clock, hero life and mana percent, belt count, resting flag, the ranked target (kind, life percent, distance, immunities as read), hostile counts inside the radii the words use, what is up (states, aura, minion census), per-skill cooldown and demotion, and the choice made with the reason code of every slot above it. No game data, no positions on the map, bounded size (U about 2 KB per fight second before gzip). The same record is what a `combat slot` log line prints at Info for a fired slot, so soak logs gain the slot view for free.

**Preview** (`POST /api/loadout/preview`, section 5.7): replay the recorded inputs through `Compile` plus the same selector function the Fighter uses (one function, two callers: the rule that kept the loot preview honest, S lootrules.md 7 "one validator"). Output per fight: a strip of slot firings over time for the SAVED loadout and for the EDITED one, the count per slot, the slots that never fired with their most frequent reason, and the difference headline in plain words ("Ice Bolt would have fired 14 times instead of 3. Blizzard never fires: not learned").

Honest limit, shown on the page: the preview is open-loop. It answers "at each recorded moment, what would this list have picked", not "how would the fight have gone": a different cast changes the fight after it. The page says "what your hero would have chosen in its last fights", never "result". A closed-loop "training dummy" on the logic simulator (`internal/combat/sim_test.go`, test-only today, V) is a later card and would be labelled a sketch.

### 4.7 Auto

`follow: auto` compiles `agency.Plan.Rotation()` (V): the planner's attack, then the ranked usable others, buffs, summons, movement, aura. It carries no conditions and, by `planner.priorMargin`, keeps the profile's pick unless its estimate is clearly higher (S docs/agency.md section 3), so today it is "the example with fewer rules" for a stock hero and the only non-empty starting point for an off-plan hero. The shadow line stays as the diagnostic. The editor names it "Auto: the hero's own guess" and shows the compiled list like any other, so the guess is inspectable.

## 5. The editor

### 5.1 Where

A fourth tab of the Skills area, after Tree, Points and Build (V `internal/watch/web/nav.json` `areas.skills`): **Loadout**, `/watch/skills?tab=loadout`. Reads on the viewer listener, writes on the answer listener (the watch invariant, S docs/digest/watch-ui.md).

### 5.2 The page (390 px phone first; the desktop band puts tray and list side by side)

```
 Loadout                                   [ Example v ]  [ Preview ]
 Following: Example (Cold)                         [ Make it mine ]
 ---------------------------------------------------------------
 CASTS  (top to bottom, first that has something to do)
  1  [icon] Frozen Armor     Keep up
  2  [icon] Static Field     Attack   .tough monster. .opening.
  3  [icon] Frost Nova       Attack   .groups.
  4  [icon] Blizzard         Attack
  5  [icon] Glacial Spike    Attack                    not learned
  6  [icon] Ice Bolt         Attack
  -  [icon] Attack           always there
 AURA   (the first that applies is on)
  -  none
 MOVE
  1  [icon] Teleport         closes the gap
 ---------------------------------------------------------------
 SKILLS YOU HAVE                                   (drag or tap +)
  [Fire Bolt 3] [Charged Bolt 1] [Warmth passive]
  [Lightning  not supported yet]
 ---------------------------------------------------------------
 SURVIVAL  (not part of the loadout yet)
  Drinks, retreats and leaves on its own rules.          [ ? ]
```

- A row is a slot: grip, number, the skill's icon and name (the tree page's art and names, from the player's own install: V `internal/skilltree` reads skills.txt and skilldesc.txt), the use label, then the phrase.
- `.word.` in the sketch is a **sealed word**: rendered greyed with a dotted underline. Tap or hover gives the tooltip: what the word means in one sentence, and "Words can be learned. This one is not yours yet." (v1), later the price and the Learn button (section 6). This is the unlock cue of decision 4.
- "not learned" is a fact about the hero, not a hint: the slot is in the list and the hero does not have the skill yet.
- While `follow` is set the list is read-only except for the preset picker. **Make it mine** copies the stage the hero is in into an own list (sealed words stay sealed) and switches `follow` off. **Back to the example** is always there and asks once ("Your own list is kept as a draft").
- Own list: drag to reorder, tap + on a tray chip to append, swipe or the row menu to remove, Undo (one step, the `.bak` pattern of the loot store, S lootrules.md 12.2). Save is explicit; the footer shows "Saved" or "Not saved: Preview first?".
- The tray lists every skill the hero has points in. Passives carry "passive" and cannot be slotted. A skill with no driver carries "not supported yet" and cannot be slotted; no reason is given beyond that (decision 5: no game-knowledge hint, and "the hero cannot use this yet" is an engineering statement).
- For a class whose side loops do not read slots yet (section 2): the page shows the example read-only with one line, "Your hero follows its example for now", and no Make it mine.

### 5.3 The example build per class

Every class ships one basic example: its default profile's stages, compiled (V all seven classes have a default profile in `profiles.json`: Paladin, Amazon, Necromancer, Barbarian, Druid and Assassin entries without a `build`; U for the Sorceress, whose four profiles all carry a build id, so the card names which one is "the example": recommended the one the default plan table selects). The other shipped profiles of the class appear in the preset picker under their build names. The example is the teacher: it is the only place a new player sees words, and it shows them doing their job in the preview.

### 5.4 States a row can show (closed list, for the DOM contract test)

`usable`, `not-learned`, `sealed-word`, `locked-word` (in the word picker, option B), `unsupported` (tray only), `passive` (tray only), `never-applies` (a utility slot with no word).

### 5.5 Survival footer

Read-only in v1: one sentence and a help sheet that lists, in plain words and without numbers the player cannot change, what the hero does on its own (drinks when hurt, steps out of a surround, leaves the game when near death, uses a movement skill to escape when it has one). The escape use of a movement skill is survival, not loadout: it works whether or not the skill is slotted. Later card S1 turns the sheet into sliders bound to the existing `combat.*` survival knobs (drink, rejuvenation, chicken, crowd lines; V `docs/knobs.md`) inside the knobs' own clamps.

### 5.6 What the page never says

No "this build is weak", no viability word, no "unplayed points", no suggested order, no damage numbers, no "better against". Those exist in the API today (`/api/hero/plan`, S docs/agency.md) and stay available behind a per-account setting "Advisor notes", default off (card L8). "Not supported yet" and "not learned" are the only two labels, and both are facts about the engine and the hero.

### 5.7 API (`watch.loadout/1`, additive)

| route | listener | answer |
|---|---|---|
| `GET /api/loadout` | viewer | the active file, the compiled lists per lane with each row's state, the tray, the presets of the class, the learned words, `editable` (false with the ceiling line) |
| `PUT /api/loadout` | answer | validates, compiles, saves atomically, keeps `.bak`; errors carry the code and the slot index |
| `POST /api/loadout/preview` | answer | body = a PUT body or empty for the active file; the dry run of 4.6 |
| `POST /api/loadout/undo` | answer | restores `.bak` |
| `GET /api/loadout/words` (option B) | viewer | the word table with state `learned`, `revealed` (price shown) or hidden |

## 6. Words and the unlock progression (option B)

### 6.1 The word table (data: `data/loadouts/words.json`, embedded; no word is a Go literal)

A word is `{id, label, phrase, applies_to: [purposes], predicate, n?: {default, choices}, reveal, price}`. `predicate` names one closed engine predicate; the grammar already lists them with the Go they replace (S appendix B section 4). `delivery.When` carries five fields today (V `internal/delivery/rotation.go`); each new predicate is a small engine card.

| word (label) | phrase on the row | predicate | engine today |
|---|---|---|---|
| keep up | "keep up" | the upkeep default of 4.2 | exists; free, every hero has it: it is the label of a Keep-up slot and the first word a player reads |
| groups | "against groups" | `crowdAtLeast {n, within}` | partly (`CrowdKnob`, V); needs the generic form |
| tough | "single tough monster" | `targetIs: elite or boss` | exists by name for one skill (S appendix B), needs the generic form |
| close | "when something is close" | `enemyWithin {r}` (new, not in appendix B) | new |
| far | "at range" | `targetDistAbove {r}` (new) | new |
| mana | "mana above X" | `manaAbovePct` | exists as one knob for one skill (S) |
| hurt | "life below X" | `heroLifeBelowPct` | exists (V `When.HeroLifeBelowPct`) |
| opening | "start of fight" | `castsOnTargetBelow {n}` | exists by name for one skill (S) |
| resting | "when resting" | `resting` | exists for auras (V) |
| not immune | "unless immune" | `targetNotImmuneTo` | exists for auras (V) |
| later candidates | "target life above X", "at most every N seconds", "fewer than N minions", "while I have potions" | appendix B rows | new or by name |

Numbers (`n`) are a second step of the same progression: a learned word comes with its default; "fine control" of a word (pick among three or four set values, later a slider) is its own unlock (U).

Words only ever NARROW when a slot applies. No word can make the hero do something the delivery row does not allow, so a phrase cannot break a rail.

### 6.2 What a locked word does to play

Nothing. Sealed phrases in a followed or copied example work exactly as written. Locks gate AUTHORING only: adding a word to a slot, changing it, changing its number. The player always watches the language work before owning it (the loot rules took the same position: "the player learns the language before owning it. No behaviour is held back by the lock", S lootrules.md section 5).

### 6.3 Options for the progression

| | how a word is gained | for | against |
|---|---|---|---|
| O1 gold shop | every word is listed with a price from day one; stash gold buys it | simplest; a gold sink the owner already wants (S decision log 2026-11-28: gold sinks are a later problem) | the list itself is game knowledge handed over on day one, against "earned"; nothing to discover |
| O2 earned by play | each word opens on a moment a player can retell: first champion or unique killed (tough), first fight with five or more hostiles survived (groups), first near death survived (hurt), first time the mana ran dry in a fight (mana), level reached | free of any write; pure discovery; the ladder already has `kills_of_kind`, `boss_kill`, `level`, `seen near_death_survived` (V `docs/unlock-ladder.md`) | no gold sink; an idle player gets everything by waiting; some triggers have no emitter yet |
| **O3 reveal by play, learn with gold (recommended)** | the moment of O2 REVEALS the word (it appears in the picker with one line of meaning and its price); gold teaches it. The first word of each hero's account is free at its reveal, so the mechanic teaches itself | discovery and a sink; the reveal is word-of-mouth explainable ("you see it after your first champion"), the owner's own test for a trigger (S decision log, vault reveal reasoning); the price is a choice, not a wall, because sealed phrases keep working | two mechanisms; needs the payment decision (Q2) and a `gold_spend` trigger kind in the ladder (new; today's paid kind is `tally_spend`, V) |
| O4 slots as progression | the bar grows with level (the Dragon Age: Origins model: two tactics slots at level 1, more at set levels and by a skill, S [Dragon Age Wiki, Combat Tactics](https://dragonage.fandom.com/wiki/Combat_Tactics)) | familiar | breaks decision 1: the hero would ignore skills it owns. Not recommended |

Prior art for O1 and O3: Final Fantasy XII sells gambit conditions in shops for small sums and unlocks gambit slots on the licence board (S [strategywiki, FFXII Gambits](https://strategywiki.org/wiki/Final_Fantasy_XII/Gambits), [usgamer gambit guide](https://www.usgamer.net/articles/26-07-2017-final-fantasy-xii-the-zodiac-age-gambit-guide); prices "30 to 300 gil" S, version details vary). The lesson usually drawn from it (U, my reading): buying conditions was liked when the early ones were cheap and useful, and disliked when a needed condition sat in a far shop; hence reveal-by-play with every revealed word buyable at once, anywhere. Last Epoch and Path of Exile gate skill SLOTS and links by level and gear, not conditions (U, memory); Diablo II itself gates nothing in the skill bar (two hands, sixteen hotkeys).

### 6.4 Recommended shape (O3) in ladder rows

Rows of group `ui` in `data/unlocks/ladder.json`, ids `word_<id>`, each with a play trigger for the reveal and a gold price for the learn step; the reveal text is the word's one-line meaning, the teaser is the retellable moment. The engine asks `Allowed("word_<id>")` (V `internal/unlock` API). Order of reveals as a new hero would meet them (U):

| word | reveal moment (retellable) | price, stash gold (ALL U placeholders, to be set by the economy simulator) |
|---|---|---|
| keep up | always | 0 |
| tough | first champion or unique killed | 0 if it is the account's first word, else 500 |
| groups | first fight against five or more survived | 1 000 |
| hurt | first near death survived (`seen near_death_survived` exists, V) | 1 500 |
| opening | first act boss killed | 2 500 |
| mana | first fight ended with an empty pool | 2 500 |
| close, far | hero level 12 | 4 000 each |
| resting, not immune | first immune monster met; first rest under half life | 6 000 each |
| fine control of a word | the word used in a saved loadout for one hour of play | 5 000 per word |

Scope (amended: see the amendment: reveal per hero, purchase per account): a learned word belongs to the ACCOUNT (the unlock file is per profile, V `docs/unlock-ladder.md`), paid from the current hero's stash. Knowledge that a second hero must buy again reads as a tax (U judgment); and decision 1's "game knowledge is earned" is about the player. Per-hero words are the alternative if gold needs more sinks (Q3).

Interplay with the other wallets: Tally stays the price of the fun-loop unlocks and Ether stops getting new sinks (S autoalloc-and-currencies section 4, a proposal, not a recorded decision: U whether accepted). Words take gold only. An `alt` Tally price per row is possible in the ladder as it stands (V `alt` triggers) and is NOT recommended: one price per thing.

Payment mechanics: the stash-gold subtraction of ADR 0029 (`debug paygold`: never autonomous, never in a measured run, never above the stash, idempotent by order id, ledgered; S docs/decisions.md). A measured run never buys a word; a gate or soak hero follows a preset named in its run record and its loadout file is part of the record.

## 7. Safety rails (code, not data; listed on the survival help sheet)

| rail | effect on a slot | source |
|---|---|---|
| survival first | drink, portal, chicken and crowd retreat run before any slot | unchanged tick order (S combat-engine.md 3.1) |
| cast-first invariant and the no-progress watchdog | a non-cast may not replace casts for longer than the gap; one "no progress, holding" line | V `docs/contracts/combat-loop.md` via the digest |
| the plain attack is always the last row | an empty or fully inapplicable list still fights | V `attackSkills` |
| expectation breaker | a skill whose casts fail three times in a row is `demoted` for a growing while and the list falls through | V knob text `combat.deliveryExpect` mode 2; must be on for own loadouts (finding 2) |
| life price | a skill that costs life is `life_price` below the life and potion lines | V code and `combat.sacrifice*` knobs; no data names such a skill today, so L0 puts the gate on the row |
| gear | a skill whose weapon or shield need is not met is `gear` | V `gearFilter` |
| in-fight upkeep budget | Keep-up slots placed BELOW the attacks never cast in a fight. Keep-up slots placed ABOVE them are the player's call and cast when down; the budget of ADR 0026 item 7 (one cast in four, mana reserve) then applies only to a slot whose upkeep cannot be observed (observe `clock`), so a blind buff cannot eat the fight | new rule, U until the simulator rows of 8.1 pass |
| unsupported never | a skill with no driver is never compiled into a rotation, whatever the file says (must-fail test for every such row, the shape of `TestUnsupportedNeverChosenAndAlwaysFlagged`, S docs/agency.md) | new, mirrors the planner's |
| file safety | strict parse, atomic write, `.bak`, a broken file falls back to "follow the example" with one logged error that names the file and the code, never to another class | new |
| no memory writes | a loadout is bot configuration; saving one writes nothing to the game. Only buying a word pays gold | CRUTCH RULE unchanged |

What is NOT a rail: `avoid` lists, the planner's ranking, the viability estimate. None of them may alter an own loadout.

## 8. Verification, synthetic first

No acceptance box in any card of section 9 asks the owner to look (policy 2026-11-28). Boxes that need a lab slot name the scenario.

### 8.1 Tier S: the logic simulator, every merge (per-package `go test`, instant clock)

The matrix has one row per delivery tuple of 4.3 and one column per check; each cell runs for two skills of two classes where the table has them.

| check | passes when |
|---|---|
| fires | the slot acts when it has something to do |
| order | with two applicable slots the upper one acts; swapped, the other one does |
| falls through | each reason code of 4.2 makes the slot wait and the next one act; `out_of_reach` holds the lane instead |
| upkeep position | a Keep-up slot above the attacks is recast mid-fight when dropped; below, only after the fight |
| lane independence | reordering an aura against a cast changes nothing |
| unsupported never | a file naming a no-driver skill compiles without it and the API refused the save |
| bad-build zoo | 20 deliberately poor loadouts per class (one slot only, all buffs, wrong element only, unlearned skills only, the same skill 16 times, empty): the hero always makes progress or swings the plain attack; no stall, no error, no reorder |
| property | for a random legal file and a random recorded input, the selector returns exactly one action slot or the plain attack, and never a slot above which an applicable one stands (the shape of `decide_prop_test.go`, V file exists) |
| parity | for every shipped profile and every level 1 to 99, `Compile(follow example)` equals `Profile.Rotation` (golden) |

### 8.2 Tier R: tape replays

Recorded tapes (from sandbox heroes and from Proving Ground runs) are fixtures: the preview of the active loadout over its own tape must reproduce the recorded choices tick for tick (the selector is deterministic given the record). A drift is a bug in the record or a second code path, which is exactly what the test exists to catch.

### 8.3 Tier P: Proving Ground rows (lockstep d2d; lab window rules apply; setups are CHEATED and say so: mechanics only)

One file `tools/provingground/scenarios/loadout.json` (a new file, so it union-merges). Rows: `loadout.order-respected` (two attack slots, one hero, both orders: the kill line names the upper slot's skill, read from the `combat slot` lines), `loadout.own-list-plays` (a hero whose own loadout differs from its example clears a pack with no death), `loadout.bad-build-plays` (a zoo loadout: no stall, the watchdog line at most once), `loadout.<tuple>-fires` per tuple, reusing the setups of `combatdrills.json` (V 13 rows authored, not run). Assertions read log lines (`log_line` kind) and game state; `no_writes` after the start.

### 8.4 How a skill becomes selectable, and what `supported` means

- **Selectable** = the row has a valid delivery, a driver and a use block (today's `experimental`, V `TierOf`), and the class is driven by slots. That is the editor's only gate. It follows ADR 0026 item 6 (experimental skills are used, behind the breaker).
- **Supported** = the skill's TUPLE has a green Tier P row on the backend in use and the row has no quirk flag, or the skill has its own green row. `proven.json` gains `tuple` rows beside `skill` rows (schema `didle.proven/2`); `ProvenSkills` expands a tuple row to its skills. The player never sees this word; it steers engineering (which tuples lack evidence) and the breaker (a supported skill gets a longer leash before demotion, U).
- **Not supported yet** = no driver. It leaves that state when a driver card lands with its Tier S row; the label disappears with the next build. Nothing is promised in the UI.
- A demotion storm (a skill demoted in most fights across sandboxes) is the signal to add a quirk flag and a scenario of its own; the shadow log digest can count it (S `internal/shadowlog`).

### 8.5 Tier U: the editor

- Node tests on the page script (the pattern of the loot rules sheet, S lootrules.md 12.3): reorder, add, remove, undo, Make it mine, sealed word tooltip text, the seven row states.
- DOM contract and fit at 390 px and 1366 px through `tools/uishots.sh` (V the harness has `--click`, `--skills`, `--builds` modes and runs headless on the worker host); a new `--loadout` mode with fixture heroes: one per class, one off-plan, one with unsupported skills, one ceiling class.
- Headless click flow: open the tab, Make it mine, drag slot 4 above slot 2, Preview, read the headline, Save, reload, the order persists; then Back to the example.
- Scripted API calls: every validation code of 3.2 by a crafted body; PUT on the viewer listener is 405.

### 8.6 What stays unverifiable synthetically (said once, not gated)

Whether three lanes read naturally, whether the sealed-word cue makes a player want the word, and whether the prices feel right. The owner reports if something feels off.

## 9. Cards

Sizes: S up to 4 h, M up to 8 h, L more. Owners are paths. Every card ships ON; none adds a knob (L2 turns an existing one on by condition).

| # | card | what | owns | size | after |
|---|---|---|---|---|---|
| L1 | loadout-model | `internal/loadout`: schema, strict parse, validation codes, `Compile`, preset stages from the adapter, parity golden, the zoo fixtures | `internal/loadout/`, `internal/combat/rotation.go` (stages) | M | none |
| P0 | demo-harness | the zero-write proof path: a played or clean-created Paladin hero (no setup writes after start), run records with `writes after start: N`, the scenario list of the shipped Paladin example | `tools/provingground/scenarios/`, `docs/probes/` | S | none |
| L2 | loadout-exec | the Fighter's `rotationFor` seam and provider; per-hero store; wire in `cmd/d2bot`; default `follow: example`; `combat slot` line; breaker mode 2 when the loadout is own or Auto; Tier S matrix for melee, missile, nova, buff, aura | `internal/combat/` (fighter, aura, new `slot.go`), `cmd/d2bot/loadoutwire.go` | M | L1 |
| P1 | demo-paladin-scen | one passing scenario per skill of the shipped Paladin example (Zeal, Might, Holy Fire and the rest) on the hero of P0; the delivery tuples they use proven in the lab (night window) | `tools/provingground/scenarios/loadout.json` | M | P0, L2 |
| P2 | demo-paladin-promote | promotion rows for the Paladin skills and tuples into `proven.json` once P1 is green; the end-to-end editor click flow for the Paladin | `data/capabilities/proven.json`, `internal/delivery/` | S | P1, L5 |
| P3 | demo-sorc-tuples | the Sorceress scenarios for the projectile, nova and ground tuples the Paladin cannot prove; promotion rows | `tools/provingground/scenarios/loadout.json`, `data/capabilities/proven.json` | M | P2 |
| A0 | adr0029-widen | widen ADR 0029 to player-paid management costs (words, gold respec), guard rails unchanged, bot reserve first (the card carries `allow-adr`; coordinator brief) | `docs/adr/0029-*` | S | none |
| L4 | loadout-api | `GET`, `PUT`, `undo`; the ceiling flag per class; scripted-call tests | `internal/watch/loadoutapi.go` | S | L1 |
| L5 | loadout-ui | the Loadout tab of 5.2 for own lists without words; sealed-word rendering; node tests, `--loadout` shots, the click flow | `internal/watch/web/loadout.*`, `internal/watch/loadoutui.go`, `tools/uishots/` (new mode) | L | L4 |
| L3 | loadout-tape | the fight tape ring, the shared selector function, `POST preview`, the preview strip in the tab, Tier R | `internal/combat/tape.go`, `internal/loadout/preview.go`, `internal/watch/loadoutapi.go` | M | L2, L5 |
| L8 | loadout-hide | Advisor notes setting, default off: hides the build and viability line and `unplayed` | `internal/watch/pointsui.go`, `internal/watch/web/points.js`, `internal/watch/planapi.go` | S | none |
| L0 | loadout-data | capability rows: shape `trap`, target `corpse`, `observe.exclusive`, `gates.lifeCost`, `quirk`, use blocks for the 6 rows without one; regenerate the views | `data/capabilities/`, `internal/delivery/`, `tools/capgen/` | M | none (one owner for the table in its wave) |
| L6 | loadout-scen | `loadout.json` rows of 8.3; `didle.proven/2` tuple rows; lab run in the night window | `tools/provingground/scenarios/loadout.json`, `data/capabilities/proven.json`, `internal/delivery/` | M | L2, L0 |
| L7 | loadout-tactics | the skill-keyed tactics index and stance records by `reach.stance`; own loadouts stop reading the class default profile | `internal/combat/` (classdata, aim, move, press, stance) | M | L2 |
| C1, C2, C3 | loadout-necro, -druid, -assassin | each side loop reads its slots (summon, mark, corpse, trap) and the class leaves the ceiling; one Tier S tuple matrix and one Tier P row each | `internal/combat/` (necro, minions, mark, trap, druid files) | L each | L0, L2 |
| B1 | loadout-words-engine | the generic predicates of 6.1 in `delivery.When`, each deleting the by-name rule it replaces (two builds per rule) | `internal/delivery/`, `internal/combat/` | L (split per predicate if over the guide) | L2 |
| B2 | loadout-words-unlock | `words.json`, ladder rows, reveal emitters, the `gold_spend` trigger, the payment | `data/loadouts/`, `data/unlocks/`, `internal/unlock/`, `internal/watch/` | M | B1, A0 |
| B3 | loadout-words-ui | the word picker, Learn button, number choices | `internal/watch/web/loadout.*` | M | B2 |
| S1 | loadout-survival | the survival sheet as sliders | `internal/watch/` | M | after B, own decision |
| X1 | loadout-presets-file | presets leave `profiles.json` for `data/loadouts/presets/`; bands, buffs, aura, avoid deleted from the profile type | `data/loadouts/presets/`, `internal/combat/classdata*` | M | L7, C1 to C3 |

**v1, the smallest shippable slice (amended: see the amendment): the Paladin demo build, cards P0, L1, L2, L4, L5, P1, P2** (L0 only for the rows the Paladin needs). Nothing else is promised until it is proven completely. The former four-class slice is kept below as a later wave, unchanged except that it follows P3:

> Former slice L1, L2, L4, L5: (about three agent days in sequence, U). It covers the four classes whose play is the slot list today: Sorceress, Paladin, Barbarian, Amazon; 80 rows with a driver of 137 (V computed: 17, 26, 11, 26). Of those, 70 are slottable on a generic driver path (V computed: rows with a use block in the melee, missile, nova, buff and aura tuples, plus Teleport on the move lane), 4 are point-aimed and run on the tuple default (cast at the target's cell) until the aim rows leave their dark knob, 2 are Amazon summons (ceiling until C-cards) and 4 are the Amazon rows without a use block. U: that the Amazon, which only had short smoke runs (S docs/capabilities.md), plays acceptably on those paths; the zoo and `loadout.own-list-plays` are its first real test. Necromancer, Druid and Assassin show their example read-only with the ceiling line. L3 (preview) and L8 follow at once and do not gate the slice; L0 runs in parallel as the one owner of the table.

Order after the demo slice (amended: see the amendment): P3 (Sorceress tuples), then L3, L8, L0, L6, L7, then the four-class wave, then C1 (the Necromancer is the next class by ADR 0020 item 4), B1 to B3 after A0 (Q1 to Q3 are answered), C2, C3, S1, X1.

## 10. Risks

| risk | likelihood | what limits it |
|---|---|---|
| A faithful hero on a bad list dies more, and the death rule or a gate reads it as a bot defect | certain for some players | gates, soaks and baselines run on `follow: example` and the run record carries the loadout; sandbox death autopsies print the loadout origin (`own`, `example`, `auto`) so triage can tell a player choice from a regression |
| The three-lane model confuses | medium | the page draws the lanes; the preview shows them firing; the node tests pin the wording; the owner's report is the feel check |
| The preview is taken as a prediction | medium | the open-loop sentence on the page; no outcome numbers in the preview at all |
| Experimental drivers behave badly under orders no profile ever gave (a nova as the only attack, a point spell as slot 1) | high at first | the zoo; the breaker; the plain attack floor; demotion storms feed quirk flags |
| Tuple evidence hides a per-skill engine deviation on d2d (two skills of one tuple, one broken in the fork) | medium | the quirk flag; the breaker catches it in play; ADR 0023 differentials stay the fidelity answer, the tuple row is not one |
| Words grow into a programming language | medium | words only narrow, one conjunction, no OR, no nesting, a closed table; a new word is a card with a predicate, never a free expression |
| Gold prices trivial or punishing | certain until simulated | all prices are data and U; sealed phrases keep working, so a wrong price never costs play |
| Two sources of truth creep back (profile bands edited by hand next to preset files) | medium | the adapter is the only preset writer until X1; X1 deletes the fields |
| Scope creep toward "per-boss loadouts" and target priorities | medium | non-goals of 3.1 |
| The side-loop classes wait a long time and their players see a ceiling | medium | C1 is next in line; the ceiling line is honest; their examples still show sealed words and the preview |

## 11. Proposed text for the guarded files (not written here, per the guard rule)

- `docs/decisions.md`, one line: "2026-11-28 (user): the cast order of a hero is its combat loadout (`didle.loadout/1`): an ordered slot list the player owns, first applicable slot fires, profiles are presets, Auto is the planner's derivation, bad builds are allowed, survival is not in the loadout; design docs/design/combat-loadout-2026-11-28.md."
- ADR 0020, an amendment line: the "one confirmation for attack skills" on unsupported skills is replaced by the editor's plain "not supported yet"; viability and unplayed hints are off by default.
- ADR 0029, Q2 is YES (amended: see the amendment; card A0): the payment purpose widens from "a vault cost" to "a player-paid management cost on an explicit player order" (respec and words), same guard rails.
- GLOSSARY: loadout, slot, lane, word, sealed phrase, example build, fight tape. None of these terms exists there today (U: not checked line by line).

## 12. Open questions for the user (none blocks v1; the default is what the cards assume; Q1, Q2, Q3, Q6 ANSWERED 2026-11-28)

| # | question | recommended default |
|---|---|---|
| Q1 | Progression shape for words: O1 gold shop, O2 earned by play, O3 reveal by play then gold, O4 slots by level | **ANSWERED: O3**, first word free at its reveal. (was: **O3**, first word free) |
| Q2 | May gold pay for a word through the stash-gold payment (widening ADR 0029 to "player-paid management costs", which the gold respec also needs)? | **ANSWERED: yes** (card A0 widens ADR 0029). (was: **Yes**, same guard rails; nothing is built on it before B2) |
| Q3 | Is a learned word the account's or the hero's? | **ANSWERED: middle option**, reveal per hero, purchase per account. (was: **Account** (pay once, every hero writes with it)) |
| Q4 | Slot cap | **16**, not a progression gate |
| Q5 | When does the Loadout tab appear? The loot filter is hidden until earned | **From the start**, read-only on the example until the hero has two usable skills, then Make it mine lights up; no reveal ceremony, because the example is the tutorial |
| Q6 | Turn the expectation breaker on (mode 2) for every hero, or only where the loadout is own or Auto? | **ANSWERED: own or Auto only first**, all heroes after a week of sandbox logs without a false demotion; a demoted skill shows a plain note. (was: **Own or Auto only** in L2 (no change for heroes on their example); all heroes once a week of sandbox logs shows no false demotion) |
| Q7 | Which Sorceress profile is "the example"? | the one the default plan table selects |
| Q8 | Necromancer, Druid and Assassin in v1: read-only example with the line "Your hero follows its example for now", or hide Make it mine silently? | **Show the line**: it is an engineering ceiling like "not supported yet" |
| Q9 | A skill that costs life (the life-price rail): may the hero hold it back when hurt even though the player slotted it first? | **Yes**: it is survival, shown on the survival sheet; a later slider can set the line |
| Q10 | When a followed example changes in an update, does a following hero just change? | **Yes** (that is what following means); an own loadout is never touched |
| Q11 | "Advisor notes" (viability, unplayed): one account setting, default off | **Yes** |

## 13. What I could not verify

- Nothing here ran against a game or a lab slot; every "live" statement is S from the docs named.
- Whether `hotkeymap` works on a d2d build (the package says U); v1 avoids it by casting by skill id.
- Whether the currency consolidation (gold for management, Ether without new sinks) is an accepted decision or still a proposal.
- The web sources were read as search summaries, not page by page; the Final Fantasy XII and Dragon Age details differ by game version.
- That 70 slottable rows means 70 skills that play well: the count is of table rows with a driver, and no row has scenario evidence.
- The GLOSSARY and `docs/contracts/combat-loop.md` were not read line by line; the loop invariants are cited through the combat digest.
