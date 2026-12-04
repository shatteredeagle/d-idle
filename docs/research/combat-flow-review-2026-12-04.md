# Combat flow review: our flow, other bots, gaps (2026-12-04)

> status: current (card combatreview, TASK-1633). Independent review asked by the owner on 2026-12-04. Scope is combat FLOW (targets, engagement, positioning, threat, healing and escape, merc, bosses, loot in combat). Skill choice, buffs, mana and cooldown tables belong to the sibling skill review and are left out.

Tags: **V** = read in the code at `feda58bc6` (file:function) or computed from a named log; **S** = secondary source or inference; **U** = not verified. Knobs are cited as `group.key` (value) from `docs/knobs.md`. Nothing here was run live; no Go was changed.

Logs used (worker host lab dir, read-only): staged chains `stagedtier/chain-paladin-421..423` (5 bot logs) and `chain-sorceress-431..433` (3 bot logs), Andariel clips `clips/runs/<cell>`, and the two 0.1.4 soak boxes (one Paladin clvl 10, one fire Sorceress clvl 8, `data/logs/d2bot.log`). The clip heroes have the arena kit defect (potion pack wiped): they are mechanics evidence only, never potion or balance evidence.

## 1. Engagement discipline (owner observation: "not aggressive, distracted, ignores enemies")

**Verdict: confirmed by the logs, and it is mostly structure, not tuning.** The Paladin is worse than the Sorceress on every persistence measure, and five code rules explain most of it (E1 to E5; E6 is the open question about panels).

### 1.1 Symptoms, measured (V, from `combat fight.tick`, `combat ignoring target`, `action cancelled`, `killtime` lines)

| Measure | Paladin chains | Sorceress chains | Paladin soak | Sorceress soak |
|---|---|---|---|---|
| fights / kills | 1629 / 6144 | 1737 / 4187 | 654 / 1896 | 545 / 1288 |
| fights that END with hostiles still in scope | 642 (39%), 2877 units | 495 (28%), 1882 units | 333 (51%) | 152 (28%) |
| ended by `timeout` (the 4 s walk-yield round) | 400 (25%) | 191 (11%) | 272 (42%) | 43 (8%) |
| ended by `error` (action cancelled from outside) | 194 (12%) | 139 (8%) | 61 (9%) | 20 (4%) |
| cancelled by "character level changed" | 100 | 24 | 0 | 0 |
| first attack: median / p90 s; fights over 3 s | 1.64 / 4.52; 479 (29%) | 0.80 / 2.64; 134 (8%) | 0.3 / 4.3; 144 (22%) | 0.9 / 2.3; 31 (6%) |
| fights with zero attacks (seconds) | 220 (1071 s) | 183 (690 s) | 52 (671 s) | 93 (125 s) |
| attacks per fight-second | 0.78 | 0.69 | 0.75 | 0.62 |
| attacks per second in cleared fights / in 4 s rounds (median) | 0.69 / 1.25 | 1.0 / 1.5 | n/a | n/a |
| time per kill: total = walk + cast + wait (s) | 5.3 = 2.8 + 1.0 + 1.4 | 6.3 = 3.3 + 1.1 + 2.0 | 7.1 = 1.7 + 1.5 + 3.9 | 7.3 = 1.8 + 1.2 + 4.4 |
| target dropped after 45 s at 100% life with 54-63 swings | 19 (all at 2-4 subtiles) | 0 of that shape | 0 | 0 |
| `melee: backing off` / `crowd: stepping away` | 96 / 88 | 0 / 23 | 54 / 39 | 0 / 3 |
| `target fallback` (shaman out of melee reach) | 347 | 0 | 104 | 0 |

What happened after a fight that ended with hostiles remaining (lab chains, first following event, V): Paladin `timeout` then a walk click 182 times and another fight 193 times; `error` then a re-plan line 71 times, a town trip 30 times; Sorceress `timeout` then walk 110, `noTargets` then walk 102.

Not measurable today (no INFO line): target switches per fight and A-B-A thrash, monsters adjacent that were never attacked, and the reason of each idle tick. The `combat decision` lines are Debug. Section 1.5 proposes the fields.

### 1.2 The five causes (each V in code, with its log signature)

**E1. A walk only fights in 4-second rounds, and gives up after two rounds without a kill.** `cmd/d2bot/behaviors.go:packYield` wires `bot.PackYield` with `Timeout: 4 s`, radius 12 (literal). `internal/bot/yield.go:PackYield` loops up to `yieldMaxRounds` 10 and returns when the hostile count did not fall in two rounds. Each round is a new `Clear`, so `newFightState()` resets tracks, blacklist, first-cast clock and the approach state. A melee hero needs a median 1.6 s to land the first swing, so a round is 2.4 s of fighting; two dry rounds and the walk resumes with the pack alive ("timeout then walk click" 182 times). `internal/nav/walk.go` caps this at `maxYields` 4 per walk (literal) and `internal/nav/pursuit.go:pursuit` only turns to fight after `nav.pursuitPolls` (4) observations inside `nav.pursuitRadius` (10) at life at or above `nav.pursuitMinLifePct` (50), with a 3 s `pursuitCooldown` (literal). Below 50% life a walk never turns to fight at all. This is the "walks past packs, kills two, runs on" picture, and it is 25 to 42% of all Paladin fights.

