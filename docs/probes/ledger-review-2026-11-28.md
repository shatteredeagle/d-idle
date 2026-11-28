# Dark ledger review, 2026-11-28 (reviewer, branch agent/ledgerrev)

> status: current. Read-only review of every open row in `data/darklaunch/*.json` at main `11261bcc9`. Question per row: retire, graduate or keep. Tags: V = read in the repo or run today (how is named), S = another doc says so, I = inferred, U = unverified. No game was driven, no Go was changed, nothing was run in the lab. Nothing here is verified live.

Terms (owner, 2026-11-28): RETIRE = delete the knob and the dark code path, behaviour stays as today, row closes `retired`, key goes into `env.RetiredKnobs` (`internal/env/tuning.go:76`) so a `tuning.json` naming it still loads (V `internal/bot/profile.go:117`). GRADUATE = the behaviour becomes the default and the knob is deleted. by_design = stays.

Sources (V unless tagged): `python3 -I tools/darklaunch/report.py` (25 open rows, 0 overdue, 3 by design), `python3 tools/flip/flip.py status`, `python3 tools/flip/autoflip.py graduate-list`, the runtime ledger state file, `internal/env/tuning_*.go`, a `grep -F` of each knob name over `internal cmd tools data`, docs/probes/lab-night-results-2026-11-28{,b,c}.md, graduations-2026-11-28.md, evidence-logs-2026-11-28.md, dark-queue-final-2026-11-27.md, review-sweep{,2}-2026-11-28.md.

Out of scope: the rows already `enabled`, `default-on` or `retired` (arbiterControl, arbiterFamilies, checkpointEnable, portalGuard, the combat bundle, boardSM, refusalPark, resumeAfterDeaths, stepExec, farmReset, tickLogSec, skillCapPerLevel); graduations-2026-11-28.md owns those.

## 1. Summary

| row | age (d) | verdict | one-line reason |
|---|---|---|---|
| `bot.mercReviveUnverified` | 29 | RETIRE | gates only the legacy merc chore, which `merc.enabled` 1 (default) hides behind its town wrapper; the live revive runs through `d2dmerc.Reviver` and never reads it (V) |
| `bot.cubeJobs` | 29 | KEEP (deadline) | design in docs/items.md, no replacement; but no scenario, no card and no evidence line in 29 days: write the scenario by the review date or retire then |
| `ladder.enabled` | 23 | KEEP, reclassify by_design | it is a mode switch the `-ladder` flag sets in `d2bot play` (V `cmd/d2bot/ladder.go:584`), not a dark launch; its criteria can never be judged as written |
| `invdesk.verbs` | 16 | RETIRE (knob only) | `ui.managementFast` already stands for it (V `cmd/d2bot/invverbs.go:80-83`); the only flip plan flips both together |
| `loot.rulesEngine` | 14 | KEEP | design docs/lootrules.md, staged, shadow line exists; needs the replay over recorded drops (not built) and an owner go |
| `invdesk.instant` | 14 | RETIRE (knob only) | same as `invdesk.verbs`: one of three switches for one behaviour |
| `bot.zoneModel` | 14 | KEEP | criteria have a measured FAIL (Sorceress XP ratio 0.355, 8 pairs, S lab night c); card zonek (TASK-1135) |
| `town.identifyTome` | 13 | NEEDS-OWNER | not superseded by `town.plan` (the plan route carries the same knob); it is a product choice (bot buys the tome or the player does), so by_design or retire is the owner's call |
| `watch.paletteFeed` | 12 | GRADUATE-NOW | owner approved; small surface (5 Go files) |
| `loot.vault` | 12 | GRADUATE-NOW | owner approved; 6 reads, measured runs already force it off (V `internal/loot/vault.go:146`) |
| `input.planner` | 9 | KEEP | ADR 0021 design, no replacement (the arbiter does not touch it, V); two scenarios exist and have no recorded run |
| `bot.arbiterShadow` | 9 | GRADUATE-AFTER | one lab rerun of the outcome rule after the `arbiter-starved` filler fix; shadow lines seen on both sandboxes (S) |
| `agency.planner` | 9 | KEEP | modes 0/1/2; mode 1 is log only and ready to flip, mode 2 is an owner go; the knob stays while mode 2 exists |
| `town.plan` | 8 | GRADUATE-AFTER | stage 4 window open on the first sandbox today; raise the default per stage, the knob stays until stage 5 |
| `quests.layoutRead` | 8 | GRADUATE-AFTER | 1 of 3 areas shown; a Sorceress quest already fails without it (S); needs the quest layout drill |
| `input.hotkeyMap` | 8 | KEEP (retire candidate) | hangs on `input.planner`; no scenario; on a fork with the select verb the key tier may never run (U) |
| `ui.managementFast` | 7 | KEEP | becomes the single switch after the two invdesk retirements; `manage.*` scenarios exist, no recorded run |
| `nav.warpRead` | 7 | GRADUATE-AFTER | read proven on in 5 areas, 4 green; the fifth is red in every arm including off (TASK-1102) |
| `nav.fullGrid` | 7 | GRADUATE-AFTER | same drill, same blocker; one small `nav stuck` rise on one hop to explain first |
| `agency.autoAlloc` | 7 | NEEDS-OWNER (keep) | owner row; five scenarios exist, no recorded run; waits for the owner go |
| `combat.minionRead` | 6 | GRADUATE-AFTER | green twice in the lab with the knob on; the criteria ask for a census comparison nobody asserts yet |
| `items.advisor` | 1 | KEEP | new; SME review and the stock gatherer are open |
| `combat.deliveryUpkeep` | 1 | KEEP | its criteria scenario `combat.buffs-stay-up` does not exist on main (S lab night b), yet mode 2 runs on a sandbox |
| `bot.diffReadyV2` | 1 | KEEP | new; needs the live check and the owner-go verb |
| `bot.admission` | 1 | KEEP | new; review item 07 (exhaustive old-against-new test) is open |
| `items.ladderRunewords` | by design | stays | ADR 0024 |
| `resource.gearDecisions` | by design | stays | user decision; open owner question on the Amazon starter weapon (needs-owner-2026-11-28.md) |
| `resource.pointsDecisions` | by design | stays | user decision |

