# E4 Failure history: bot failures caused by OUR rules or structure (2026-12-20)

Reader E4, read-only. Tags: V checked (file/command/record named), S read in a doc, U not checked. Introduction dates = first commit that adds the symbol/file (`git log -S`, V, origin/main). Detection dates = date of the record that names the problem. Units: bot.log is WALL time, bot timers/journal virtual. Not covered: kind=bot-fix card sweep beyond the 5 cards below (75179/80/85/86 and 5420), docs/g1-log.md (not read), the five Fable review docs only for fbsafety/fbloops/project-review headings.

Sources: handoff `~/.cache/tick/coordinator-handoff.full-2026-12-20b.md` (and 20c for shrine/belt), `docs/probes/{safereplay,sorceress-deaths,project-review,fable-review-fbsafety,act2-code-vs-sololeveling}-*.md`, cards TASK-75179/75180/75185/75186/5420/75240.

## Table: each failure, root-cause class, intro, found, how

Class codes: A estimator disagreement between layers; B rule priority/ordering/deadlock; C missing data / never-wired feature; D invented gate without measurement; E units/clock confusion; F duplicated source of truth; G silent fallback; H test-only fakes / hidden real path.
Found-by: E = earned run (zero writes), P = probe/log replay (offline), R = reading code/docs.

