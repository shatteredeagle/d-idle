# The melee floor of the underground_passage road: is 180 life at clvl 7 right?

> status: current (agent meleefloor, branch agent/meleefloor, 2026-12-08). Docs only: no Go change, no live game, no run launched. Author: Claude (agent meleefloor).
> Tags: V = read in this worktree (file, commit or arithmetic named); S = secondary (another doc, or general public D2 knowledge not fetched); U = unverified, inferred or from memory. Target: classic 1.14d, not D2R.

## 1. Answer

The row is wrong for melee: V no melee class except a Barbarian that spends every point on vitality can have 180 max life at clvl 7, so the row cannot be met by any realistic table, and it was not derived from a measurement. Recommended: keep the level (melee 7) and set `minMaxLife.melee` to 120 (U; the proof run in section 7 decides between 110, 120 and 130). The caster row (100 at clvl 8) stays: sorcvit proved it on a real run (section 5).

## 2. Where 180 and 7 came from (V, git)

- The level 7 and the kit (2 healing, 1 portal) come from commit be597ac7a (toolstrade69, 2026-11-25): file `internal/plandata/earlyroutes.json`, comment "Numbers: SME ballpark, U (monster levels there are 6 to 7 in Normal)". Trigger: a clvl 4 Paladin with no potions died to Vile Hunters on the way to the Dark Wood (Questy bed). So level 7 is an SME guess for a clvl 4 incident; no measurement.
- The life floor was added by toolstrade72 (6d5d90635): "max life 110 melee, 70 caster: a clvl 8 Paladin with 69 life died twice in the Dark Wood" to Treehead WoodFist's pack; the file comment says "SME: under 110 is not fit, U". That is one hero with 69 life at clvl 8. V arithmetic (charstats, section 4): 69 is exactly the Paladin's clvl 8 life with ZERO vitality points (55 + 7 x 2). The incident hero was a test hero that had put nothing into vitality, not a build table.
- The step 110 -> 180 (melee) and 70 -> 100 (caster) is commit e53248e51 (toolstrade75, same day, 20:03 EST). Its message names no death and no log line; it bundles a stale-pack portal fix and the corpse-run exemption. docs/research/fable-logic-review-2026-11-25.md lists it as exhibit G ("a hand-tuned number chasing a sample of one", sections 2.2 and 2.3, V) and says the survival model that computes the margin for every area logged `word=safe` beside it.
- admit1 (5dcf5c205, 2026-11-26) moved the numbers "unchanged" into `internal/plandata/admission.json` and tagged the row `evidence 1`, `evidence_ref "single incident: needs seed set"` (V). docs/design/admission-p4.md repeats the row (V). No doc cites a Kolbot or SoloPlay life threshold for this road (U: grep of docs/ found none; the repo's Kolbot-derived level plan, docs/levelplan3.md, has only level floors).
- Verdict: 110 is SME U from one incident; 180 is an unexplained increase; neither is derived from a survival measurement or seed set.

## 3. How the floor is used (V, code)

- `internal/admit/admit.go` lines 139-140: the road refuses when `v.MaxLife > 0 && v.MaxLife < rd.MinMaxLife[archetype]` and says `life N needed for the underground_passage road (max life M)`. `MaxLife` is the hero's live max life, so item and charm life count (this is the allowance the triage calls gear).
- It covers areas 10 (Underground Passage level 1) and 5 (Dark Wood, "its only way in" in the comment of earlyroutes.json). Rows apply in Normal only and never to a corpse run or the owner's try anyway (admission.json comment).
- Offline: `internal/reach` computes max life per table and clvl and `go run ./cmd/reachcheck` fails a table that does not reach the row by its level; `docs/probes/reachtest-triage-2026-12-08.md` triages 131 flags (39 REAL, 92 GEAR-DEPENDENT with a 60 life gear allowance, U); 14 of the 39 REAL come from this row (as the brief says; I did not recount them).
- Cost in a real run (S, docs/probes/sorc-b-slow-2026-12-08.md): the caster form of the same guard refused 1412 times in one run (`route guard (life 100 needed for the underground_passage road (max life 48))`) and sank the run to a slow Stony Field loop. A Paladin test hero hit it as `life 180 needed ... (max life 55)` (docs/probes/lab-night-results-2026-11-28b.md, V line 156).

## 4. In-game life: what a melee hero really has (charstats, V arithmetic)

Gains are V (charstats.txt extract, `internal/reach/charstats.json`: LifePerLevel 8 quarter points = 2 per level for Barbarian, Paladin, Amazon, Assassin; LifePerVitality 16 = 4 per point Barbarian, 12 = 3 per point the other three). The level 1 pool (55 Barbarian and Paladin, 50 Amazon and Assassin) is S (public class tables), not a charstats column. 5 stat points per level. Items ignored; "allowance" = 60 life from gear, charms and a merc-free hero, U (the triage's number).

| class | clvl 7 no vit | clvl 7 half points in vit | clvl 7 ALL points in vit (ceiling) | clvl 12 all-vit | clvl 14 no vit / half / all |
|---|---|---|---|---|---|
| Barbarian | 67 | 127 | 187 | 297 | 81 / 209 / 341 |
| Paladin | 67 | 112 | 157 | 242 | 81 / 177 / 276 |
| Amazon, Assassin | 62 | 107 | 152 | 237 | 76 / 172 / 271 |

(V: computed with the reach formula `start + ((clvl-1)*lifePerLevel + vitPoints*lifePerVit)/4`; the Sorceress model of this formula was V against two real runs by sorc-b.)

Consequences (V arithmetic):
- 180 at clvl 7 is above the all-vitality ceiling of Paladin (157), Amazon (152) and Assassin (152). Only a Barbarian that dumps every point in vitality reaches it, and the repo's two tables that do (`barbarian_melee_normal30`, `sololeveling_barbarian_start`) read 187 at clvl 7. Even with the 60 allowance, a 120 life table is needed.
- The plan itself disagrees with the row: docs/levelplan3.md puts the Dark Wood slice at clvl 8-11 with Treehead floor 8 (I, S for this doc); the default Paladin table (`paladin-normal30`, V reach curve) has 132 life at clvl 8 and first meets 180 at clvl 13, five levels after the plan sends it there.
- Table curves at clvl 7 / 8 / 10 / 14 (V reach curve, my run this session, no gear): paladin-normal30 121/132/154/201; sololeveling_paladin_hammerdin 157/174/178/240; amazon_bow_normal30 152/169/203/241; assassin_fireblast_normal30 122/139/173/226; barbarian_frenzy_guide 115/125/145/185; barbarian_warcry_endgame90 135/157/201/289; paladin_hammerdin_guide 67/69/73/93; sentry and multishot 62/64-79/98-113/166-172; sololeveling_barbarian_whirlwind and sololeveling_paladin_smiter 67/69/73/81.

## 5. The caster comparison (floor 100 proven)

- V (docs/probes/sorc-b-slow-2026-12-08.md): run 2720 (`sorceress_normal30_atk`) had 124 life at clvl 9 and 168 at clvl 13 and never met the guard; the SoloLeveling run 2722 sat at 44 to 56 life through clvl 13 and was refused 1412 times. Per the coordinator brief (S, not re-read): after the sorcvit table reorder the Sorceress 2720 earned run reached clvl 15 with 0 deaths in 37 min. The sorcvit test pins 100 life by clvl 8 and 190 by clvl 15 (V `internal/plandata/sorcvit_test.go`).
- What that proves: a caster with at least 100 life at clvl 8 and about 190 at clvl 15 does not die on the road. It does not prove 100 is the MINIMUM safe number (no hero below the floor was allowed in, so there is no measured death below it). U.
- Caster:melee ratio. Sorceress life ceiling at clvl 8 is 117 (V arithmetic), Paladin 174. The caster floor equals 85 % of the caster's all-vitality ceiling. 180 for a melee hero at clvl 7 is 115 % of the Paladin ceiling, so the same relative strictness would put melee at about 130 to 150 at clvl 8. Melee stand in the pack and take more hits, so a ratio of 1.2 to 1.5 above the caster is plausible (U). Against that, the row's own Act 2 siblings are lower: `act2_sewers` melee 120 at clvl 14 and `act2_halls_of_the_dead` 160 at clvl 20 (V admission.json), for monsters about 8 to 10 levels higher than the 6 to 7 of the Underground Passage (U for those mlvl).

## 6. What a veteran would do (S/U, general public D2 knowledge, not fetched this session)

- U: in Normal the usual advance into the Dark Wood and Underground Passage is clvl 8 to 10 for a Paladin or Barbarian with roughly 130 to 200 life including gear, a full belt and a Town Portal; the Treehead WoodFist pack and Vile Hunters (ranged) are the known killers, and the stop is "do not enter with few potions" more than a life figure.
- U: Barbarians are the only class that is comfortable at 180 that early; Paladins use Defiance/Vigor and Holy Fire later and rely on life from gear.
- The player's real safeguards are the kit (2 healing, 1 portal, already in the row) and a retreat rule (boss.retreat), not a life number alone. The row's kit part is the part that matches the original incident (no potions at clvl 4).

## 7. Recommendation

1. `minMaxLife.melee`: 180 -> 120, `minLevel.melee` 7 unchanged. Reasons: (a) 110 is the only SME-derived number (U) and 120 adds a 10 life margin; (b) it is 1.2x the caster's proven 100 (U); (c) it is reachable at clvl 7-8 by the default Paladin table (121 at 7, 132 at 8, V) and by the default Barbarian and Amazon tables; (d) item life only adds (V code, MaxLife is live).
2. The answer is NOT "the row is right and the tables need vitality": only a few tables are low on vitality because they are guide tables (paladin_hammerdin_guide 67 at clvl 7, whirlwind and smiter 67): those stay below even 120 at clvl 8 and are real vitality gaps of the table, fixed in the table by moving vitality ahead as sorcvit did, or covered by the planner's points decisions (resource.pointsDecisions, U). With 120 at clvl 7-8, no table's shortfall exceeds the 60 allowance except the guide tables above, so the melee underground_passage flags of reachcheck would drop from 31 (V, run this session) to 14 (V arithmetic on the section 4 curves at clvl 7; the 14 are tables below 120: the guide, endgame90 and SoloLeveling leveling tables), and every one of those 14 is within or near the 60 allowance except the 62-67 life ones.
3. Do NOT edit the row on this document alone: the file's own rule is "a floor changes only with the margin model or a seed set, never one death" (P10, V admission.json comment). Step 4 is the seed set.
4. Change `evidence_ref` to name the seed set and this doc when the row changes.

## 8. How to prove it with Proving Ground (not launched)

All existing rows, seeds already registered (V `tools/provingground/scenarios/levelfresh.json`, `data/seeds/heldout.d/slgear.json`):
- Control, arm A: `level.fresh-andariel-a` (Paladin, default table, `leveler.gearScore` not set, seeds 2600 to 2605), on a binary with `minMaxLife.melee` 180 (today's main).
- Treatment: the same row, same six seeds, on a branch whose `admission.json` and `docs/plan/data/admission.json` carry 120. Paired by seed. Second build: `level.fresh-andariel-b` (sololeveling_paladin_start, 157 at clvl 7) on the same six seeds, to show the lower floor also lets the vitality-heavy table through unchanged.
- Barbarian: no fresh-campaign row exists (V: levelfresh.json has Paladin and Sorceress only). Needs a new row, a clone of `level.fresh-andariel-b` with `matrix.classes` Barbarian, `trigger.build` `barbarian_frenzy_guide` (115 at clvl 7, the case the new floor still blocks until about clvl 8) and four seeds registered first in a new `data/seeds/heldout.d` file (a separate card; not created here).
- Record per run (tools/provingground/levelfresh.sh report): count of `route guard (life N needed for the underground_passage road` lines, game minute and clvl at first entry to areas 10 and 5, deaths and chickens in areas 10, 5 and the Catacombs, game minutes to clvl 10, 14 and 18, `writes after start: 0`.
- Pass criteria (proposed, U): zero deaths in areas 10 and 5 over 6 seeds on the treatment arm (the control's count is the baseline; the Questy evidence is 5 deaths in one day at 69 life), refusals of the road near 0 after clvl 8, first entry at clvl 8-9 instead of 13, and no new death class in the Catacombs. Fail: two or more road deaths in the treatment arm that the control lacks, then raise to 130 and rerun on seeds 2606-2607 spare (only if registered).
- Run only in the 23:00-07:00 EST window with the capacity check (private ops rules); a fresh Paladin run is about 600 wall minutes per the row's budget, so two arms of six seeds is a night of at most three runs at a time: schedule as a card.

## 9. Open questions

- Do the real Paladin and Barbarian runs ever reach the road with fewer than 60 gear life? Unknown: no `minute` line of a melee earned run was read for this doc (U).
- The level 7 floor is also an SME guess (clvl 4 incident); the seed set would give the first measured first-entry level.
- Is the survival model (`bot.zoneModel`, `word=safe`) a better judge than a life number for this road? Out of scope; fable-logic-review P4 asks for it.