Counts: RETIRE 3, GRADUATE-NOW 2, GRADUATE-AFTER 6, KEEP 12, NEEDS-OWNER 2; by_design 3 unchanged.

## 2. Findings that are not one row

1. **high** (V `flip.py status`): four rows are on a sandbox with NO OPEN WINDOW and are not watched: `bot.arbiterShadow`, `bot.diffReadyV2`, `combat.deliveryUpkeep`, `items.advisor`. Two of them (`bot.diffReadyV2`, `items.advisor`) say "built offline only" in their ledger text while they run on a sandbox. Recommendation: close or re-flip each window today; a trial nobody watches produces no evidence and no revert.
2. **high** (S morning-briefing-2026-11-28.md line 76): `bot.zoneModel` is 1 on the first sandbox by a tuning override, outside the ledger, while its A/B fails for the caster. Recommendation: either record it as a trial row (Paladin only, by name) or remove the override.
3. **medium** (V): three rows have criteria that name evidence which does not exist: `combat.deliveryUpkeep` (scenario absent), `bot.cubeJobs` (no scenario, no drill card), `ladder.enabled` ("a trained rule that beats default on a drill": no trainer exists in the lab). A row whose criteria cannot be judged ages forever; each needs either the missing artifact as a card or a rewritten criteria line (owner or coordinator).
4. **medium** (V): the supersession guesses in the brief are mostly false in code. `bot.mercReviveUnverified` IS superseded (by `merc.enabled`). `input.planner` and `agency.planner` are NOT superseded by the arbiter (`internal/arbiter` names neither). `invdesk.*` are NOT superseded by the vault direct equip (`internal/vaultkeep/equipdirect.go` is a separate verb set for vault items); they are made redundant by `ui.managementFast`. `nav.fullGrid` and `nav.warpRead` have no newer read replacing them. `town.identifyTome` is consumed BY `town.plan`'s route, not replaced by it.
5. **low** (S): scenarios that set a knob to 1 as plain setup (`quests.layoutRead`, `nav.*`, `combat.minionRead` in stepgrounds, questdrill, necro-acts, navexit) mean the lab already tests the on path more than the default path. That is an argument for graduating those reads soon, and a risk until then: the shipped default is the less tested arm (I).

## 3. Rows