| # | Failure (evidence) | Class | Introduced | Found | Lag d | By |
|---|---|---|---|---|---|---|
| 1 | Portal cast guard overstates damage: `expected damage N over 6.0 s` median 5426 predicted vs 2.3 points observed over 6 s; off by 2-3 orders (points read as percent) (S safereplay Table 4; V monDmgPct opt-in added 12-08, castGuardMode knob 12-18 `git log -S`) | A, E | 2026-11-15 (portalguard WIP, V) | 12-18 (fbsafety R, safereplay P); in a run 12-20 | 33 | R then P |
| 2 | 129-virtual-minute crowd stall RN6181: portal refused 17691 expected dmg vs life 93, fallback walk chain stalled (S handoff 16:57) | A, B | same guard, 11-15 | 12-20 | 35 | E |
| 3 | Guard "no monster within 8 subtiles", applied upside down (strict above chicken line, waived below), four ungated portal paths (S fbsafety finding 2) | B, F | 2026-10-30 (crowdAdjacent in snapshot, V) | 12-18 | 49 | R |
| 4 | TP scroll vs potions shop-order deadlock RK6186C: gold 106, shop buys 2 Minor Healing before the scroll, tp 0, mode-no-exit 1578 s, 73 deaths, zero Andariel attempts, run VOID (S handoff 14:00-14:03; V card 75180 result) | B, F (two "can pay" tests: guard gold>=kitTPGold vs shop price+2 potions) | 2026-10-31 (potionsFirst + tpScrollPotions, V) | 12-20 | 50 | E |
| 5 | Route waiver flapping at gold ~100: waiver fires 54x, refuses at 106; other arms 935/681/1091 refusals, waive 21-34 (S handoff 14:04) | B, D | 12-18 (brokeWaiveMin, V) | 12-20 | 2 | E |
| 6 | Trip-due / safety cancels end boss fights from outside: 14 of 18 RN6180 misses, RN6178 near-kill lost at boss 0% rounded, life 52% (S handoff 16:28; V card 75185: emergency trip cancelled boss script even with gold that bought nothing). Partial misread first: "premise false" for routine trips (S 16:06) | B, D | 2026-10-30 (snapshot) | 12-20 | 51 | E |
| 7 | Floors block roads: field-started walks skip admit rows (hopfloors, U source for a level-11 floor); maxLife 210 bypass; Act 2 floors 14/16/18/20/24/28 "all U", SoloLeveling has no clvl/potion/resist/life gate on any Act 2 script (S act2code, handoff lines 15, 86) | D, B | admit 11-26; hopGuardWhy 11-29 (V) | 12-20 | 21-24 | R |
| 8 | Admit rows not binding on hopGuardWhy: it only softens potion floors in the field, no verdict for missing portal (S docs/research/paladin-clvl20-stall.md:49; V grep hopGuardWhy) | B, F | 11-29 | 12-11 probe, 12-20 | 12-21 | R |
| 9 | Missing Nova band: planner shadow plan=Nova/7 vs profile Charged Bolt agree=false, mana_starved every clvl 14-18 tick; SoloLeveling uses Nova from clvl 12; typical Andariel attempt <5% dmg (S handoff 12:47; V card 75179 merged) | A, C | 2026-10-30 (profile) | 12-20 | 51 | E (44 attempts) |
| 10 | Shrines never used: shrinePick required `o.Mode != 0` skip but d2d reports mode -1 (S handoff 19:17, card 75240 branch ready; U whether d2d ever reports a real mode; docs show -1 for preset objects, V quest-drill-matrix 11-23 line 60) | C, H (code tested with fake modes) | 12-05 (shrinestep.go, V) | 12-20 | 15 | R of earned logs |
| 11 | Belt swap click lifts the worn belt (beltToPack clicks paper-doll slot, beltrepair.go:91-121): still failing RK6186C 109/109, RN6180 118 after card 5420 only made it harmless (S handoff 19:02; V card 5420) | C, H | 11-12 (beltrepair.go, V) | 12-07 (earned sorcearned) ; reconfirmed 12-20 | 25 | E |
| 12 | Drink doubles: 100 of 241 healing drinks within 0.5 s (76-110 ms apart), 139/197 in-window at life>=30% where our rule says wait (S handoff 16:10); cause: drinkMode had no spacing, potionGapMs read only by safety()/drinkIfDue; emergency lifted same-tier wait with no gap (V card 75186 result) | B, F (two callers) | 2026-11-11 (potionEmergencyPct, V) | 12-20 | 39 | E |
| 13 | Summoner floor 28 vs Duriel 24 inversion (Summoner required for seven_tombs) (S handoff 86) | D, F | 11-26 | 12-20 | 24 | R |
| 14 | Arrival-crowd rule ours, breaks cube and amulet (S handoff 86; knob arrivalRowOff added 12-12, V) | D | 11-26 (V) | 12-12 knob, 12-20 | 16-24 | R/P |
| 15 | Build-drift hard invariant: risk of false positive (key clvl+unspent; S docs/invariants.md:34). No documented case; U | D (risk) | 12-07 (V) | not found | - | - |
| 16 | Waypoint ids duplicated in nav/waypoint.go:15, areas.json, quest/act2.go, task/act2.go; no test; Act 3/5 already disagree (S handoff 85) | F | 2026-10-30 (V) | 12-20 | 51 | R |
| 17 | Town opens a portal that the bot does not enter: 98 of 230 Sorceress deaths (43%), nav fight returns unmapped combat error so failFight fights next to the open portal; 44 more (19%) cast sent, click dropped (S sorceress-deaths section 3) | B, F | 2026-10-30 (mapCombatErr in snapshot, V) | 12-18 | 49 | P (log parse 241/241) |
| 18 | Safety ladder keyed on life percent, actions differ in time: from 40% line median 2.56 s left, portal cast median 2.6 s; 84% of 639 deaths could not finish a 6 s cast (S safereplay Table 3) | D, E | Initial | 12-18 | ~49 | P |
| 19 | D2BOT_RUN is a behaviour switch in play code: measured run plays different config than packaged app (gear, repair, quest givers) (S project-review Q2-1/Q1-2) | F, H | 2026-11-01 (V) | 12-18 | 47 | R |
| 20 | Silent Sorceress defaults (5), archetype ignoring error reads unknown class as melee (S project-review Q2-3, handoff 85) | G | Initial | 12-18, 12-20 | ~49 | R |
| 21 | Nine wall-clock ceilings in default unit tests (S project-review Q2-4) | H | n/a | 12-18 | U | R |
| 22 | Class blindness: tpbuyfirst class-blind; Barbarian buys Double Swing by 12 but profile casts Bash until 18; Necro one Teeth band vs plan Corpse Explosion from clvl 15 agree=false; Paladin respec disabled vs SoloLeveling clvl 19 Hammer (S handoff 88, 94, 100) | A, C | Initial (tables) | 12-20 | ~51 | R |
| 23 | Act 2 admission rows all "evidence 1 / SME ballpark"; no Act 2 quest has an earned record; ~40 Act 2 cards in Verify (S handoff 81, 85) | D, H | 11-26 on | 12-20 | 24 | R |

