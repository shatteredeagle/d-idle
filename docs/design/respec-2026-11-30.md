# The free Akara respec at build transitions (design, 2026-11-30)

> status: DESIGN only (card respecdesign). No code, no game run. Tags: **V** verified (how said), **S** secondary (snippet, forum, summary), **U** unverified or from memory. Target is classic 1.14d; D2R-only facts are marked `[D2R]`. Source: user decision 2026-11-30: the bot does ONE free respec per difficulty (Akara, after the Den of Evil quest) at each build's transition clvl, driven by plan data; where unclear, do what the original game does.

## 0. Summary

- The respec exists and is simple (section 1): one free reset per difficulty, earned by turning in Den of Evil, kept until used (it can be saved), resets ALL skill points and ALL stat points, costs no gold, is done at Akara in Act 1.
- The plan format already has a half-built slot for it (`respec` with `at_clvl` and `respend_pool`, parsed by `leveler.ParseBuild`, honoured by `TestBuildTablesConsistent`, ignored by the planner). The design extends that slot instead of adding a second mechanism (section 2).
- The planner is stateless (it counts what the hero owns against the table), so a respec is only: reset in the game, flip the active table, let the existing planner re-spend, all in one town visit (section 3).
- Only ONE of the seven default leveling builds has a ready target today: Sorceress fire to Blizzard at clvl 26. The other six either stay on their line (Druid, Barbarian, Necromancer, Amazon) or need a target table or a proven driver first (Paladin, Assassin) (section 4).
- Per the fast-lane rule (item 4 irreversible hero effect) the code ships DARK (knob default 0), with a per-build `enabled` flag as the second layer (section 5).
- Effort about 6 to 7 working days; main risks are a wasted token and the naked-stats window (section 6).

## 1. How the free respec works in 1.14d