### 3.1 `bot.mercReviveUnverified`: RETIRE
- (a) Superseded, V: `merc.enabled` (default 1, `internal/env/tuning_merc.go:74`) wraps the town in `installMercSeam` (`cmd/d2bot/mercwire.go:104`); the wire revives through `d2dmerc.Reviver` (`internal/d2dmerc/act.go:119`, `mercwire.go:148,810`), which never reads the knob. The legacy chore `mercLegacy` (`internal/bot/resource.go:371`) needs `r.d.Town.(MercTown)`, which the wrapper does not expose (V comment `mercwire.go:988`; S docs/probes/merc-revive-live-checklist.md lines 6-7, which also records one live wire revive). So the knob acts only with `merc.enabled` 0.
- (b) Proof: none possible on a default run; the only observable is the `revive off` line of a `merc.enabled` 0 run.
- (c) Delete: `Tuning.Bot.MercReviveUnverified` and the knob row (`internal/env/tuning_bot.go:163,391`); in `internal/bot/resource.go` the revive branch of `mercLegacy` (lines 395-411), `noteMercReviveOff`, the `ReviveMerc` call (470) and the `ReviveMerc` method of `MercTown`; `townAdapter.ReviveMerc` (`cmd/d2bot/merc_adapter.go:22`); `Town.SetReviveUnverified`, the `reviveUnverified` field and its guard (`internal/town/merc.go:321-347`, `town.go:111`): check first whether `Town.Revive` keeps another caller, else delete it with `ReviveReady` and their tests; `internal/bot/merc_test.go` (the knob rig at line 65, `TestMercDeadReviveOffIsVisible`); docs/merc.md and checklist step 4 get a status line; docs/knobs.md regenerates. `RetiredKnobs["bot.mercReviveUnverified"]`.
- Risk: low. A `merc.enabled` 0 run can no longer revive; today it cannot either unless someone sets a knob marked unverified. Follow-up worth a card (not this retirement): the whole legacy merc chore (hire included) is dead code under the default.

### 3.2 `bot.cubeJobs`: KEEP with a deadline
- (a) Not superseded: `internal/town/cubejobs.go` is the only gem and rune upgrade chore; `items.advisor` only prints advice. (b) Proof is possible but nothing exists: unit tests only (`cubejobs_test.go`), no scenario names the knob (V grep), the chore logs only its skip cases (lines 90, 193). (c) Coupled: `town.ChorePlan.Cube`, `cmd/d2bot/adapters.go:202`.
- Plan (owner: coordinator): one scenario `town.cube-upgrade` (three equal gems and three equal runes in the stash, cube owned, knob 1, assert the upgraded code and no gold spent), two classes, plus a success log line. If no card exists by the review date 2026-12-09, retire.
- Opinion (S): with `resource.gearDecisions` 0 the player owns gear choices; a chore that consumes the player's gems by itself may need an owner word before any flip.

### 3.3 `ladder.enabled`: KEEP, reclassify by_design
- V: `ladderEnv` sets the knob to 1 when `d2bot play` gets `-ladder` or the environment switch (`cmd/d2bot/ladder.go:129,584`); gate and soak runs leave it 0 on purpose (comment at `ladder.go:590`). ADR 0016 is the design; nothing replaces it. Ten call sites ask `ladder.Active()`.
- The row's criteria ("a trained rule beats default on a drill") have no harness. Recommendation: coordinator sets the row `by_design` with the note "mode switch: on in play, off in measured runs". No code change.

### 3.4 `invdesk.verbs` and 3.6 `invdesk.instant`: RETIRE the knobs, keep the code
- (a) Redundant, V `cmd/d2bot/invverbs.go:78-84`: `verbKnobs` reads `Invdesk.Verbs || fast`, `Invdesk.Instant || fast`, `Input.Planner == 1 || fast`, where `fast` is `ui.managementFast`. These are the only reads of the two fields. The flip plan G4 (dark-queue-final section 3) flips verbs and managementFast together.
- (b) Proof: neither knob has a scenario of its own; `manage.*` sets only `ui.managementFast`.
- (c) Delete: both knob rows and fields (`internal/env/tuning_invdesk.go`), the two `||` terms in `verbKnobs`; reword comments in `internal/invdesk/{mover,verbs,instant}.go` and the `ui.managementFast` and `input.planner` descriptions (`tuning_ui.go`); `tools/itemverbs/live_compare.py:95` writes `invdesk.verbs` into a config: switch it to `ui.managementFast` (the retired key would load and silently do nothing, which would make the tool compare click against click). Docs: docs/design/item-verbs.md, docs/inventory-actions.md status lines. `RetiredKnobs` gets both keys.
- Behaviour lost: "verbs at the bot's safe moment, not instant" as a separate mode. Nobody runs it (U beyond the grep). Risk: low.