## Counts by root-cause class (23 rows; primary class, then with co-causes)
- Primary: A estimator disagreement 4 (#1,2,9,22), B ordering/deadlock/priority 7 (#3,4,5,6,8,12,17), C missing/never-wired 2 (#10,11), D invented gate without measurement 6 (#7,13,14,15,18,23), F duplicated source of truth 2 (#16,19), G silent fallback 1 (#20), H test-only fakes 1 (#21), E units/clock 0 primary.
- With co-causes: A 5, B 11, C 4, D 10, E 3 (#1,2,18), F 9 (#3,4,8,12,13,16,17,19,22), G 1, H 5 (#10,11,19,21,23).

## Detection lag (introduction to finding), days, 18 values from rows with both dates
Values: 2, 15, 16, 21, 24, 24, 24, 25, 33, 35, 39, 47, 49, 49, 50, 51, 51, 51 (18 values). Median 37 days (V computed from `git log -S` dates above; dates of intro are the first commit adding the symbol, not the exact line). Rules that existed from the snapshot (10-30) have a lag capped by the repo age (about 51 days).
Two groups: rules added in the last 3 weeks before 12-20 were found in 2-24 days; rules from the 10-30 snapshot or 10-31/11-01 waited 47-51 days.

## Found by (of 23 rows, primary mechanism)
- Earned run (zero writes): #2, 4, 5, 6, 9, 11, 12 = 7 (plus #1 confirmation).
- Probe / log replay: #1 (safereplay), 17, 18 = 3.
- Reading code/docs/cards: #3, 7, 8, 10, 13, 14, 16, 19, 20, 21, 22, 23 = 12.
- Not found / risk only: #15 = 1.
Pattern (V from table): every deadlock/stall/cancel (B-class, #4,5,6,12) was found only by an earned run; every duplicated-source or silent-fallback (F, G) was found only by reading; estimators (A) split between earned and reading. 11 of the 23 are tagged U/"merged, not verified live" for their fix (cards 75179/80/85/86 results say "merged, not verified live", V).

## Observations (max 10)
1. Most failures live where one concept has two or three owners: "can pay for a TP" (guard gold>=kitTPGold vs shop price+2 potions), "may I leave" (guard, admit rows, hopGuardWhy), "expected damage" (guard vs HitDamage vs monDmgPct), drink spacing (guard reflex vs fighter loop). Each fix card in the last 3 days added a shared helper (PortalWhy, drinkTooSoon).
2. Rules added late (waiver 12-18) broke within 2 days; each new waiver/knob was reached by a new interaction (tpbuyfirst needed because the waiver existed). Dark knobs (castGuardMode, brokeWaiveMin) exist for exactly these.
3. Several gates have no measured basis: Act 2 floors 14/16/18/20/24/28 "all U", hazard abort 3 potions "unmeasured", stage line 40-45% "ours". SoloLeveling has none of them (S handoff 47, 86).
4. The earned run is the only detector for deadlocks; only 7 of 23 found that way, and arms cost hours of wall time and about 50 days of latency.
5. Fix status is almost all "merged, not verified live"; the cast-guard estimator was shown wrong on 12-18 and the stall happened again 12-20 on a pin with castGuardMode 0 (default unchanged, V handoff line 4 and 194).
6. Failure #17 (98 deaths) comes from an error type that is mapped in one adapter and not another: structural, not a knob.
7. Premises were wrong twice in the same session (boss-cancel "premise false", then analysis showed emergency trips; drink "pinned fights" mostly artefact 19:04): rule diagnosis from log counts needs the journal, not the first line count.
8. Class data lag: Barbarian, Necro, Paladin tables disagree with the profile in the same way Sorceress did (A-class), so the Nova-band finding likely repeats for the other classes (U).
9. Shrine code tested with fake modes passed since 12-05 and never fired live: test fakes matched the code's assumption, not d2d (U whether d2d ever reports real modes).
10. Not found yet: build-drift false-positive risk, duplicated waypoint ids drift between Act 3 and 5 (S: "already disagree").