| Fact | Tag | Source |
|---|---|---|
| Patch 1.13 notes: "Respecialization is now possible! Completing the 'Den of Evil' quest will now additionally reward 1 free respec which can be saved. Players who have already completed this quest should receive 1 free respec in Hell difficulty." | V | Wayback copy of the Patch 1.13 page, fetched 2026-11-30 (`https://web.archive.org/web/2022/https://diablo-archive.fandom.com/wiki/Patch_1.13_(Diablo_II)`) |
| The same page: "In addition to this extra respec, players are now also granted a free respec whenever they complete the Den of Evil quest." | V | same page |
| The repeatable respec is the Token of Absolution (four Hell boss essences), "only available on Battle.net". It does not exist for the offline hero this bot plays. | V (text) | same page |
| One free respec per difficulty (a Normal, a Nightmare and a Hell Den of Evil each pay one: "3 if you do all 3 difficulty levels"). | S | forum snippet on the 1.13 respec (GameFAQs thread surfaced by search 2026-11-30; the page itself blocked curl and the fetch tool, so the wording is the search snippet) |
| The quest log is per difficulty, so the reward is too. Our own data says the same for every quest reward ("once per difficulty", `quest-points.json`, card legitfacts). | V | `internal/plandata/quest-points.json` |
| The respec is a flag in quest slot 41 of the ACTIVE difficulty's quest log: Den reward claimed sets it open (bits 13 and 1), using it sets bit 0 and clears bit 1. Open means "unused", not "used". Stays open until used (the "can be saved" of the patch notes). | V (d2d reimplementation source read in the lab checkout on 2026-11-30, functions `said` (Den claim), the Respec command handler and `respec`; the reimplementation is traced from game.exe, it was not run against game.exe for this note) |
| Live: once the Den reward is paid, Akara's main menu gains a fourth line `Reset Stat/Skill Points`; the quest word 41 reads 0x2002, then 0x2001 after use. | V live (card TOWNFIX, i4, 2026-10-28, `docs/quest.md`) for the line and 0x2002; V live (lab d2d, 2026-12-04, `docs/probes/respec-verb-2026-12-04.md`) for 0x2001 after use; the earlier 0x8002 note was wrong |
| The line is shown only while the used bit is clear and the open bit is set. Hell special case: for a hero whose Den was done before 1.13, meeting Akara in Hell opens the token; the menu draw also shows the line in Hell with the open bit clear, but the command is ignored without the bit. | V (source) |
| UI: Akara menu line `Reset Stat/Skill Points` opens a small confirm menu (title string 0x2ba0, an `ok` line 0xd49, a `cancel` line 0xd48; `ok` sends the reset; the source's Yes/No wording was wrong). Exactly one confirm, no gold. | V live (lab d2d, 2026-12-04, `docs/probes/respec-verb-2026-12-04.md`: header, ok, cancel); the first line also V live earlier (docs/d2d-spike.md, "shown at clvl 8") |
| What resets: every skill level goes to 0 and returns to the unspent skill points (quest points included, the game does not tell them apart); every attribute goes back to the class base (charstats) and the difference returns to the unspent stat points (Lam Esen's +5 included); life, mana and stamina pools lose what the points gave. Level, XP, items, gold, quest state and mercenary are untouched. | V (source `respec`) |
| An already worn item whose Strength or Dexterity requirement is no longer met: kept on the body, bonuses inactive until the stat is back (the game's own rule). | U (memory of 1.10+ behaviour; d2d may differ; no run) |
| The mercenary has its own points (none; level-ups are automatic): no effect. | U |
| Left and right skill slots and hotkeys of an unlearned skill: dropped or reset by the game. | U; the leveler already rebinds after learning (`Options.Rebind`) so the flow rebinds after the re-spend either way |
| D2R: three respecs from the same quests plus Token of Absolution items, Akara's menu differs. | `[D2R]`, not used here |

What the bot can read (all V from code on main): `d2.Player.StatPoints`, `SkillPoints` (stats 4 and 5, `internal/d2/player.go`), `Skills` with base levels, `Leveler.BaseAttrs` (attributes without items), the quest word of slot 41 through the quest reader (`quest.RespecRow` is the pseudo quest the dialog adapter answers). Read-back after a reset has exact targets: unspent skill points = before + sum of base skill levels before; unspent stat points = before + sum(base attribute minus class start); every base skill level 0. Nothing here needs a memory write; the reset is a real UI action by the hero (ADR 0014 untouched, CRUTCH RULE fine: it is a player action, not a write).

## 2. Plan-data schema extension

### 2.1 Today (V, code)

`rawBuild.Respec` in `internal/leveler/build.go` reads `respec: {at_clvl, respend_pool:[{skill, points}]}` into `Build.Respec` and `Build.RespecPool` ("documentation, the planner ignores it"). The consistency test (`internal/plandata/consistency_test.go`) also reads `enabled` (absent means true) and, at the row where `at_clvl` equals the row's clvl, replaces the running skill totals by the pool before adding that row's skills. Every shipped table has `respec: {"enabled": false}` or `null`; two (Necromancer bone file, Paladin v2) carry a documented pool (U, "NOT implemented, rows do not depend on it").

### 2.2 Proposal (backwards compatible, additive keys only)

```json
"respec": {
  "enabled": true,
  "difficulty": "normal",
  "at_clvl": 26,
  "to": "sorceress_blizzard_endgame90",
  "respend_pool": [ {"skill": "Blizzard", "points": 1}, ... ],
  "stats": {"strength": 35, "dexterity": 0, "vitality": 80, "energy": 0},
  "why": "SP S1 and SG: Blizzard from clvl 24, the fire line carries to 25"
}
"respec_steps": [ { same shape, difficulty "nightmare" }, { ... "hell" } ]
```

- Old files: `respec` absent, null, `{"enabled":false}`, or `{at_clvl, respend_pool}` keep today's meaning (a documented pool, planner ignores unless `enabled` is true AND the new loader flag is on). New keys default: `difficulty` = `"normal"`, `to` empty, `stats` empty.
- `difficulty`: `normal`, `nightmare`, `hell`, or `first`. `first` means "the token of whichever difficulty the hero is in when the hero reaches `at_clvl`" and is the right value for transitions at 30 or later where the hero may already have left Normal. A fixed difficulty whose time has passed (the hero is in a later difficulty, or the token was used) is marked MISSED in the hero file and never moved to another difficulty's token: one token per difficulty is the user's rule.
- `to`: name of the table that is active from the respec on (rows after `at_clvl` come from it; rows after `at_clvl` in the source table are dead). Must be the same class (`ErrWrongClass` path). The allocation to reach right after the reset is `respend_pool` when present, otherwise the cumulative skills and attributes of `to` up to `at_clvl` (the existing planner already computes exactly that from the rows). Reason for both: V `sorceress_blizzard_endgame90` through clvl 26 holds Ice Blast 12 and Glacial Spike 5 and NO Blizzard (cumulative read 2026-11-30), so a from-clvl-2 endgame table is not a good post-respec pool; the authored `respend_pool` wins where it exists.
- `respend_pool` and `stats` are TOTALS after the reset at `at_clvl` (the points the hero will have spent once the re-spend is done, skills by skills.txt name, attributes as base values), so a human can read them as the answer to "what does the hero look like at the end of the visit". Skills must satisfy the Skills.txt level and prerequisite rules at `at_clvl` (skills are never locked by quests, 2026-11-30 decision), and the totals must equal the points the hero will own: `(at_clvl - 1)` level points plus the quest points of that difficulty already granted at that level (the data cannot know which, so the test allows `[level points, level points + granted-by-clvl]`; unspent surplus is banked by the planner as today).
- `respec_steps` is the list form for a second and third token. Rule: a file has `respec` OR `respec_steps` OR neither; `respec` alone is read as one step. At most one step per difficulty (loader error otherwise, `ErrRespecDuplicate`).
- Build struct: `Respec int`, `RespecPool` stay (compatibility); add `RespecSteps []RespecStep` (`Difficulty`, `AtClvl`, `To`, `Pool`, `Stats`, `Enabled`, `Why`). `Build.Respec` is kept equal to the first step's clvl so `class_test.go` keeps passing.
- Selection: `ResolveBuild`/`SelectBuild` stay as they are; the active-table switch is hero state (section 3.3), not a data pointer in the config, so `levelerBuild` config and the Points page lock keep naming the SOURCE table.

### 2.3 Consistency, export and import

- `TestBuildTablesConsistent` gets a respec leg: for each enabled step, (a) `to` exists, same class, has rows through `at_clvl`; (b) the pool or derived allocation is legal at `at_clvl` (reqlevel and prerequisites against skills.txt, same helper as the row check); (c) the point total matches the accounting above; (d) every skill with `delivery.driver` `none` in `data/capabilities/capabilities.json` and points in the pool is listed as a finding in the existing ratchet file (`data/build-cap-ratchet.json`), so the gap is visible and cannot grow silently; (e) a step with `enabled: true` whose `to` table's main attack has driver `none` fails (an enabled respec into a build the bot cannot play is a bug). The existing pool-replaces-totals code in the test already covers the old shape; the new code resolves `to` through `plandata`.
- `TestNormalTablesSpendEveryQuestPoint` counts quest points per table up to clvl 30. For a source table with an enabled Normal step before 30, the effective total is source rows up to `at_clvl - 1` plus the target's from `at_clvl`; the test needs a helper `EffectiveRows(table)` so the "29 level points by clvl 30" and "quest points paid" invariants hold for the path the hero really takes. A table with no enabled step is unchanged.
- `TestExportImportIdentity` (`internal/buildfile`): the shared build file has `Skills`, `Stats`, `Quest` and no respec, and `ImportPlan` writes none. Recommendation: export the SOURCE table rows only and drop respec steps from shared files in v1 (a `to` names a local table and is not portable); `ExportPlan` returns a `Notes` entry "respec step not exported" so the loss is visible, and a new test `TestExportDropsRespecNamed` pins it. The identity test is then unchanged because both sides drop the same field. If the user later wants shared respec steps the file gets an optional `respec` object and unknown `to` becomes an import problem (same path as an unknown skill).
- Catalog (`build-catalog.json`): the `fromLevel` handoff stays for no-respec endgame tables. A table with an enabled step must not also hand off at 30 (the allocator follows the active table, section 3.3); `TestCatalogHandoffNoDoubleSwitch` checks that no catalog build lists a `fromLevel` table that is also the `to` of an enabled step of an earlier table.

## 3. The flow

### 3.1 Trigger (a town chore, not a leveler rule)

New town step `respecStep` next to `claimStep` in the town branch of the goal loop (`internal/bot/goal.go`), after the claim (the claim may open the token) and before shopping. Preconditions, all read from memory, evaluated once per town arrival:

1. the active table (hero state) has an enabled step with matching `difficulty` (or `first`), `clvl >= at_clvl`, step not DONE or MISSED in `<hero>.points.json`;
2. token open: quest word 41 of the active difficulty reads open (bit 1 set, bit 0 clear). If the quest reader is unavailable, fall back to "the fourth Akara line is present" (the dialog adapter already models it; `RespecRow` answered by the menu probe). Never infer the token from the clvl or from "Den done";
3. calm: in town, no hostile near, no corpse to fetch, no fight lock, not busy (same guards as `claimStep` and `Leveler.busy`);
4. the knob `leveler.respec` is 1 (section 5) and the hero's follow state allows it (3.6);
5. Akara is reachable: Act 1 town. From Act 2 or Act 3 the trip is two NPC rides (V source: Warriv's and Meshif's return rides exist in the reimplementation; docs/d2d-probes.md section 5 lists "go west"); from Act 4 and Act 5 no return ride is verified (U), so the step waits for the next visit in Acts 1 to 3 and, if the hero's difficulty ends first, becomes MISSED with a log line.

### 3.2 Step by step (one town visit)

1. Write the intent: `<hero>.points.json` gets `respecIntent {difficulty, atClvl, to, table, phase:"reset", at: <clock>}` BEFORE any click (atomic write, same file and writer as the build lock). Log `respec: start ...`. Evidence line for the canary: `respec: reset done` and `respec: spent ... table <to>`.
2. Snapshot the baseline: unspent skill and stat points, base skill levels, `BaseAttrs`, class, clvl, worn gear requirements (Str and Dex needed by each worn item, from the same source `WornReq` uses in `cmd/d2bot`).
3. Walk to Akara (`town.OpenForTest`-style open, no new click recipe): pick the line `Reset Stat/Skill Points` through `quest.Menus` with `RespecRow` true (the menu is then 4 lines; `town.pickEntry` already tries +-15 px and the claim code retries with the other line count, 3 attempts). Pick `ok` in the confirm menu (V live 2026-12-04). The click is verified by read-back, not by the click.
4. Read back (poll up to ~3 s, then once more after 10 s): every base skill level 0, unspent skill points equal the expected value, unspent stat points equal the expected value, word 41 now used. Any mismatch: section 3.4.
5. Set `phase:"spend"`. Spend in one uninterrupted pass, stats first for gear: raise each attribute to `max(worn requirement, floor, first-row need)` (the leveler's `Floor`/`NeedStats` machinery), then skills by the target allocation, then the remaining stat points by the target table. Use the point verbs (ADR 0021, `verbStat`/`verbSkill`) when the fork has them, panel clicks otherwise. The current `Do` loop stops after 4 rounds and skips on `busy`; the respec pass loops until no point is planned or a hard stop (cap about 400 actions, 8 minutes), because a clvl 26 reset returns about 125 stat and 27 skill points.
6. Rebind hotkeys (`Options.Rebind`), then re-run the gear check (`playerequip`: anything now inactive is re-evaluated by the existing equip flow; no new rule).
7. Final read-back: unspent points zero (or banked with a recorded reason, never silently), main skills of `to` present, `phase:"done"`, table switched (3.3). Clear the intent. Log `respec: done difficulty .. clvl .. table ..`.
8. Leave town normally. Total expected time under 10 minutes live; the hero is in town for all of it.

### 3.3 Which table follows (hero state, restart-safe)

`<hero>.points.json` gains additive fields (old readers ignore them): `activeTable` (empty = the configured or locked source table), `respecs` stays the PAID gold-respec counter (docs/autoalloc.md) and is not touched; new `freeRespecs {normal, nightmare, hell}` each `unused|done|missed` plus `respecIntent` above. Everything that picks a table (`Leveler.buildFor`, the allocator's `AutoAllocOnce`, the Points page preview) resolves `activeTable` first. A locked build (autoalloc) keeps `locked` true and `build` equal to the source name so the lock card still reads true; the allocator follows `activeTable`; the lock is NOT cleared and no gold is charged (the free respec is the game's own, not the d.idle gold respec of ADR 0029 widened 2026-11-28). The gold respec stays the way to change builds after this one.

Restart safety: the planner is stateless over the hero's points (`Have`), so a crash after the reset needs only `activeTable` and the intent. On start: intent present and word 41 used means resume at phase spend with the table from the intent; intent present and token still open means the reset never happened, retry from step 3 (counts as an attempt); no intent and `activeTable` empty is the normal state.

### 3.4 Failure and retry cases

| Case | What happens |
|---|---|
| Token closed (Den not done, reward not claimed, already used) | Not an error. Log `respec: token not open` once per town arrival at debug, remember per difficulty; claim first if the Den word says reward pending (`claimStep` runs before); re-check after each Den claim. Never click Akara's line blind. |
| Den done but quest word unreadable | Fall back to menu-line probe (4 lines). Line absent: treat as closed. |
| Quest not done in this difficulty (a fresh Nightmare) | Step waits; in Nightmare the Den has to be done again (V `quest-points.json`, once per difficulty); the quest board already schedules it, this chore only reads. |
| Hero died before or during the trip | Normal death flow wins (corpse run, recovery); the chore re-evaluates on the next calm town arrival. No state was changed before step 3. |
| Died or game lost AFTER the reset, before the spend | Impossible to lose points (the points are unspent in the save). On restart the intent resumes the spend; if the hero is in the field with unspent points the leveler's own `Pending` spending covers it, and since `activeTable` is already set it spends toward the target. The danger is only the naked-stats window: gear inactive if requirements fail (U) until the spend runs, so the resume goes to town first (existing town return) and spends before fighting. |
| Menu line not there or click missed | Same retry as the Den claim: 3 attempts with the other line count, dialog reset between, then a 5 minute backoff (`claimSkipUntil` style) and at most 3 backoffs per difficulty, then MISSED with a Needs-you row `respec did not work`. |
| Read-back says nothing changed after Yes | Count an attempt; the token bit still open means no harm done; retry per the row above. |
| Read-back says the reset happened but amounts differ from the expectation | Trust the game: record both numbers, continue the spend from what the hero owns (the planner is stateless), and log `respec: readback off`. A big mismatch (more than 5 points) pauses the leveler with the reason and raises Needs-you, because it means d2d and game.exe disagree on the reset. |
| Spend fails (`ErrSkillMismatch`, refused skill, panel error) | Existing leveler pause path; unspent points stay banked; Needs-you shows "N points waiting"; the hero does NOT leave town to fight with a half-spent build: the goal loop holds in town until the spend is done or the player takes over (`respec spend incomplete`). |
| Mercenary dead or alive | Irrelevant to the reset. Do the merc revive and shop chores after the respec (so the gold priority is unchanged), but the respec runs before the first field trip. A Rogue or Act 2 mercenary keeps its own aura. |
| Gold | None needed (V source: no gold check). The chore must not be blocked by `resource.reserveGold` logic. |
| Hostile in town / town attacked | Pause the chore at the next safe point; the reset itself is one command, the spend can wait. |
| Difficulty changed during the wait (hero left Normal) | Step MISSED for that difficulty (one token per difficulty); the Normal token cannot be used from Nightmare (V source reads the active difficulty's quest log). Returning to a Normal game to use it is NOT proposed (decision D2). |
| Player pressed `+` or used Akara by hand | The planner is stateless and counts what is owned; if the hero reset by hand (word 41 used, hard points 0) the intent logic treats it as done and flips the table (same recommendation as docs/design/autoalloc-and-currencies-2026-11-21.md section 2 for the external respec). |

### 3.5 Agency (ADR 0020)

Current truth says "respec proposed by the hero". The user's 2026-11-30 decision makes the bot do it from plan data. Reconcile: automatic only when the hero follows a locked build with Auto-spend on; when Auto-spend is paused, or the hero follows no locked build (points banked for the player), the chore does not act and raises a Needs-you row "Respec available: reset to <to> at clvl N? (free)" with a yes/no answer (the answer path of the quest board, no new UI). This keeps the "player spends every point" line true for players who want it and gives the idle product its automation. This is decision D4; the doc assumes the recommendation.

## 4. Which builds benefit (default leveling builds of `build-catalog-2026-11-30.md`)

Driver column: `delivery.driver` in `data/capabilities/capabilities.json` on main (V, read 2026-11-30; `none` means the combat engine cannot cast it). Proven means a row in `data/capabilities/proven.json`: none of the later skills has one. Transition clvl comes from the catalog's "Respec" and "Online at" columns, which are community numbers (S, D2R-era guides, skill trees equal 1.14d).

| Class | Default leveling | Later stage and source | Target table today | Main skill drivers | Proposed `at_clvl`, token | Enable now? |
|---|---|---|---|---|---|---|
| Sorceress | Fire Bolt then Fire Ball (`sorceress_fire_normal30`) | Blizzard, respec 24 to 26 (SP S1, SG) | `sorceress_blizzard_endgame90` exists but is a from-clvl-2 table (no Blizzard through 26, see 2.2): author a `respend_pool` | Blizzard attack; Frozen Orb none (only the later stage) | 26, Normal | YES (the only ready one; fire carries to 25 so no gap; needs a Static Field point for cold immunes, U) |
| Paladin | Zealot (`paladin-zealot-lite` is the nearest table) | Hammerdin, community respec 18 to 19 | `paladin_hammerdin_endgame90` | Blessed Hammer attack but never measured live ("proof row RED"); Charge none (Holy Shield prerequisite, one point) | 24, Normal (U: later than the community 18 to 19 so Concentration, Vigor and mana are in reach; the earlier clvl is the alternative) | NO until a Blessed Hammer proof row exists; author the data disabled |
| Necromancer | Teeth then Bone Spear (`necromancer_leveling_normal30`) | Bone Prison, Wall, Spirit, CE at 27 to 28, or Poison Nova at 30 | none (shipped endgame is the Summoner) | Bone Prison none, Bone Spirit none, Bone Wall none; Poison Nova attack | none | NO: needs a Bone or Poison Nova target table; nothing ran live for this class |
| Druid | Fire: Firestorm then Eruption | Tornado and Hurricane at clvl 45 | `druid_tornado_endgame90` | Tornado none, Hurricane none | none | NO: stay Fire; revisit when Tornado has a driver |
| Amazon | Fire Arrow then Exploding Arrow bow | Javazon (Lightning Fury, Charged Strike) at 35 to 38 | none (shipped endgame is Multiple Shot, the bow line, which needs no respec) | Lightning Fury and Charged Strike attack | 36, `first` (a Normal or Nightmare token) | NO: needs a Javazon endgame table (ammo and repair rules open) |
| Assassin | Wake of Fire and Fire Blast | Lightning plus Death Sentry, respec 36 to 38 | `assassin_sentry_endgame90` | Lightning Sentry, Death Sentry attack, tier experimental, trap placement open | 36, `first` | NO until a sentry proof row; data authored disabled |
| Barbarian | Bash and Double Swing, Frenzy from 24 | Frenzy needs no respec; War Cry at 30 (optional) | `barbarian_warcry_endgame90` | Frenzy, War Cry attack; Battle Command none | 30, `first` (optional) | NO: no gain shown over Frenzy without a measurement; keep disabled |

So: Sorceress ships enabled; Paladin, Assassin and Barbarian get authored-but-disabled rows (one data PR each, flipped when their proof exists); Necromancer, Druid and Amazon wait for a target table or a driver. Nightmare and Hell steps are authored for nobody now; the schema is ready. Open U: how soon the bot reaches Nightmare at all (no Nightmare campaign has run, `docs/design/difficulty-transition-2026-11-27.md`), so `first` keeps late transitions honest.

The default-build changes (Sorceress cold to fire, Paladin Hammer to Zealot, Necromancer Summoner to Bone) belong to the catalog card, not here; this design only needs the source table to be the leveling line.

## 5. Tests, dark launch, ship lane

### 5.1 Tests (offline first, two classes)

- Schema: `TestRespecStepParse` (old shapes unchanged: `null`, `{enabled:false}`, `{at_clvl,pool}`; new keys; both `respec` and `respec_steps` rejected; duplicate difficulty rejected), run over Sorceress and Paladin files.
- Data: the new consistency leg of `TestBuildTablesConsistent` and `EffectiveRows` for `TestNormalTablesSpendEveryQuestPoint` (2.3), the ratchet entries for driver `none` targets, `TestCatalogHandoffNoDoubleSwitch`, `TestExportDropsRespecNamed`.
- Planner (`internal/leveler`): table-driven with a hand-built `Have` after a reset (skills 0, stat points full) for Sorceress fire to Blizzard and Paladin zealot to hammerdin: the plan reproduces `respend_pool` and `stats`, stats raise the worn requirement first, quest-tagged entries are bought only while the quest points exist.
- Town flow (`internal/town`, `cmd/d2bot` dialog adapter, `mem.Fake`): states token open, token used, line absent, confirm menu missed once, read-back mismatch; assert 4-line menu offsets, 3 attempts then backoff, idempotence (a second call after DONE does nothing), and that the click order never picks Yes without the line.
- Bot loop (`internal/bot`): `respecStep` runs after `claimStep` and before shopping, not when busy, not with a corpse, not in Act 4 or 5, not twice per difficulty; intent resume after a simulated restart (phase spend with token used).
- Points store: `activeTable` and `freeRespecs` round-trip, old file reads clean, the lock card still names the source, `respecs` (gold) untouched.
- Proving Ground (night window rules apply): `respec.sorceress-fire-to-blizzard` and `respec.paladin-zealot-to-hammerdin-disabled` (asserts NOTHING happens while `enabled` is false). Setup raises clvl and opens the token by SETUP write on a created CHEATED throwaway hero (declared, `docs/probes/test-characters.md`); the respec itself must be pure UI. A scenario cannot prove behaviour of that hero ("results from CHEATED characters test mechanics only"), so the first play-proof uses a played-clone or lab-played hero per `docs/process/test-heroes.md`. Assertions: skills reset, points spent to the target, `writes after start` for gameplay state 0 apart from the declared setup.
- Live checklist (U until run, one hidden instance): menu shows the line only with the token open; confirm menu strings; word 41 transitions; stat read-back numbers equal the model; inactive-gear behaviour after the reset; hotkey state; Hell line without the open bit; return rides from Act 2 and 3.

### 5.2 Dark launch and ship lane

Recommendation: `ship: dark` for the code card. Reason from `docs/process/fast-lane.md`: item 4 (an irreversible hero effect, "no new spend of ... respec, stat or skill points") and the data-schema change (item 3: an older build cannot read `activeTable`; it would ignore the key and keep spending toward the SOURCE table, which is a wrong but not corrupting state). Concretely:

- Knob `leveler.respec` (int 0/1, default 0), description starts `[dark-launch]`; ledger row `data/darklaunch/leveler.respec.json` (fields as `agency.autoAlloc.json`): `why_off` "irreversible hero reset; token is used once per difficulty", `enable_criteria` "unit and Proving Ground scenarios green on Sorceress and Paladin; one lab run on a played-clone hero with the read-back numbers matching section 1; owner go", `owner` owner, `review_by` set at the card.
- Second layer: each table's `respec.enabled`; only the Sorceress row is true at the first flip.
- This card (the design doc) is `ship: on`: docs only.

## 6. Effort, risks, decisions

### 6.1 Effort (working days, one agent, offline until 6.1.f)

a) schema, loader, `Build.RespecSteps`, consistency and export tests: 1.5. b) hero state (`activeTable`, intent, `freeRespecs`), table resolution in the leveler, allocator and Points page: 1.5. c) `respecStep` chore, dialog adapter confirm menu, read-back, retry and backoff: 1.5. d) the post-reset spend pass (stats-first for gear, long pass, rebind), planner tests: 1. e) data for Sorceress (pool, stats) plus disabled rows for Paladin, Assassin, Barbarian: 0.5. f) Proving Ground scenarios on two classes plus the live checklist run in the night window: 1.5. Total about 7 days; a first useful slice (a to e, Sorceress, dark) is about 5.