### 3.5 `loot.rulesEngine`: KEEP
- Staged 0..3 (`internal/loot/rulesengine.go`), consumers in `loot/pickup.go:476`, `town/tidy.go:120`, `town/shop.go:694`; the vault preset lives in the same package family (`internal/lootrules/vaultpreset.go`) but does not replace the engine. Evidence channel exists: `loot shadow:` lines, family `Loot` in `internal/shadowlog/shadowlog.go:110`, tool `cmd/d2shadow`.
- Plan: a night of `loot shadow:` lines on a sandbox with `bot.lootShadow` on, `d2shadow` differ count reviewed, then stage 1 on one sandbox after the owner go. Owner of the evidence: coordinator. Stage 3 is "reserved, needs a user decision" (V `tuning_loot.go:51`).

### 3.7 `bot.zoneModel`: KEEP
- S lab night c: 8 Sorceress pairs, XP ratio 0.355, FAIL; evidence-logs section 3 gives the per-class matrix (Paladin passes on yield with an open chicken signal, five classes unmeasured). Card zonek (TASK-1135). A single default cannot graduate; a per-class default must be class data (AGENTS.md, build flexibility). See finding 2.

### 3.8 `town.identifyTome`: NEEDS-OWNER
- V: consumers `internal/town/chores.go:232,477` (the `idtome` step, which `town/route.go:21,29` also orders in the plan), `basicsfix.go:61,238`, `bulkid.go:274,288` (the knob is also the "may buy scrolls" switch of bulk identify), `playerid.go:473`. The player's own errand ignores the knob (`playerid.go:282`). Tests: `idtome_test.go`, `idtomerule_test.go`, `bulkid2_test.go`.
- It is an optional preference, default "buying is the player's errand" (`tuning_town.go:54`). Question for the owner: (1) keep as a player option: set the row `by_design`; or (2) the bot never buys: retire (large: five files and three test files, and bulk identify loses its buy path). Recommendation: (1). No lab evidence exists either way.

### 3.9 `watch.paletteFeed`: GRADUATE-NOW (owner approved)
- Sites (V): `internal/env/tuning_watch.go` (field, row, `PaletteFeedOn`), `cmd/d2bot/ladder.go:707-717`, `cmd/d2dview/main.go:51`, `tools/knobdump/main.go`, `internal/watch/palfeed/{codec,hub}.go` (comments, glance field). Keep the environment switch `D2_PALETTE_FEED=0` as the off switch: d2dview has no tuning file. `RetiredKnobs["watch.paletteFeed"]`.
- Risk: needs the d2d framefeed ring; the page falls back to MJPEG on decode trouble (S knob text). Check that a backend without the ring still serves MJPEG with the feed on (U).

### 3.10 `loot.vault`: GRADUATE-NOW (owner approved)
- Reads (V): `internal/loot/vault.go:134,198`, `internal/bot/routeguard.go:465`, `internal/town/planshadow.go:135`, `cmd/d2bot/vaultkeep.go:42,138`. Sub-knobs (`vaultKeep`, `vaultEquip`, `vaultDirectEquip`, `vaultSellPrompt`, ...) stay.
- Must hold after the change: a measured run (`D2BOT_RUN`) still gets no vault (`vault.go:83,146` forces it off today; keep that branch, it becomes the only off path). Gate and soak baselines depend on it.
- Coupled: seven scenario files set `loot.vault` 1 (vaultequip, vaultequipv2, vaultfull, vaultreveal, vaultsell, vaultsellall, manage): harmless once the key is in `RetiredKnobs`, U whether `d2scenario validate` accepts a retired key in a scenario knob set: check before deleting, else strip the lines in the same branch. `tools/uishots` fixtures, `internal/watch/web/vault.json` text. `RetiredKnobs["loot.vault"]`.

### 3.11 `input.planner`: KEEP
- V: consumer `internal/d2dcombat/rig.go:164` and the verb families under `internal/input`, `internal/town/*verb*.go`, `internal/nav/waypoint.go`; caps files in `data/input/caps/`. `internal/arbiter` does not name it. Evidence channel: the minute line field `input=verb/key/click`; scenarios `input.skill-select-verb`, `input.cast-point-lands` (`tools/provingground/scenarios/input-scenarios.json`). No run of either in the three lab night docs (V grep).
- Plan: both scenarios on two classes in the next lab night; then one sandbox window reading `input=` counts. Owner: coordinator.

