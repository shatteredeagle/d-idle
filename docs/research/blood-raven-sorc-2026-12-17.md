# Why the recert Sorceress reaches Blood Raven and never kills her (2026-12-17)

> status: research, docs only (card brinv). Nothing run, no game, no Go, no knob changed. Evidence: the 12-17 andyrecert night cache (read only), runs 6132 and 6133 (Sorceress, `level.fresh-andariel-sorc-b-recert`, knobs `boss.brCasterLevel=6`, `boss.brManaPotions=1`, gold/TP kit relaxed; V from the runs' `effcfg.json`) and 6121 and 6123 (Paladin, `level.fresh-andariel-b-recert`). Companion of `docs/research/slecon-gates-audit.md` (rows 2, 7, 8) and `docs/sme/blood-raven-caster.md`.

Tags: V = I read the log line or code line myself this session (line numbers in `*.bot.log` of that run, or `file:line` in the tree); U = inferred or from memory. Classic 1.14d, offline.

## Corrections to the brief

- The Sorceress was NOT clvl 15-16 at Blood Raven. The attempts ran at clvl 6, 7, 13 (6132) and 7, 8, 10, 12, 13 (6133) (V: `blood raven: attempt n/3 start` lines, 6132 L29365, L38696, L309844; 6133 L49475, L61356, L118735, L251296, L266237). 15 and 16 are the `waitLevel` the board sets after the failed attempt (V, same lines' `end(...)` rows), then the end level.
- Every `elapsed`/`secs` figure is game time, not wall time. 6132 attempt 1: "51s" in the boss line, but the log timestamps run 11:43:23.34 to 11:43:27.85 (4.5 s wall); the journal `vtMs` goes 3254760 to 3306240 = 51.5 s (V, L29365 to L29821). The clock is fast-forwarded; read durations as game seconds.

## (1) What `preset 1/805 not found` means

- The message is `r.note("preset %d/%d not found", ...)` in `internal/boss/run.go:717` (V), the else branch of `locate()` (`run.go:~680-720`). Kind 1 / id 805 is the Blood Raven monster preset the script asks for (`internal/boss/act1.go:44` `presetBloodRaven = 805`, anchor at `act1.go:95-96`, V).
- It is only a fallback, not a failure of locate. After the note, `locate()` goes on to the hint (none for Blood Raven), then `Explore` with a stop-when-seen callback (`run.go:~726-738`, V). In all eight Sorceress attempts (3 in 6132, 5 in 6133) and both killing Paladin runs the phase list continues `locate,attack,...` (V, `boss run` rows), so she was found. Her unit is already in the boss view 1 to 2 s after arrival at distance 80 (6132 L29502 `boss view: unique ... x:88 y:114 ... playerX:40 playerY:49`, V).
- Why the preset is missing: the d2d world logs `boss presets level 17: presets 12, monsterPresets ["734@-59,97"]` (6132 L29463, V); there is no 805, and the one monster preset has a negative X. Whether 734@-59,97 is her spawn in another numbering or coordinate origin is U. The 805 id is V live from the 2026-10-28 memory-read path (comment `act1.go:42`), not from d2d. The Paladin kills log the same note (6121 L75664, 6123 L45460, V), so it is not what separates the classes. One Sorceress run (6133 attempt 2/3 at 13:11) has an empty notes field and found her at first poll (L266771, V).
- Side finding: the boss view also lists a second, phantom `Blood Raven` at negative coordinates (`x:-51 y:86`, `-62 101`) alternating with the real one (6132 L38914-38940, L309845; V). Cause U. Not fatal here.

## (2) Why the runs end after 28 to 90 game seconds

The runs never ended on a boss kill timer. Each was cut by the hero's own safety layer (V: `boss run cancelled from outside`, `cause` column) while Blood Raven was still above 50% life:

| run | clvl / max life | game s | Blood Raven life at end | end cause (V line) |
|---|---|---|---|---|
| 6132 a1 | 6 / 81 | 51 | 100% (never hit: `bossHit false`) | `safety town-portal` at 31/81 (L29823-L29826) |
| 6132 a2 | 7 / ~87 | 36 | 91% | `escaped to town: combat: opened a town portal` (L39011) |
| 6132 a3 | 13 / ~136 | 80 | 53% | `town trip due` (L310413) |
| 6133 a1 | 7 / 88 | 84 | 97% | `left the route or arena` (L50273) |
| 6133 a2 | 8 / ~90 | 28 | 98% | `safety town-portal` (L61606) |
| 6133 a3 | 10 / ~100 | 81 | 84% | `town trip due` (L119316) |
| 6133 a4 | 12 / ~120 | 85 | no hit logged | `safety town-portal` (L251951) |
| 6133 a5 | 13 / ~136 | 68 | 54% | `town trip due` (L266773) |

Life/mana/potion timeline per run (V from `combat potion`, `journal fight`, `out of mana`, `safety decision`, `potion: not drinking` lines):

- 6132 a1 (clvl 6): hero life 96% on arrival; 8 to 11 hostiles by the time she is in range (journal `hostiles`: 6, 2, 1, 9, 10, L29507-L29595). Life 86 to 49% in 1.5 s; reflex drank healing at 49%, two rejuvenation (L29600s), healing again at 49% and 44%; at 38% `portalGuard allowed`, `potion: not drinking because chose town-portal first`; safety `town-portal` at life 31/81, heal 6, belt MP 1 (L29826). Mana 49 to 2 across the fight, `combat out of mana: backing off` three times (L29780s). Blood Raven untouched; the hero spent the time on Hungry Dead (6 kills, 2 kills in the last two fights).
- 6132 a2 (clvl 7): 93% to 25 hp in about 2 s of game time while at 9 hostiles; two healing potions and one mana potion; `out of mana` at life 32; `portalGuard allowed`; escape by town portal, Blood Raven at 91% (L38958-L39008).
- 6132 a3 (clvl 13): got to 53%. Mana held (57 to 74), potions: 8 healing drinks and 3 mana drinks over 80 s (L310009-L310389); belt healing reached 0 (`no healing potion in the belt ... belt=hp=0`, L310402-L310406). At life 36% with 6 adjacent undead the portal was refused: `portal cast refused: expected damage 6891 over 6.0 s reaches 25 (50% of life 50), 6 adjacent` and `combat escape blocked guard meleeCastGuard wanted town-portal final none` (L310401-L310402). With no belt healing the emergency trip fired (`town trip due`), which a routine trip would not have been allowed to do mid-boss (`internal/bot/goal.go:2134`, V: routine trips wait for a boss run, emergency ones do not; emergency = belt healing 0 at `goal.go:560` / `567`, V).
- 6133 a1 (clvl 7, mana 2/55): ran dry by second 3; the log shows `cast_failed:no_mana=7840` ms idle in the last fight and `out of mana, not safe to stand` back-offs (L49926-L50251). The back-off target walked onto the level exit: `combat move failed ... to (101,171) ... the level changed during the walk: 17 -> 18` (L50230s), exits of level 17 include `->18@100,175` (6132 L29365 block, V). That is the `left the route or arena` end; `awayPoint(...)` in `internal/combat/resource.go:~339-353` only checks walkability (`f.valid`), not exits (V code, effect on this run V).
- 6133 a2 (clvl 8): only one healing drink; ended by `portalGuard allowed` safety at ~53% life while still 98% boss (L61579-L61596). Short because the 50% portal line (`bot.portalLifePct` 50, `bot.chickenPct` 25; V from effcfg) fired with 9 hostiles around.
- 6133 a3 (clvl 10): she fell to 84%; healing at 72 and 52 life, then `town trip due` (L119254-L119316).
- 6133 a4 (clvl 12): no damage logged on her, healing at 72, 62, then `portalGuard allowed` (L251827-L251941).
- 6133 a5 (clvl 13): 88% to 54%; four healing drinks, three mana drinks; belt hp reached 0 at life 28 to 30% (`no healing potion in the belt`, L266750) then `town trip due` at L266773.

So the answer is a mix, in this order: (a) the fight itself: Blood Raven plus her adds (6 to 11 hostiles, mostly Hungry Dead and Skeletons) kill a clvl 6 to 8 hero with 81 to 90 life in seconds; (b) mana: max mana was 55 at clvl 7 (6133 L50263 zone entry `mana 2/55`, V) and the kit asks for one mana potion (`boss.brManaPotions` 1), so the hero is idle without casts for most of the fight; (c) belt healing: the kit minimum is 4 (`boss.brPotions` default 4, V effcfg) and a clvl 13 run burns all of them by 70 s, which is what makes the cut 'town trip due'; (d) in 1 of 8, a back-off into the area exit.

Why the hero never kills her even with Fire Bolt hits: she has 50% resist to all four elements in Normal (`docs/sme/blood-raven-caster.md` section 1, tagged V DW-BR there, not re-fetched by me) and the hero does 3-6 per Fire Bolt at 0 invested points (a clvl 7 `auto-alloc` row puts points in Charged Bolt only; `skills off the first 6 table points: Charged Bolt 5 ..., Fire Bolt 0`, 6133 L39960 `build-drift`, V).

Odd, and worth its own card: in 6133 the journal logs 49,585 `Fire Bolt` attacks, 3,783 `Attack` and 23 `Charged Bolt` attacks, although `planner shadow: plan=Charged Bolt/9 profile=Charged Bolt` (6133 L265877, V) and the points are in Charged Bolt. The shipped Sorceress profiles list Charged Bolt first or Fire Bolt first depending on the profile (`internal/combat/classdata/profiles.json`, profiles 0, 2, 28 vs 3, 27, V read). Which profile the recert run uses and why Charged Bolt is nearly unused is U.

## (3) Is Blood Raven realistic for this build, per SoloLeveling?

- What the prior art does (V, I read `Scripts/bloodraven.js` of kolbot-SoloPlay, 90 lines, and the Start build): chores in town, then Cold Plains; if `charlvl < 5` run Cave or clear Cold Plains until clvl 5; precast; `Pather.moveToPreset(BurialGrounds, Monster, BloodRaven)`; `Attack.killTarget("Blood Raven")`; Kashya. There is no potion, mana, gold or portal-charge gate. The only test is `me.normal && !me.bloodraven` (also `gates-audit` row 2 (d), V). Its Sorceress Start build is Charged Bolt 3, Ice Bolt, Frozen Armor, Telekinesis, Frost Nova, Static Field 1, then Static Field 4 by clvl 10 (`BuildFiles/sorceress/sorceress.StartBuild.js`, comments "charlvl 4 ... 10", V), belt of four healing columns, `HPBuffer 4, MPBuffer 10` (V, same file).
- So SL attempts her at clvl 5 or 6 with a Charged Bolt 3 / Frost Nova plus Static Field plan. Whether that wins reliably is U; I have no SL kill-rate data. It does not use Fire Bolt as the main attack in the Start build.
- Our hero is not on that build: `auto-alloc ... (build sorceress_normal30)` (6133 L2617) and the `invariant build-drift` rows say the table `sololeveling_sorceress_leveling` is not what is played (V; this is gates-audit row 8, known). Our points at clvl 13 are Charged Bolt 9 with 0 Static Field points on the first rows (6133 L39960, V for clvl 7; clvl 13 plan line says `Charged Bolt/9`).
- Realistic or not: two clvl 13 runs took her to 53% and 54% (V, table above) with a hero that ran out of belt healing, not mana, so the target is not out of reach at clvl 13 with more potions or a better approach. At clvl 6 to 8 with 81 to 90 life and 55 mana she is not (all six attempts at clvl 6 to 10: 0 kills, boss life 84 to 100% at the end; V). Whether clvl 15 to 16 would kill her is U: no run attempted her there. A Fire/Charged-Bolt-only plan against 50% resists is a long mana race (SME doc `docs/sme/blood-raven-caster.md` section 4 says "expect to spend 100+ mana", tagged U/S there).

## (4) Do the Paladins fail the same way?

- 6121 (clvl 9) and 6123 (clvl 8) each killed her on attempt 1 (V: `boss run ... killed: true`, 6121 L75664, 6123 L45460), in 92 and 118 game seconds. 6121: arrival life 100, one drop to 58 (L75184), two healing drinks (L75254-L75420), her life 100 to 93 to 47 to 14 to 7 to dead; `loot` phase life 61%. 6123: life 72 to 67 at drinks, four potion events in two pairs, her life 74 to 35 to dead.
- Same signatures (V): `preset 1/805 not found` (both); the `hazard:adds` phase; a `threatDodge kill-shooter` evidence line; the same add crowd. What differs: melee damage against 0% physical resist (she resists elements, not physical per the SME doc, U) and no mana line to run dry. So the failure signature is class-specific (mana, element resist, one target at a time), not a shared bug in locate.
- The shared pieces do show up in the Paladin Smith runs: `town trip due` x2, `safety drink-life`, `safety town-portal` (6121 L169742-L175895, V), and in 6123 (L137365-L149961, V). The Sorceress 6133 Smith runs show the same four cause strings plus `no progress` (L592527-L602922, V). So the Smith cancels are class-independent and are a different card.

## Ranked fixes (nothing implemented)

1. **Data, scenario or per-caster knob (lowest risk, Sorceress-specific):** stop relaxing the kit below what the observed fights burn. Evidence: clvl 6 to 8 attempts gave 0 damage to her and 91 to 100% life at every end; clvl 13 reached 53 to 54% and ended on belt healing 0. Set `boss.brPotions` to 6 to 8 and `boss.brManaPotions` to 3 to 4 for the scenario (knobs in `internal/env/tuning_boss.go:26-47`, defaults at `internal/task/gate.go:30`; the brgate commit moved the floor to 11 and parked six runs, `slecon-gates-audit.md` row 2), with a floor of about clvl 10 to 12 (the point where her life dropped to 84% and below). Build-specific: casters only (the knob is per caster flag). Risk: the old park loop (a gate stricter than a kill-capable hero) returns if the floor is set above 12.
2. **Code (investigation first): the main attack.** 49,585 Fire Bolt attacks against 23 Charged Bolt with 5 to 9 points in Charged Bolt and 0 in Fire Bolt (V counts), plus a planner that agrees on Charged Bolt (V). Find which profile row the recert Sorceress runs on (`internal/combat/classdata/profiles.json`, Sorceress profiles) and why the cast list picks Fire Bolt. Data or code depends on the finding (U). Build-specific; low risk if only the profile order changes; medium if the picker code changes. Highest payoff, most uncertain.
3. **Code, general: the out-of-mana back-off may step onto a level exit** (`internal/combat/resource.go:~339-353`, `awayPoint`): add exits and the arena edge to the validity test, or refuse targets within a few subtiles of a map exit. One of eight runs (6133 a1) ended this way (V). General (every class has a mana-less path); small, test with a fake map; low risk.
4. **Code, boss script policy: bring the retreat forward.** The boss Hazard and retreat rules (`internal/boss/act1.go:93-105`) walk to the entry and drink at a life threshold; only one run (6132 a3) logged `retreat 1: back to the entry 6,62`. The hero is cut off by `portalGuard`/`meleeCastGuard` once 6 adjacent undead stand next to her (L310401-L310402, V), after which the emergency `town trip due` cancels the run anyway. Rule: when belt healing is 1 and she is above 60%, retreat to the entry or town before the crowd is on top of the hero. Per-boss data in the `Script` struct, so mostly data; the rule in `run.go` would be code. Risk: medium (attempt budget, `brMaxRetreats` 2, `slecon` note that the loop must not bleed gold).
5. **Data: the preset id.** Check what `734@-59,97` is in the d2d world preset list and add it (or fix the negative origin) so the script walks to the spawn first (`act1.go:44`, `:95`). The fallback works (V), the gain is the first look 2 to 5 game seconds earlier. Low risk, build-neutral. Last because locate does not fail.
6. **Parked, not a fix here:** the Smith cancels (`town trip due`, `safety`, `no progress`) are class-independent (Paladins too, V above); a different card in the bot lane.

## Open questions

- Which combat profile the recert Sorceress actually runs, and why Charged Bolt gets 23 attacks (U).
- Why the scenario `build` key and the allocator disagree (known, gates-audit row 8) and whether the SL Start table (Charged Bolt 3, Static Field 4 at clvl 10) would change the add crowd (Static Field halves life percent; U).
- Whether a clvl 15 to 16 Sorceress with a full belt kills her; no run tried (U). An earned run on a knob set from rank 1 would answer it.
- The phantom second `Blood Raven` at negative coordinates in the boss view (cause U).

Nothing here was verified live; all results are from the night cache logs listed above (read only) and the tree at the branch base.