### 6.2 Risks, ranked

1. A wasted or wrong token: the reset is irreversible and only one per difficulty. Mitigation: token read from the quest word, intent record, read-back, `enabled` per build, dark knob, target legality tests. Without a gold respec the build stays wrong for the rest of the difficulty; with the vault gold respec (ADR 0029 widened) it is recoverable at a price.
2. The naked-stats window: gear requirements and the first fight with a half-spent hero; U on what the game does with inactive items. Mitigation: stats first to the worn requirements, one uninterrupted pass in town, hold in town until done.
3. Token state or UI differs between d2d and game.exe (Hell line; the confirm menu and the word after use are now V live, 0x2001 and ok/cancel): sources are source reading, not live. Mitigation: read-back is the truth; the live checklist in 5.1 runs before the flip.
4. The target allocation is bad (the Sorceress endgame table shows the problem): the authored pool must be reviewed by the SME agent before `enabled` flips. A wrong pool is risk 1.
5. Reaching Act 1 from the hero's current act (Act 4 and 5 unverified): the step may sit unused until MISSED. Mitigation: only Normal transitions up to clvl 30 matter now, the hero is normally in Acts 1 to 3.
6. Combat gap after the switch: the new line needs drivers (Blizzard attack exists, no live proof; Hammer RED): the flip waits for proof rows, as the table in section 4 says.
7. Spend duration and click failures for about 150 points (verb path preferred, panel clicks slow and error-prone).
8. Interaction with the build lock, the allocator and the catalog handoff (double switch): covered by 2.3 and 3.3 tests.