**E2. A level-up cancels the fight.** `internal/bot/loop.go:replanCause` returns "character level changed" for a ReachLevel goal in `StateClearing`; `guardOnce` cancels the sweep with `errReplan`. 100 Paladin fights in the chains ended this way with monsters in scope. The next tick re-enters the goal chain from the top with a fresh fight state.

**E3. Kill-first beats adjacent, and melee cannot reach the kill-first target.** `internal/combat/target.go:RankFor` scores kill-first +3000, "within 6 subtiles" +1500, elite +600 (all literals). A melee class keeps the kill-first bonus inside `meleeKillFastReach` 8. A Fallen Shaman 4 to 8 subtiles away behind its pack therefore outranks the Fallen that are hitting the hero. The melee click counts as a cast even when the swing never lands, so `tr.casts` rises while life stays 100: 19 targets were dropped as `time` after 45 s and 54-63 swings at 2-4 subtiles (Fallen Shaman 11, Skeleton 8). That is up to 45 s per pack of clicking a blocked target while being hit. The Skeleton cases at 2-3 subtiles are not explained by blocking (U: missing swings, a stale life read, or the click landing on another unit).

**E4. No target commitment.** The fight loop ranks from scratch on every poll (`combat.pollMs` 60) in `internal/combat/fight.go:fight`; `RankFor` has no term for the current target. For melee the score is mostly `-Dist`, so two monsters at similar distance swap first place as they shuffle, and each swap is a new walk-click. S for the size of the effect (no log field); V that nothing in the code prevents it.

**E5. Melee backs off instead of swinging, and the back-off does not move.** `fight.go:meleeGuard` walks away when life is at or below the profile's `melee.retreatLifePct` (40, data in `classdata/profiles.json`) with any hostile within 8 (literal), or with `melee.surround` (4) within 3.5 at life under 65. Melee monsters follow, so the step buys nothing; against Andariel the walk click did not move the hero at all (`nav.trace stall movedSinceClick 0`, clip paladin clvl 18) and the tick was lost. 96 back-offs in the chains, 12 in the one clvl 20 Andariel kill clip. `combat.runnerGuard` protects only the caster kite paths, not `meleeGuard`.

Smaller contributors (V): a sweep that kills nothing sets the `futile` window (`internal/bot/goal.go:sweepPass`, 90 s or until the hero moved 40 subtiles, literals) during which hostiles are not reacted to; `Clear` stops at `combat.maxTargetSec` (45) per target and remembers the ignore for `combat.ignoreMemorySec` (90, doubling) unless the unit comes within `reengageDist` 7 (literal); the gold-grab interlude runs inside a fight when no hostile is within `loot.goldSafeDist`; champion groups below clvl 8 are marked Avoid (`avoidChampionGroup`, literals; 126 Paladin and 148 soak-Sorceress `avoid` ignores).