### 3.12 `bot.arbiterShadow`: GRADUATE-AFTER
- S: 29 and 53 shadow lines in 6.5 h, replay exit 0; lab night b counted 14 hits against 9 with `arbiter-starved` as the new kind; evidence-logs section 4 fixed that monitor false positive (`standingFiller`), not verified live. After: one lab rerun of the outcome rule with no new kind, and the open window closed (finding 1). Then about 30 lines in `internal/bot/shadow.go` and `arbiter_control.go` (S graduations doc). Shares `tuning_bot.go`.

### 3.13 `agency.planner`: KEEP
- Three modes; consumers `internal/agency/{planner,drive}.go`, `internal/combat/fighter.go`, `cmd/d2bot/agencywire.go`, `d2dwire.go`; shadow family in `internal/shadowlog/families.go`. Scenario `agency.plan-matches-profile`, no recorded run. Mode 1 is not on any sandbox (V ledger state). Plan: flip mode 1 (log only) in a 2 h window as dark-queue-final already proposed; mode 2 waits for the owner. The knob cannot be deleted while mode 2 is gated; graduating mode 1 would mean Min 1.

### 3.14 `town.plan`: GRADUATE-AFTER
- V `flip.py status`: stage 4 on the first sandbox, window until 10:45 EST today; S lab night c: the stage 4 scenarios GREEN x8 on three builds, `town.plan.malus-errand-gold` RED (TASK-1108, a route guard, not the plan). After the window and the 24 h watch: default to 4. The knob stays for stage 5 and as the stage selector that 35 files and the `setup-banked.tsv` golden name; graduation here is a default move, not a deletion.

### 3.15 `quests.layoutRead`: GRADUATE-AFTER
- S lab night b: `act1.wp.dark-wood.layout` GREEN (one area; the plain arm is green too); the nav drills read the map but look for no quest object. S lab night line 29: a Sorceress chunk failed with `boss not found in the arena: needs quests.layoutRead 1`, so one product path already needs it. Consumers: `internal/boss/act1.go`, `internal/bot/task.go`, `internal/d2dworld/world.go`; nine scenario files and `data/stepgrounds/steps.json` set it.
- After: a quest layout drill that asserts the object found by the read in three areas (Tree of Inifuss, cairn stones, Tower Cellar 5), next lab night. Stock d2d falls back to exploring (S knob text), so the default-on risk is low.

### 3.16 `input.hotkeyMap`: KEEP (retire candidate)
- V: one consumer, `applyHotkeyMap` in `cmd/d2bot/hotkeymapwire.go:55`, called from `d2dwire.go`; no scenario names it; it logs `hotkey map:` lines. Depends on `input.planner`.
- Open question (U): on the fork the select verb is tier one (ADR 0021), so the key tier this map feeds may never run in the product. If the `input.planner` window shows `input=key` at zero, retire this row with `internal/hotkeymap` and the wire file. Decide at the `input.planner` flip, owner coordinator.

### 3.17 `ui.managementFast`: KEEP
- V: reads in `cmd/d2bot/invverbs.go:80` and `internal/bot/recall.go:54`; scenarios `manage.equip-immediate`, `.identify-immediate`, `.recall-now` (`manage.json`), no recorded run in the three lab docs. Plan: G4 of dark-queue-final without the `invdesk.verbs` half; then a 2 h window on the second sandbox.

### 3.18 `nav.warpRead` and 3.19 `nav.fullGrid`: GRADUATE-AFTER TASK-1102
- S lab nights a to c: four of five areas GREEN in every arm on two seeds; `nav.barracks-return` RED in all four arms including `off` and from the plain start, so it does not speak against either knob; warp read proven on by its verb (18 reads a run). `nav.fullGrid` raised `nav stuck` 32 to 36 on hop 33-34, seed 11: explain or rerun on three seeds before the default moves.
- Sites: `internal/nav/nav.go:398,486`, `nopath.go:38`, `roam.go:110`, `mouthgate.go:73`, `internal/d2dworld/world.go:759`, `internal/d2denv/env.go:102`, tests `fullgrid_test.go`, `warpread_test.go`, `exitgoal_test.go`, `cmd/d2scenario/envknobs_test.go`, `tools/provingground/knobs3way.sh`. Both rows live in `internal/env/tuning_nav.go`: one builder for both.