### 6.3 Decisions for the user (each with a recommendation)

- **D1. One respec per difficulty, any difficulty.** Do Nightmare and Hell steps exist in the data now? Recommendation: yes in the schema, none authored until a build needs it (the Normal step is the only one now).
- **D2. A missed token.** If the hero is already in Nightmare when it reaches the transition clvl, the Normal token is gone and the Nightmare token is only used by an explicit `first` or `nightmare` step. Do we ever send the hero back to a Normal game to spend a saved token? Recommendation: no (cost: a whole new game and a Normal run for one reset, and the user's "one per difficulty at the transition" reads as in-place).
- **D3. Ship lane.** Recommendation: dark knob plus per-build `enabled`, first flip Sorceress after the Proving Ground and one lab run (section 5.2). The alternative, ship on, conflicts with fast-lane item 4.
- **D4. Agency.** Automatic only with a locked build and Auto-spend on; otherwise a Needs-you question. This amends the "respec proposed by the hero" line in ADR 0020 only in the automatic case. Recommendation: accept; the ADR text change is the coordinator's or your own grill session's, not an agent's.
- **D5. Who is enabled first.** Recommendation: Sorceress only; Paladin, Assassin and Barbarian authored disabled until their main skill has a proof row; Necromancer, Druid and Amazon get nothing until a target table or driver exists.
- **D6. Paladin clvl.** 24 (this design) or the community 18 to 19. Recommendation: 24, because the Hammer line is thin before Concentration and Vigor; revisit with a measurement. Disabled anyway today.
- **D7. Relationship to the gold respec.** The free token and the d.idle gold respec stay separate counters; the first free respec of `respec.firstFree` is NOT replaced by the Akara token. Recommendation: keep them separate so the gold price curve is not shifted by a free game feature. DECIDED 2026-11-30 (user): separate counters, a gold respec is allowed; its gate and price are proposed in section 8.
- **D8. Hero state in the save file.** `activeTable`, `freeRespecs` and the intent live in `<hero>.points.json` (additive keys). Recommendation: yes; the alternative is the quest board's stored runs (ADR 0025), which would also work but couples the chore to the board.

### Decision log (user, 2026-11-30)

- **D2 = never go back.** A missed Normal token is gone; the hero is never sent back to a Normal game to spend it.
- **D3 = ship ON, not dark.** The user chose this against the coordinator's dark recommendation. `docs/process/fast-lane.md` lists respec as a risky change that normally ships dark; this is a user exception. The per-build `enabled` flag stays, so only builds with a proven driver get a respec row.
- **D4 = automatic only with a locked build and Auto-spend on; free respec once per difficulty.** Otherwise a Needs-you question.

## 7. Dead ends and gaps (so nobody repeats them)

- The 1.14d original text for the per-difficulty rule was not read: Fandom, GameFAQs and Arreat Summit pages are blocked or gone from the Wayback copy (two Arreat Summit URLs returned no mention); the per-difficulty claim rests on the forum snippet (S) plus our own quest source (V). The mechanism (slot 41 of the active difficulty's quest log) is V from source, which supports it.
- Nothing about the confirm menu, inactive gear or hotkeys was observed live.
- `docs/quest.md` still says "Open U: whether the free respec row disappears after use": the source answers yes (line hidden once the used bit is set), still not seen live.

## 8. Addendum: the gold respec, no unlock gate (cards respecgold, respecgate2, 2026-11-30)

> status: gate DECIDED 2026-11-30 (none, see 8.1); the rest is a PROPOSAL for the user (decision D7 follow-up). Tags V/S/U as above. No code, no ADR text (the coordinator or the grill session writes those). Source: user decision 2026-11-30 (D7): besides the free Den token, a GOLD respec with its own counter. The gold respec is not new design: the price model, the `respec.*` knobs and the sequence exist (V `docs/design/autoalloc-and-currencies-2026-11-21.md` section 2, `internal/points/autoalloc.go` `RespecPrice`, `docs/knobs.md` "respec.*"; the pay button says "coming soon", fork verb `cmd respec` not built, U). What is new is the gate: it goes beyond vanilla (vanilla offline has only the Den tokens), so by the principle "friction-free is earned" (V `docs/diffready.md`, `docs/design/loot-vault-player-agency-2026-11-28.md`) it must be earned, not on from the first session.

### 8.1 Gate: none (user decision 2026-11-30)

DECIDED: the gold respec has NO unlock gate. User: "wrong kind of friction". It is available whenever D4 holds (locked build and Auto-spend on) and a gold price is affordable from the stash. The earlier proposal, an account unlock `goldrespec` (token used or Andariel killed), is REJECTED; so are the rune-priced and tally-priced unlock variants (8.5). No `ui` ladder entry, no `respec_token_used` emitter, no unlock check on the order. The only refusals are the price rules of 8.2 (stash gold only, reserve kept). Never silent still holds for the payment itself (a log line and a Needs-you or desk row), view and pay desk only.

### 8.2 Cost curve

Reuse the existing model unchanged: `price = clamp(minGold, maxGold, baseGold + perLevel x clvl) x (1 + perRespecPct/100 x paid)`, stash gold only, never the purse (V ADR 0029 widened, `decisions.md`). The placeholder numbers (V in `docs/knobs.md`, PLACEHOLDER by design): base 500, per level 250, +50 percent per paid respec, min 1,000, max 100,000, `respec.firstFree` 0.

| clvl | first paid (V arithmetic of the placeholders) | second | third |
|---|---|---|---|
| 26 | 7,000 | 10,500 | 14,000 |
| 30 | 8,000 | 12,000 | 16,000 |
| 45 | 11,750 | 17,625 | 23,500 |
| 60 | 15,500 | 23,250 | 31,000 |
| 85 | 21,750 | 32,625 | 43,500 |

Anchors from data tables (so the curve is judged against income, not in a vacuum):
- Gold per plain kill = 0.131 x (3.5 x monster level - 0.5) (V `internal/data/supply.go` `GoldPileMean`, factor from `docs/botsupply.md`). At monster level 26: 11.9 gold; 45: 20.6; 70: 32.0 (V arithmetic). The 7,000 price at clvl 26 is therefore about 590 plain kills of gold (V arithmetic), about 340 kills at the clvl 45 price.
- Measured early income is 86 gold/h from piles and about 170 gold/h with sales in Normal, with most of it spent on town portals and potions (V `docs/d2d-xp-gap.md`, `docs/d2d-economy.md`; a clvl 4 to 6 d2d soak, NOT clvl 26). Income at clvl 26 and above: UNVERIFIED, nobody measured it. The hours-per-respec target ("a meta purchase every few hours, never faster than the kit gold needs", `autoalloc-and-currencies` section 4) cannot be checked until the simulator card (C13) has a stash-gold-per-hour number.
- Stash gold cap 2,500,000 (U, `docs/basics-audit.md` E4): the maximum price is far below it (V).
- The price line already refuses when the order would starve the bot's own reserve (`resource.reserveGold` plus the minimal kit, V `autoalloc-and-currencies` section 4; `BotReserve` path of the vault shop, V `docs/vault.md`).

Recommendations: keep the formula; keep `respec.firstFree` at 0 (the free token is the "first cheap one", so no second free one); no per-difficulty term, because gold per kill already rises with monster level (31 gold per kill in Hell Blood Moor, V `docs/botsupply.md`) and the clvl term follows the hero; the numbers stay placeholders until the C13 simulator run (the user said numbers are not decided, V 2026-11-21).

### 8.3 Counter rules

- Two counters in `<hero>.points.json`, never merged: `freeRespecs {normal,nightmare,hell}` (section 3.3, the game's token) and `respecs` (PAID gold respecs, today's field, drives the escalation). A free token never raises `respecs` and a gold respec never touches `freeRespecs` or word 41 (V design D7 and 3.3).
- Per hero, persistent with the save file (atomic write, survives restart, V store). Not reset by a difficulty change (the escalation is "every respec THIS hero already paid for"); a new hero starts at 0; a retired hero's count does not carry (U, no legacy rule exists).
- Order of use is the player's: the bot never spends gold on a reset while a free token is open and a free step exists for that table (the free one is first, same table); the Needs-you row says so.
- Idempotent by order id; the payment is booked before the fork verb and refunded by replay-until-done rules, not by a second charge (V sequence, section 2 of the 2026-11-21 design).
- Never in a measured run (`D2BOT_RUN`) and never mid-fight (V same sequence); a gold respec is a SETUP-class player action, not a cheat, because it is a player-ordered payment under ADR 0029 (U: the one amending paragraph is C4).
- No cap per hero (V recommendation 4 there); the escalation is the limit.

### 8.4 Interaction with D4 and D2

- D4 (locked build, Auto-spend on): a locked build changes only through a paid respec, and with no gate that exit is always open once the price is affordable, so a closed gate can no longer wedge a locked build. The only wedge left is an unaffordable price; the external-respec detection of 2026-11-21 open question 2 (V recommended, built?: U) should still ship first, so a hero that was reset by hand at Akara does not keep a stale lock.
- After a gold respec: lock cleared, `respecs + 1`, `activeTable` cleared back to "choose again" (V section 3.3 says the gold respec is how builds change after the free step); the player (or Auto-spend with a new locked pick) chooses the next table. The planner stays stateless, so nothing else needs migrating.
- Auto-spend ON and automatic respec: the BOT never starts a gold respec by itself (the free step is automatic only for a locked build, D4; money is the player's order). A proposed gold respec may appear as a Needs-you row ("The plan says respec to X; costs P, stash S?") but never self-confirms. U: whether the user wants even the proposal; default no row.
- D2 (never go back to an earlier difficulty): a missed Normal token is never recovered by returning (V section 3.4). The gold respec is the replacement for that loss, in the current difficulty only, so it makes D2 cheaper to live with. It does not restore a token, does not touch quest word 41, and works at any act where the shop desk runs (no Akara trip: the reset is the fork verb, U).

### 8.5 Alternatives

| | What | Status |
|---|---|---|
| B (DECIDED 2026-11-30) | No unlock: gold respec on whenever D4 holds and the price is affordable; price is the only gate | Chosen by the user; nothing to build for a gate |
| A | Account unlock `goldrespec` by token used or Andariel killed | REJECTED (user: wrong kind of friction) |
| C | Rune-priced one-time unlock, then gold per use | REJECTED (same reason) |
| D | Tally-priced unlock (`tally_spend`) | REJECTED (same reason) |

Open for the user: whether a hero may ever hold more than one gold respec in flight (recommendation: no), and who writes the one ADR 0029 amending line (C4, coordinator). Also the status line of this section, the 8.2 cost curve and the 8.3 counters stand as written; only the gate changed.

## 9. Slice 1 status (card respec1, offline only, 2026-11-30)

User decisions: section 6, Decision log; D1 narrow schema. Out of scope and not built: the gold respec (D7, section 8), hero state in the save (D8).

- Data (V, `go test ./internal/plandata -run Respec`): `respec` or `respec_steps` with `enabled`, `difficulty` (normal, nightmare, hell; `first` is rejected in slice 1), `at_clvl`, `to`, `respend_pool` (level points only, exactly `at_clvl - 1`), `stats` (exactly 5 per level), `why`. Old shapes parse as before; a step acts only with an explicit `enabled: true` and a `to`. Shipped: `sorceress_fire_normal30` to `sorceress_blizzard_endgame90` at clvl 26, Normal. The quest-tagged points of the target up to `at_clvl` ride in the first row after the reset (`RespecStep.After`), so a quest not done yet never shifts later rows.
- Planner (V, unit tests): `Build.NextRespec(RespecState)` in `internal/leveler/respec.go` returns the step to run, the MISSED steps (hero already in a later difficulty, never moved to another token), and `Ask` when only the agency rule (locked build, Auto-spend on) fails.
- Second build: Paladin and the Blizzard endgame table have no enabled row and never act (`TestRespecOtherBuildsUnaffected`).
- Not built (slice 2): the Akara driver, the quest word 41 reader, `<hero>.points.json` fields (`activeTable`, `freeRespecs`, `respecIntent`), the town step, read-back, `EffectiveRows`, ratchet entries, export note.
- Slice 2 notes (review H1): the caller dedupes `Ask` per difficulty (one Needs-you row until answered), and records `freeRespecs[d] = "done"` when it reads the token used without having run the step (an external respec by hand). `Missed` repeats on every call until the caller records `missed`. Both are slice-2 acceptance criteria.

## 10. Slice 2 status (card respec2, offline only, 2026-11-30)

- Token reader (`internal/d2/respectoken.go`, fake-tested): `Reader.ReadRespecToken(serverUnit, diff)` reads quest word 41 of the active difficulty through the verified-live `ReadProgress` path (V live for the read path; the word VALUES are V live: 0x2002 open, 0x2001 used, lab d2d 2026-12-04). Open needs bits 13 and 1 with bits 0 and 15 clear; bit 0 or bit 15 reads USED (0x2001 is the measured used word; 0x8002 from the old note also counts as used); anything else is `TokenUnknown`. `RespecLineProbe` (fourth Akara menu line) is the interface for the live town step, not implemented.
- Hero file (`internal/points/respecstate.go`, `<hero>.points.json`, additive keys): `activeTable`, `freeRespecs{difficulty: done|missed}`, `respecIntent{difficulty, atClvl, to, table, phase reset|spend, at}`; `BeginRespec`, `ResetDone`, `CompleteRespec`, `MarkRespecMissed`, `ResumeRespec` (retry when the token is still open, spend when used or phase spend, wait when unknown). The paid counter `respecs` is untouched (D7: separate, no gold path built); a gold respec clears `activeTable` and the intent but keeps `freeRespecs`.
- Table resolution: `leveler.ResolveActive(src, active, class, load)` is the single path (empty active returns the source; an active table the source has no step for is an error). `Leveler.buildFor` (`Options.ActiveTable`), the allocator (`Config.Next` and `Config.OffBuild` now take `(build, active, p)`; the handoff is skipped while a target is active) and the Points page (`BuildView` OffBuild) all use it. Not wired yet: `Options.ActiveTable` in cmd/d2bot (the leveler spends nothing while a build is locked, and the respec acts only on a locked build).
- Not built (needs the lab): Akara click step and confirm menu, read-back, the town chore that calls `NextRespec` and the store methods, Needs-you row for the not-locked case, the live checklist of section 7.

## 11. Slice 3 status (card respec3, offline only, 2026-11-30)

- `leveler.EffectiveRows(src, difficulty, load)` returns the rows the hero walks (source rows below `at_clvl`, then the `After` table) and the index of the pool row; `TestEffectiveRowsNormalQuestPoints` checks 29 level points and Den 1, Radament 1, Izual 2 on the post-reset allocation (V, unit test). A table without an enabled step is unchanged (Paladin checked as the second build).
- Ratchet: `TestBuildTablesConsistent` now walks the path pool then target rows after `at_clvl` for an enabled step; two cap findings (Blizzard at clvl 44 and 45, the same rows the target table already carries) are in `data/build-cap-ratchet.json`, prefixed `cap respec path src->target`.
- Export: `buildfile.ExportPlan` adds `leveler.RespecNotes` ("a free respec at Akara happens at clvl N (difficulty) to target X; exported rows follow the source table only").
- Word 41 after use: settled V live as 0x2001 (lab d2d, 2026-12-04, docs/probes/respec-verb-2026-12-04.md); the reader keeps "bit 0 or bit 15 is USED, unknown never opens".
- Needs-you text: `leveler.RespecAskText(step, locked, autoSpend)`, fed by the new `RespecDecision.Due`; pure, not wired into cmd/d2bot.

## 12. Slice 4 status (card respec4, offline only, 2026-11-30)

- Town chore (`internal/bot/respec.go`, called from `goal.go` after `claimStep`, before the save point): `respecStep` reads the token (`Deps.Respec.Token`, unknown = closed), runs `NextRespec`, then the stages through the `Respecer` interface: `GoToAkara`, `PickRespecLine` (`ErrNoRespecLine`), `Confirm`, `ReadBack` (up to 3 reads), `Spend(table)`, `Rebind`. Store calls: `BeginRespec` before the first click, `ResetDone` after the read-back saw the token used, `CompleteRespec` after the final read-back (no unspent points), `MarkRespecMissed` for `Missed`, new `ClearRespecIntent` on give-up. `Deps.Respec == nil` or a build with no respec row is inert (no read, no write).
- Rules built: Ask once per difficulty (cleared when the cause is gone), a token used by hand is recorded done and flips the table (H1), D2 never go back (missed), D4 (locked and Auto-spend on, else the `RespecAskText` row), Act IV and V wait, 3 failed attempts with 5 minute backoffs then MISSED and a Needs-you row, read-back off by more than 5 points holds spending until restart, an unfinished spend holds the hero in town. Resume after a restart goes through `ResumeRespec`.
- Not built: the live `Respecer` (click recipe, confirm menu, read-back from memory), the `Expected` point model, wiring in `cmd/d2bot` (Store, Source, Load, Token via `Reader.ReadRespecToken`, Ask to the Needs-you list), the gold respec (D7, bot-owned per-hero state only; hook: `points.Settings.Respecs`). All UNVERIFIED live.

## 13. Slice 5 status (card respec5, offline only, 2026-11-30)

- Wiring (`cmd/d2bot/respecwire.go`, called from `wirePoints`): `buildRespecDeps` returns `RespecDeps` (shared desk Store via new `Desk.Store()`, Source = the locked build, Load = `leveler.LoadBuild`, Token, Ask, Akara) only when the locked build has an enabled respec row with a target; otherwise `Deps.Respec` stays nil (Paladin, unlocked hero, missing part). Installed with `Runner.SetRespec` before the runner starts, so a build locked mid-run takes effect at the next start.
- Token: memory backend only (`*d2.Reader`), through `questmem.Source.Progress().RespecToken(diff)` (the `ReadRespecToken` path) and `ResolveRespecToken` with no `RespecLineProbe` yet, so unknown reads closed. The d2d backend has no reader here and stays inert.
- Ask: rows appended to the Needs-you list through `glanceExtra` (kind `respec`, once per title).
- Akara: `notLiveAkara` returns "respec: not implemented: needs live drill" from every stage, so the chore backs off three times, marks the step missed and raises a Needs-you row; nothing is clicked. Tests: `go test -p 1 ./cmd/d2bot -run TestRespec`. NOT verified live; the live adapter (click recipe, confirm menu, read-back) is the next slice.