**E6. Panels open in the field (coordinator observation, partly confirmed).** In the Andariel clip frames the state line has `character_panel=0` in every frame of all eight clips, but `inventory=1` from frame 1 with Andariel already in the unit list (12 to 55 frames per clip with the inventory flag set and a monster listed). Who opened it (arena setup, bot, or the screenshot tap) is not decided by these files (U; the clips card is checking). Bot paths that open a panel outside town, V in code: `internal/bot/resource.go:beltFillStep` drags potions from the pack when no hostile is within `bot.clearRadius` (30), or within 12 (literal) when the belt holds no healing potion; `internal/combat/packdrink.go:drinkFromPack` opens the pack in the middle of a fight when the belt is empty and life is under the rejuvenation line; `internal/bot/leveling.go:pointsStep` opens the character and skill panels in the field when nothing is within 30; the Game.exe town-portal path clicks the scroll in the inventory panel. In the chain logs the field belt fill ran 23 times (Paladin) and 45 times (Sorceress), and the last `tick` line before it reported hostiles 19 and 44 times (that fact's radius is wider than the belt-fill gate, so this is an indicator, not a count of fills under attack); one pack drink; no loot click with a panel open (0 of 1816). No line says how long a panel stayed open, so "panels open while hostiles are in range" needs the log field of fix 7.

### 1.3 Survival order defect seen in the clips (V, clip paladin clvl 18, lines "chose chicken first")

`internal/combat/safety.go:decideBase`: at or below `combat.chickenPct` (25) inside a fight, only a rejuvenation potion is drunk; with healing potions only, the answer is Chicken. The hero at 20% life with 7 healing potions in the belt chose Chicken ("potion: not drinking because chose chicken first life=20% belt=hp=7"). The leave did not complete in the arena, and the loop then produced 33 `relaunch reason=leave cause="combat abort without a chicken decision"` lines with zero-tick fights while life fell 13, 10, 7 to death, 6 potions unspent. Two separate faults: (a) a potion is cheaper than leaving and other bots drink first (section 4, pattern P1); (b) once Chicken is chosen and the exit does not happen, nothing falls back to drinking or attacking. The row's `chickenPct` 10 in `internal/boss/encounters.json` applies only after the staging portal opened (`internal/boss/encounter.go:tune`), so an unstaged boss fight runs on the field line of 25.

### 1.4 Every place the attack loop yields (V)

| # | Yield point (file:function) | Condition | Who resumes | Data or literal | Seen mid-fight |
|---|---|---|---|---|---|
| Y1 | `bot/loop.go:guardOnce` safety | Safety wants portal, chicken, crowd abandon; or a drink when the reflex drink failed | `handleSafety`, then the chain | knobs `combat.*Pct`; `bot.reflexDrink` (1) | yes: 172 reflex drinks did NOT cancel; chicken 5 |
| Y2 | `guardOnce` `replanCause` | area differs from target area; ReachLevel and clvl changed | next tick from the chain top | literal rule | yes: 100 (E2) |
| Y3 | `guardOnce` `fightStallCheck` | no kill, xp or target-life change for the `fight-stall` row | chain; target blamed | data row (invariants) | rare (2, Sorceress) |
| Y4 | `guardOnce` `tripDue` | chores due and cooldown passed; not in a boss run | town trip | `ResupplyCooldownSec` config | yes: `error` then town trip 30 (Pal), 49 (Sor) |
| Y5 | `guardOnce` `playerDue`, `pointsDue`, `checkpointDue` | all require no hostile within `bot.clearRadius` (30), except `pauseDue`/`recallDue`/`repairDue` | their step | knobs | by design not mid-fight; `repairDue` has no hostile test (U effect) |
| Y6 | `guardOnce` `droughtStage`, `stuckCheck` | no kill or xp for minutes; no progress | re-plan, ladder | knobs/config | no |
| Y7 | `bot/yield.go:PackYield` | 4 s round ends; two rounds without a kill; 10 rounds | the walk | literals 4 s, 12, 2, 10 | yes: E1 |
| Y8 | `nav/pursuit.go`, `nav/walk.go` | not followed for 4 polls; life under 50%; more than 4 yields this walk | the walk continues | knobs + literal `maxYields` | yes: E1 |
| Y9 | `combat/fight.go:fight` 1d interlude | gold pile near, no hostile within the safe distance | fight loop | `loot.gold*` knobs | U count |
| Y10 | `fight` survival, merc potion, hard tick, abortFight, fightBuff | potion, merc below its line, antidote, lost fight, armor recast | fight loop (same state) | knobs, profile | yes, cheap |
| Y11 | `fight` `preEngage` | rest for mana, drink, town heal, avoid a pack (poverty) | fight loop | `resource.*` knobs | Sorceress 171 rests; melee skips the mana rest |
| Y12 | `engage`: dodge, sidestep, mark, class upkeep, stance, move rule, whirl | each spends the tick | fight loop | profile tables | `evadeOK` limits moves to 2 s after a cast (literal) |
| Y13 | `engage`: `meleeGuard`, curse retreat, single-melee step back | E5; cursed and under `combat.curseRetreatPct`; caster only step back | fight loop | profile + knobs + literals 3.5, 8 | yes: E5 |
| Y14 | `engage`: ignore | time, no progress, never in range, unreachable, approaches, immune, avoid | target is out for 90 s and more | knobs | yes |
| Y15 | `engage`: `wait: cast gap` | `combat.castGapMs` (650) since the last cast | fight loop | knob; melee has no per-skill gap | caps melee at 1.5 swings/s |
| Y16 | `bot/goal.go:sweepPass` after `Clear` | pick up, walk back for loot, explore | sweep | literal order | pickup runs even when `Clear` left hostiles (U abort rule) |
| Y17 | goal chain before `sweep` (`bot/goal.go:runGoal`) | prepare, points, checkpoint, pause, recall, player action, errand, vault keep, trip, repair trip, belt fill, flail, chores, low-life gate | each step | each has its own hostile test, radius 30 or 12 | U per step; no shared "in a fight" gate |
| Y18 | `boss/run.go:fight` | 1 s `Kill` slices (`sliceMs`), stage retreat, script chicken, escape, hazards, kite | boss loop; each slice a new fight state | encounter rows | by design |
| Y19 | panels: `bot/resource.go:beltFillStep`, `combat/packdrink.go:drinkFromPack`, `bot/leveling.go:pointsStep` | belt has room and nothing within 30 (12 when the belt has no healing); belt empty and life under the rejuvenation line; unspent points and nothing within 30 | chain or fight loop | knob + literal 12 | belt fill 23 + 45 times in the field; panel-open time not logged (E6) |

### 1.5 Fixes, ranked (data and profile fields first)

1. **Commit to a target** (E4, E3). A `commit` block in the class profile: `stickBonus` added to the current target's score while it is alive, reachable and losing life; `minCommitMs`; a `blockedSwings` count after which a melee target that lost no life is demoted for a few seconds instead of dropped for 90. Melee default: adjacent first, kill-first only when a path of at most N subtiles exists. Both builds get the field; today's behaviour is `stickBonus 0`.
2. **One fight per pack on a walk** (E1). Replace the 4 s rounds by one `Clear` with a pack budget, ended by cleared, a real stall (no life change on any target for `combat.noProgressSec`) or safety. Keep the pinned check inside the fight (it already has one, `evade`). Move 4 s, 12, 2, 10 and `maxYields` into `nav.*`/`combat.*` knobs.
3. **Hold re-plans while a fight is on** (E2, Y4). `replanCause` and a routine `tripDue` wait while hostiles are within `combat.fightRadius` and the fight made progress in the last few seconds; emergency trips keep their right of way. A single predicate `engaged()` used by every pre-emption (the allow-list the owner asked for), with the list as data: `survive` always, `player pause` always, the rest only when not engaged.
4. **Melee does not back off from followers** (E5). Profile field `melee.backOff: never|surrounded|low`, and apply `combat.runnerGuard` to `meleeGuard`. Default for Paladin and Barbarian rows: `surrounded` only; a low-life melee hero drinks and swings.
5. **Drink before chicken; chicken must terminate** (1.3). At or below the chicken line with a healing potion ready: drink and keep the chicken armed for the next read; if a chicken was sent and the hero is still in game after a deadline, fall back to drink and fight.
6. **Aggression profile per class** (data): engagement radius on a walk (`nav.pursuitRadius` per profile), pursuit life floor, and "clear adjacent before loot, chore or walk".
7. **Log the symptoms** (needed to measure any of the above): on `combat fight.tick` add `targetSwitches`, `thrash` (A-B-A within 2 s), `idleTicks` by reason, `adjacentNeverAttacked`, `blockedSwings`, `preemptedBy`, `panelOpenMs` (any character, inventory, skill or quest panel open while a hostile is within `combat.fightRadius`); one `combat engage.yield` line per outside cancel with the cause.

Measurement: the table of 1.1 as a per-run output of the sweeps (`ended-with-remaining %`, `timeout %`, `first attack p90`, `attacks per fight-second`, `time per kill`), plus one fixed arena pack scenario: melee Paladin and Sorceress against a Fallen pack with two shamans and against 8 skeletons, time-to-clear and hero life lost, n at least 8 seeds per arm, same seeds before and after.

## 2. Our combat flow as it runs (V unless tagged)

**Perception.** One `d2.Snapshot` per fight tick through `Fighter.read` (`internal/combat/fighter.go`); the fight polls every `combat.pollMs` (60), the guard every `bot.watchMs` (50). `target.go:Hostiles` keeps living, killable, non-friendly monsters on the current level (the off-level filter was this week's fix), with life percent (100 when unknown), unique/champion/minion flags, affix bits, resistances from the live stat list or the monster table, and a death-history weight. Missiles come from the same snapshot (`threat.go:RankIncoming`).

**Per fight tick (`fight.go:fight`), in order:**
1. Deadline, death check, kill accounting (`noteKills`).
2. Survival `Fighter.Safety` then `Act`: zero-life drink; arrival crowd; chicken line; crowd rules (`combat.crowdN` 8, `crowdPortalPct` 70, `crowdDrinkPct` 65, abandon at 15); rejuvenation under `drinkRejuvPct` 35; healing under `drinkLifePct` 55, or a town portal when quiet and the belt holds `townPotionMin` (2) or fewer; cast guard turns an exposed portal into drink or chicken; merc down in a crowd leaves; cursed and low drinks early; mana potion by the resource policy. Potion gaps 1000 ms and 300 ms. A staged boss fight offers no portal.
3. Merc potion from the belt (`mercfield.go:mercPotion`; U that the fork heals with it).
4. Nightmare/Hell tick (antidote, mana burn), `abortFight` (portal, leave, flee up to 60 s), armor recast.
5. Caller interlude (gold grab).
6. Scope: `inScope` = within the clear radius of the origin or within `engageDist` 18 (literal) of the hero, minus blacklist, Avoid and remembered ignores; a named `Kill` keeps only that unit. Pack-level immune skip.
7. `castFirst`: Frost Nova on 3 within 4 (skill name and numbers are code literals); watchdog forced cast after 6 s idle with a hostile in range.
8. `preEngage` (rest, drink, town heal, avoid).
9. Rank (`RankFor`, literals) and pick the first; `combat.targetQuality` (100) can lose ticks on purpose.
10. `engage` on that target: give-up tests; missile dodge (`combat.dodgeRadius` 4) and sidestep (`combat.missileDodge` 0); Hell plan skip or keep-range; aura, mark, class upkeep, stance, move rule, whirl; pick the attack; low-mana ladder; melee guard; curse retreat; single-melee step back (caster, `combat.kiteLifePct` 60, 2 steps, literals 3 and 2); reach and line of sight, else approach (firing position or 75% of the distance, door-augmented walk up to 3, `combat.maxApproaches` 12); Static Field opener on elites (skill name literal, `combat.staticCasts` 4, Blood Raven special-cased by name); cast gap; aim; cast.
11. Sleep one poll.

**Per encounter (field).** `bot/goal.go:sweepPass`: buff if needed, `Clear` (radius `bot.clearRadius` 30) with the gold interlude, pick up, walk back for loot, explore until a hostile shows. On a walk: E1. Control returns to the goal chain on every `Clear` return; the chain decides again from the top (Y17).

**Per encounter (boss).** `boss/run.go:run`: route, outer clear, staging portal when the row says so, locate, then `fight`: per loop stage retreat (portal trip at `retreatPct` 45/40, up to `maxTrips` 3), script chicken, escape, retreat, drink, hazards (per-boss detectors), lure, kite (off for melee and for the Sorceress row), pre-antidote, then `Attack` for one slice. Rows are data (`encounters.json`); hazards and scripts are Go per boss (`act1.go`..`act5.go`).

**Threat classes.** Handled: immune (skip, pack skip, Static fallback), champion group at low level (avoid), Hell affix avoid list (Cursed, Mana Burn, Lightning Enchanted, Spectral Hit under clvl 75, literals), kill-first affixes (Cursed, Mana Burn, Multi Shot, aura) and names (shaman, oblivion, unraveler, bloodraven; literals), exploders flagged (dolls, souls), fast missiles (kill the shooter), runners (no kite), Amplify/Iron Maiden retreat, death-history weights. Not handled as a class: Fire Enchanted death explosion, Extra Strong, Stone Skin (only via no-progress), ranged packs as a positioning problem (no cover or door use), Fallen flee-and-return (dropped as never in range unless `combat.standOK`), boss escorts beyond the outer clear, corner or door fighting, summon placement outside the stance table.

**Data versus code literal.** Data: thresholds (knobs), class profiles (bands, melee block, moves, stance, aura, avoid), encounter rows, danger weights. Literals that are decisions: the rank weights and distances, kill-first and explode name lists, `engageDist` 18, `reengageDist` 7, `meleeKillFastReach` 8, Nova 3-within-4 and Static Field by name in `castfirst.go`/`fight.go` (build-specific rules inside function bodies, against the build-flexibility rule), melee guard radii, champion group 3 under clvl 8, yield round numbers, `maxYields`, futile window, `evadeGap`, `watchdogSec`.

### Flow diagram

```
bot step -> goal chain (prepare, points, checkpoint, player, trips, belt, chores, low life, board/quest)
              |                                   guard (every 50 ms): safety, re-plan, stall, trip, player
              v                                          | cancels the action from outside (Y1-Y6)
        travel / explore walk --followed 4 polls or stalled--> PackYield: Clear 4 s x up to 10 (Y7)
              |                                                        |
              v                                                        v
        sweepPass: Clear(radius 30) ---------------------------> Fighter.fight loop (60 ms)
              |                                    survival -> merc -> hard -> abort -> buff -> interlude
              |                                    -> scope -> castFirst -> preEngage -> rank -> engage
              |                                       engage: give up? dodge? upkeep? pick skill? back off?
              v                                               in reach + sight? no: approach / ignore
        pick up -> walk back loot -> explore                  yes: cast gap -> aim -> cast
boss step -> stage portal -> locate -> loop: retreat? chicken? hazard? kite? -> Kill slice 1 s -> repeat
```

## 3. Other bots: sources

| Source | What was read | Tag |
|---|---|---|
| kolbot, `https://github.com/blizzhackers/kolbot` (branch `restructure`): `core/Attack.js`, `Attacks/Paladin.js`, `Attacks/Sorceress.js`, `threads/ToolsThread.js`, `modules/workers/TownChicken.js`, `config/_BaseConfigFile.js`, `scripts/Andariel.js`, `Duriel.js` | fetched | V |
| kolbot-SoloPlay, `https://github.com/blizzhackers/kolbot-SoloPlay` (main): attack overrides, class configs, `andariel.js`, `duriel.js` | fetched; plays untwinked walking characters, the closest analogue to ours | V |
| botty (D2R, pixels and real input), `https://github.com/aeon0/botty`: `health_manager.py`, `params.ini`, hammerdin | fetched | V |
| koolo (D2R, Go, memory read and real input): original repo gone (404); an old fork snapshot `https://github.com/dulingzhi/koolo` was read: health manager, attack step, class loops | fetched, old values | V (old) |
| Arreat Summit mirror, Andariel and Duriel pages `https://classic.hiveworkshop.com/diablo2exp/monsters/act1-andariel.shtml`, `.../act2-duriel.shtml`; bosses page `https://classic.battle.net/diablo2exp/monsters/bosses.shtml` | fetched | V |
| Maxroll Andariel guide `https://maxroll.gg/d2/meta/andariel-farming-guide` | fetch summary | S |
| Learned agents | none found for Diablo II combat (one Diablo 1 navigation harness only) | S |
| Blood Raven, Countess, Summoner human tactics; kolbot Barbarian and Necromancer files; Reddit | not fetched | U |

kolbot's own words for the default clear filter: "skip normal" (config comment, V).

## 4. Pattern table: other bots versus ours

| # | Pattern (who) | Ours | Gap |
|---|---|---|---|
| P1 | Survival is an always-on monitor; order potion, rejuvenation, then chicken; chicken default 30 (kolbot), 35 (botty), 30 (koolo); SoloPlay softcore chicken 10 with town-at 35 | guard + in-loop Safety (good); at the chicken line a healing potion is skipped in a fight | drink-before-chicken; a softer "town at" line separate from the hard exit (we have it for crowds only) |
| P2 | Potion gaps per type: kolbot 1 s and blocked while the potion still works, rejuvenation 0.3 s; koolo 4 s / 2 s | 1000 / 300 ms, tier-aware "still working" rule | none; ours is at least as good |
| P3 | Attack loop ends on attempts, not time: kolbot 300 per call, 15 per normal monster; koolo 10-20 loops per target; target re-read by id each loop | time limits (45 s per target, 12 s no progress), 4 s walk rounds, outside cancels | persistence (E1, E2); attempts-with-no-damage is a better give-up signal for melee than seconds (E3) |
| P4 | Tiered failure: no mana = retry same target; immune = drop; bad position = requeue at the END of the list; over 3 plain failures = drop | drop for 90 s (doubling) on every failure kind | a "requeue, not ignore" tier (E3) |
| P5 | Sort: priority list (shamans, unravelers, bosses) then distance; walkers demote blocked or walled targets and demote Fallen while others are in sight (SoloPlay) | kill-first +3000 regardless of reachability inside 8 | E3: reachability before priority for walkers |
| P6 | Pickup and chores after the clear; fast pick mid-fight is opt-in and off by default; only the town trip interrupts and it sets a stop flag | gold interlude mid-fight (bounded), pickup after every `Clear` return, many chain hooks with separate hostile tests | one `engaged()` gate (fix 3) |
| P7 | Position by sampling 16 angles around the target at cast distance with wall and line checks, shrinking radius; a walker rejects spots farther to walk than the target is | firing-position assessment plus straight approach; similar | none large; ours adds doors |
| P8 | Dodge is HP-gated and position-based (least crowded cell, avoid fire), off by default, on after the first respec (SoloPlay) | missile dodge by threat table; `missileDodge` never showed benefit | consistent with theirs: prediction is not what they rely on; keep it off, do not invest |
| P9 | Three skill slots for immunes, skip lists by enchant and aura, leave it to the merc | resist-aware pick (Hell), skip, Static fallback | skip-by-affix list is a literal Hell-only rule here; make it data per difficulty and level |
| P10 | Melee stuck recovery: small random relocation every few swings; kolbot resync packet | none (45 s then ignore) | cheap to copy as a real-input step (E3) |
| P11 | Boss scripts: clear escorts first (SoloPlay clears 15 around the boss for walkers), town trip for antidote under 75 poison resist and thawing under 75 cold resist, return by portal, small pick range, merc watch off during the fight; classic Sorceress steps to a fixed far tile whenever the boss is within 10 | staging portal, retreat trips, pre-antidote when one is held, hazards | antidote and thawing are not bought on purpose; no escort clear around the boss; no fixed safe tiles |
| P12 | Merc: revive check before every attack (off by default), fed at its own line, merc chicken | merc potion, leave when the merc is down in a crowd, town revive as a chore | comparable |
| P13 | Real-input bots hold "stand still" while firing and re-apply the skill after any move (koolo); botty fires timed bursts at fixed tiles | click per cast; melee click walks (by design) | a stand-still attack for melee when adjacent would stop walk-clicks through packs (U: needs an input verb) |
| P14 | Packets and teleport give: resync, instant reposition, telekinesis portals, kiting Duriel between two tiles | not available | accept; walkers substitute escort clears, obstacles, doors, the town portal |

Human tactics (V Arreat Summit pages, S Maxroll): Andariel has minus 50 fire resist and a close poison attack; fight at range, open a portal first, lead her around the pool, antidotes before and during, clear nearby elites first. Duriel: Holy Freeze slows by about 42%, Jab is half of his attacks; open a portal in the lair, thawing potions stack cold resist, a hireling holds him only for seconds; hirelings deal half damage to act bosses in Normal.

What we do better (V): tier-aware potion stacking, a cast guard on exposed portals, the death-history weight, door-augmented approach, lockstep-safe loops, per-fight telemetry and evidence rows. What we do differently and may regret: time-based give-ups for melee, leaving the game at 25% with potions in the belt, fighting in short externally-cancelled slices, and build rules as literals in `castfirst.go`.

## 5. Ranked gaps

Value: K = boss kills, S = safety, F = idle-game feel. Cost and risk: low / medium / high.

| # | Gap | Value | Cost | Risk | Evidence | Lowest-risk close |
|---|---|---|---|---|---|---|
| G1 | Walk fights end after 4 s rounds (E1) | F high, S medium | low | low | 25-42% of Paladin fights end `timeout` with hostiles left | knobs for the round, then one pack-budget `Clear` |
| G2 | Kill-first beats adjacent and reachable for melee; no commitment (E3, E4) | F high, K medium | medium | medium | 19 targets, 54-63 swings at 100% life; 347 fallbacks | profile `commit` block; reachability term in the rank as data |
| G3 | Outside cancels mid-fight (E2, Y4) | F high | low | low | 100 level-up cancels; 30 + 49 trip cancels | `engaged()` gate, allow-list as data |
| G4 | Chicken before potion; chicken loop (1.3) | K high, S high | low | medium | clip paladin clvl 18: died at 6 potions | drink-first rule; chicken deadline fallback |
| G5 | Melee back-off that cannot break contact (E5) | K medium, F medium | low | low | 96 back-offs; 12 in one Andariel kill | profile field `melee.backOff` |
| G6 | No log of switches, idle reasons, ignored-adjacent | enables G1-G5 | low | none | 1.1 "not measurable" | new fields on `combat fight.tick` |
| G7 | No deliberate antidote or thawing supply before a boss | K high for Duriel, medium for Andariel | medium | low | P11; Akara stock doc (Minor potions only) | encounter row fields `preBuy: antidote|thawing` with a resist line |
| G8 | Boss fight in 1 s `Kill` slices resets the fight state | K medium | medium | medium | Y18; per-target counters and first-cast clock restart every second | keep one fight state across slices (pass it in) |
| G9 | Build rules as literals (Nova, Static, Blood Raven, name lists, rank weights) | roadmap | medium | low | section 2 | move to profile and danger table |
| G10 | No positional play for ranged or summoner packs: cover, doors, corners | K for Acts 2-5 | high | high | none yet (roadmap) | arena scenarios first; do not build before a measured need |
| G11 | Affix response is Hell-only and avoid-only | S in Nightmare/Hell | medium | medium | `avoidHell` literals | per-affix rows: avoid, kill-first, keep range, "do not melee" (Fire Enchanted, Lightning Enchanted) |

Roadmap capabilities still missing (S): Duriel (cold resist supply, no room to retreat: the portal must be inside the lair and the row needs `retreat: portal` with a short walk); Radament and summoner-type bosses (kill the raiser first only when reachable, G2); Mephisto (ranged blasts: a pool or doorway line-of-sight break is the human answer; needs G10 on one fixed arena only); Diablo (Lightning Hose: a hazard row with a sideways step, and the real test of `missileDodge`); Baal waves (kolbot never skips there: a "no skip" row flag); Nightmare/Hell elites with auras and Mana Burn (G11).

## 6. Testability

| Improvement | Harness that measures it | Must be faithful? |
|---|---|---|
| G1, G3 persistence | staged chains and nav sweeps: `timeout %`, `ended-with-remaining %`, kills per virtual minute; same seeds, one factor | no: direction only is enough, any consistent kit |
| G2, G5 melee targeting | new arena pack cells (Fallen plus two shamans; 8 skeletons), Paladin and Sorceress arms, time-to-clear and life lost; unit tests on `RankFor` for two builds | arena hero faithful for a readiness claim; otherwise direction only |
| G4 chicken order | unit test on `decideBase` (two builds); Andariel arena cell with a REAL potion pack; must-fail arm = today's code dies with potions in the belt | yes: potion behaviour is void on the wiped-pack kit |
| G6 logging | golden test on the `fight.tick` line; the eng script of this review as a tool | no |
| G7 potions before bosses | staged Andariel and (later) Duriel rows, kill rate with and without the pre-buy, 8 kills of 10 fresh seeds for a claim | yes: shop stock and gold must come from play, not setup |
| G8 slices | boss arena sweep, time-to-kill and attacks per second | direction only |

Variable-control checklist (docs/process/variable-control.md) for each measuring card: claim and label; measured event (pack cleared, boss run ends); hero entry state (class, build sha, clvl, merc); kit and potions (faithful or `free: direction only`); seeds fresh, n at least 8 per arm; one bot commit per arm, same engine sha; virtual-minute budget; runner verdict, no hand stop; must-fail arm seen red; decision rule written first. Only on faithful setups: anything about potions, kill rate claims, the chicken line, antidote value, and the Paladin-versus-Sorceress comparison as a statement about the released game.

## 7. Ranked plan

1. **engagelog**: engagement metrics in the fight log and a script (G6).
2. **packfight**: one fight per pack on a walk; re-plans and routine trips wait while engaged (G1, G3).
3. **meleecommit**: target commitment and reachability for melee; no futile back-off (G2, G5).
4. **drinkfirst**: drink before chicken; chicken deadline fallback (G4).
5. **bosspotions**: antidote and thawing pre-buy as encounter row fields (G7).
6. **bossstate**: one fight state across boss slices (G8).
7. **packarena**: pack scenarios in the arena as standing cells (measures 2 and 3).
8. **rankdata**: rank weights, name lists, Nova and Static rules into profile and danger data (G9).
9. **affixrows**: per-affix response rows for Nightmare (G11).
10. **coverarena**: one ranged-boss arena study (Mephisto geometry) before any positional code (G10).

### Card drafts (the first three)

**engagelog: engagement metrics on the fight line and a reader script**
- owns: `internal/combat/telem.go`, `internal/combat/castfirst.go` (fightTick only), `internal/bot/loop.go` (one log line at the cancel), `tools/engage/`, `docs/combat.md` (one section). ship: on (log only).
- Acceptance: (1) `combat fight.tick` carries `targetSwitches`, `thrash`, `idleTicksByReason`, `adjacentNeverAttacked`, `blockedSwings`, `preemptedBy`, `panelOpenMs`; (2) one `combat engage.yield` line per outside cancel of a fight with cause and hostiles in scope; (3) `tools/engage` prints the table of section 1.1 for a set of logs; (4) golden test for the line, written against the Sorceress and the Paladin profile; (5) no behaviour change (same-seed replay identical).
- Evidence needed: the script's table for the eight chain logs named in this review, committed as the baseline.

**packfight: a walk fights the pack to the end; no re-plan or routine trip while engaged**
- owns: `internal/bot/yield.go`, `internal/bot/loop.go` (replanCause, tripDue call site), `internal/nav/pursuit.go`, `internal/env/tuning_*.go` (new knobs), `cmd/d2bot/behaviors.go` (wiring), `docs/contracts/combat-loop.md`. contracts: combat-loop. ship: on.
- Acceptance: (1) round length, radius, stale rounds, max rounds and `maxYields` are knobs with today's values documented; (2) a yield is one `Clear` with a pack budget that ends on cleared, safety, or no target-life change for `combat.noProgressSec`; (3) `engaged()` (hostile within `combat.fightRadius` and progress within N s) holds `replanCause` and non-emergency `tripDue`; the list of pre-emptors allowed while engaged is a data table; (4) the pinned and lockstep spin guarantees of the contract still pass; (5) tests for two builds; (6) chains re-run on the same seeds: Paladin `timeout %` and `ended-with-remaining %` at most half of the baseline, deaths per hour not higher.
- Evidence needed: engagelog table before and after, same seeds, both classes; `writes after start: 0`.

**meleecommit: commit to a reachable target; melee does not walk away from followers**
- owns: `internal/combat/target.go`, `internal/combat/fight.go` (rank call, meleeGuard), `internal/combat/classdata/profiles.json`, `internal/combat/classdata.go`, tests. ship: on for the Paladin and Barbarian rows, values equal to today for casters.
- Acceptance: (1) profile block `commit {stickBonus, minCommitMs, blockedSwings, killFirstMaxPath}` and `melee.backOff`; no class test in Go; an unknown class returns an error; (2) a melee kill-first target without a path of `killFirstMaxPath` ranks below adjacent monsters; (3) `blockedSwings` swings without target-life change demote the target for seconds, not 90; (4) `meleeGuard` honours `combat.runnerGuard` and `melee.backOff`; (5) rank tests for Paladin and Sorceress; (6) pack arena: Paladin time-to-clear of the shaman pack improves and no target is dropped as `time` at 100% life.
- Evidence needed: pack arena cells, n at least 8 seeds per arm, direction only unless the arena hero is faithful.

## 8. Three owner decisions

1. **Chicken with potions in the belt.** Today the hero leaves the game at 25% life in a fight unless it holds a rejuvenation potion. Options: (a) drink a healing potion first and leave only when none is ready (what kolbot, botty and koolo do); (b) keep today's rule. Recommended: (a). It changes death and chicken counts on the canary, so it needs your go.
2. **How hard may the hero commit?** Finishing a pack before chores, loot and re-plans means fewer town trips mid-fight and a hero that stays in a fight a routine trip would have ended. Options: (a) only survival and your own pause may interrupt a fight; (b) also routine trips (today). Recommended: (a).
3. **Antidote and thawing potions as planned boss supply.** Buying them before Andariel and Duriel is what human guides and SoloPlay do, but it spends gold and belt or pack space, and for an idle game it could instead be an earned convenience. Options: (a) default on in the encounter rows; (b) an unlock; (c) not now. Recommended: (a) for Duriel, (b) or (c) for Andariel until the faithful arena says poison is what kills.

## 9. Limits of this review

- Counts are from eight lab logs and two soak logs of one day; they show direction and size, not a certified rate. The soak boxes are different clvl and builds, so the class comparison there is confounded by area and level.
- "Attacks" are clicks sent, not hits; a blocked melee click counts. That is itself finding E3.
- Target thrash (E4) is read from code only.
- The clip heroes are not faithful (potion pack wiped); section 1.3 uses them only for the decision order, which is code.
- `docs/combat.md` and the class guides were not re-read in full; where this doc and the area doc disagree, check the code reference given here.
- The skill review (sibling card) may change attack tables; none of the fixes here depend on a skill id.