### 3.20 `agency.autoAlloc`: NEEDS-OWNER (keep)
- Owner row. Consumers `internal/points/desk.go`, `internal/watch/web/points.js`; five `points.autoalloc-*` scenarios, no recorded run in the three lab docs. Ask: run the five scenarios, then the owner go.

### 3.21 `combat.minionRead`: GRADUATE-AFTER
- S: `necro.upkeep-pack` GREEN twice with the knob on; `combat.army-holds` and `combat.pets-hold` RED for a missing `^combat minion` line, and those scenarios do not set the knob (U whether the line needs it). The criteria ask "census matches the fork read": add that comparison as an assertion or a log line (card named in dark-queue-final as NEEDS CODE), run for Necromancer and Druid, then default on. Sites: `internal/combat/{minions,minionread,fighter}.go`, `internal/d2dcombat/rig.go:82,115`.

### 3.22 to 3.25 the four new rows: KEEP
- `items.advisor`: SME review per class and the stock gatherer are open; on a sandbox unwatched (finding 1).
- `combat.deliveryUpkeep`: build the scenario `combat.buffs-stay-up` (two classes, mode 2) or rewrite the criteria; mode 2 is already live on a sandbox on a 45 min window only.
- `bot.diffReadyV2`: live check of docs/diffready.md and the owner-go verb; ledger text and runtime state disagree (finding 1).
- `bot.admission`: review-sweep2 item 07 open (exhaustive equality test, `fillEarly`, `View.Knobs`); then a night of `admission shadow` lines through `cmd/d2shadow`.

### 3.26 by_design rows
`items.ladderRunewords`, `resource.gearDecisions`, `resource.pointsDecisions` stay. `resource.pointsDecisions` is set in about 25 scenario files and `gearDecisions` 1 is the Amazon workaround: both are load-bearing lab switches.

## 4. Order of execution

Shared file to watch: `internal/env/tuning.go` (`RetiredKnobs`, one line). Every retirement and graduation adds a key there, so either one builder owns that line for the wave or each branch appends and the merger resolves a one-line conflict. docs/knobs.md is generated: regenerate at merge, never by hand in two branches.

Independent now (different packages, can run in parallel):

| lane | rows | files | conflicts with |
|---|---|---|---|
| A | retire `bot.mercReviveUnverified` | `internal/env/tuning_bot.go`, `internal/bot/resource.go`, `merc_test.go`, `cmd/d2bot/merc_adapter.go`, `internal/town/merc.go`, `town.go` | any other `tuning_bot.go` edit (arbiterShadow graduation later): run A first |
| B | retire `invdesk.verbs` + `invdesk.instant` (one builder) | `internal/env/tuning_invdesk.go`, `tuning_ui.go` (text), `cmd/d2bot/invverbs.go`, `internal/invdesk/*` comments, `tools/itemverbs/live_compare.py` | none |
| C | graduate `watch.paletteFeed` | `internal/env/tuning_watch.go`, `cmd/d2bot/ladder.go`, `cmd/d2dview/main.go`, `tools/knobdump/main.go`, `internal/watch/palfeed/*` | none |
| D | graduate `loot.vault` | `internal/env/tuning_loot.go`, `internal/loot/vault.go`, `internal/bot/routeguard.go`, `internal/town/planshadow.go`, `cmd/d2bot/vaultkeep.go`, seven scenario files | `internal/town/planshadow.go` is also `town.plan` territory: D before any town.plan default move |
| E | ledger-only edits (coordinator): `ladder.enabled` to by_design; record or remove the `bot.zoneModel` override; close the four unwatched windows | `data/darklaunch/*.json`, sandbox tuning | none |

Later, in this order:
1. `town.plan` default to 4 after today's window and the 24 h watch (after lane D).
2. `nav.warpRead` + `nav.fullGrid` together after TASK-1102 (one builder, `tuning_nav.go`).
3. `quests.layoutRead` after the three-area drill (`tuning_quests.go`; the quest board graduations of the other doc touch the same file: serialise).
4. `combat.minionRead` after the census assertion (combat package; do not run beside a `combat.deliveryUpkeep` change).
5. `bot.arbiterShadow` after the lab rerun (`tuning_bot.go`, `internal/bot/shadow.go`; after lane A).
6. `input.planner` evidence, then decide `input.hotkeyMap` (retire or keep) in the same branch (`tuning_input.go`).

Owner questions: `town.identifyTome` (by_design or retire), `agency.autoAlloc` (go), `agency.planner` mode 2 (go), `loot.rulesEngine` stage 1 (go after the replay).
