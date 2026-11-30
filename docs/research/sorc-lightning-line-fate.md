# Sorceress Lightning line without Lightning, Chain Lightning and (before Andariel) Nova: what the catalog entries become (boltline, 2026-11-30)

> status: research, decides nothing, applies nothing. Author: Claude (Sonnet 5.5), internal agent run, card `boltline`. Offline only: no game, no Go change, no plan JSON change. Question from the coordinator: tables `fallback-lightning`, `-v2`, `-v3` can no longer buy Lightning or Chain Lightning (blocked in d2d, `didle.cap/2`, TASK-1294) and Nova is unlock-gated until Andariel (`unlocks-sorceress.json`); branch `agent/skb-sorc-lightning-plans` (TASK-1348) swapped those rows for Fire Bolt / Ice Bolt and an SME called that split a bad build.

Tags: V = read in this worktree or run here (file or command named), S = secondary (a repo doc that cites a primary), U = unverified or from memory. Target classic 1.14d. Savecraft's Diablo II module is D2R only (reference list: Drop Calculator, Ground Truth; V, `list_games d2r`) and carries no skill tables, so it was not used for numbers; any D2R-only fact is flagged.

## 1. Verdict

Order of preference holds as asked: **(a) a Charged Bolt line**, with these corrections to the sketch:

1. Lightning Mastery is not a leveling skill here. Skills.txt `reqlevel` 30 (V `internal/leveler/buildv3_test.go` v3Req, "V by sk_pass_tbl.py"), so its first point is clvl 30 at the earliest. It is a late sink only, and the Fire/Ice Bolt swap makes it worse: mastery boosts lightning only (S `docs/research/sk-lightning-trace.md` Q5 "Lightning Mastery ... applied once ... when the missile is made"), so the swap pays 20 points for a passive that does not touch the Fire or Ice Bolt it just bought.
2. Charged Bolt gets its only synergy from Lightning (+6 %/level, S sk-lightning-trace.md Q5, "Charged Bolt: Lightning blvl x 6 %"). With Lightning banned the line has no synergy at all. That is a real weakness and is stated in section 5; it does not make (b) better, because Fire Bolt and Ice Bolt also lose their synergy sources in a mixed table (they are fed by Fire Ball / Meteor and Ice Blast / Glacial Spike, S `docs/sme/class-sorceress.md`).
3. Static Field is NOT gated by Andariel. The unlock table gates it on `boss:bishibosh|waypoint:cold_plains` (V `internal/plandata/unlocks-sorceress.json`, tag S). Nova is gated on `boss:andariel`. One Static Field point is also Nova's prerequisite (V `docs/sme/class-sorceress.md` table: Nova needs Static Field, reqlevel 12; v3Req has no Nova row, so the replay rule must be given one, see 3.2).
4. Do not retire (c) and do not fold (b): the swap table over-invests in two bolts that cost almost nothing and leaves the main attack at Charged Bolt 12/13 while its clvl 30 pool is 93 mana (section 3). The Charged Bolt line gets Charged Bolt to 20 by clvl 25 and keeps one attack skill that scales.

(b) is acceptable only as a deliberate Fire-line variant, which already exists as `sorceress_fire_normal30` (V `internal/leveler/sorclightning_test.go` lists it as a Lightning-free table). Folding the Lightning entries into it adds nothing; retiring them (c) would drop the catalog entries `fallback`, `-v2`, `-v3` that existing characters and `docs/buildv3.md` still name. Recommendation: keep the three names, replace the broken rows with the table in section 4. `fallback` (legacy) and `-v2` need the same row substitution; their stat columns stay (the v2/legacy tables were not replayed here, U).

## 2. Charged Bolt facts used (1.14d)

| Fact | Value | Tag |
|---|---|---|
| Required level, prerequisite | 1, none | V `buildv3_test.go` v3Req |
| Mana | 3.0 + 0.5 per extra level (L1 3.0, L8 6.5, L13 9.0, L20 12.5) | S `docs/research/sorc-skill-matrix.md` 3.2 "[I; ... formula]"; the same "3 mana plus 0.5 a point" in `docs/sme/class-sorceress.md:81`. Not read from Skills.txt in this run: no extracted table on this host (U for the csv) |
| Bolt count per cast | `min(24, 3 + (L-1))`: L1 3, L13 15, L20 22 | S sk matrix 3.2 (I from Skills.txt) |
| Damage per bolt | `EMin 4 EMax 8` at L1 giving 2-4, L20 13.5-15.5 before synergy | S sk matrix 3.2 (I) |
| Cast time | SC, 13 ticks | S matrix (V K1) |
| Hit pattern | bolts fan out and wander; which monsters each bolt can hit, spread and lifetime not traced | S matrix: "not traced [U]"; d2d reading of FUN_005c9290 never differentialled |
| Synergy | Lightning +6 %/level only (no Lightning, no synergy) | S sk-lightning-trace.md Q5 |
| Static Field | mana 9 flat, radius 5 + (L-1) subtiles, damage 25 % of current life, floor Normal 0 / NM 33 / Hell 50 on the expansion | V `static-field-chill-trace.md` via matrix 3.5 (read + run) |
| Nova | mana 15 + 1 per level (15 / 24 / 34 at L1/10/20), needs Static Field, reqlevel 12 | S `docs/sme/class-sorceress.md` skill table |
| Sorceress mana | start 35, +2 per clvl, +2 per Energy point | S `docs/sme/class-sorceress.md:15` (T); not re-read from charstats here |
| Mana regen | `max(maxmana/3000, 1)` 256ths per frame, 25 fps: a full pool in about 120 s (multiplied by `(100 + stat 27)/100`) | V read `docs/research/sk-mana-trace.md` row Regen (the bot's own model is 100 s, S B-finding there) |
| d2d status of Charged Bolt | implemented (`kScatteredBolts`); not blocked, played in every Sorceress soak | S matrix 3.2 (b), 3.2 (d) |
| Fire Bolt / Ice Bolt cost | 2.5 and 3.0 flat | S matrix 3.1 (D5.a V: mana 35 -> 32), SME table |

Warmth (mana recovery) is used as a point sink in the candidate; its numbers were not looked up (U), and Warmth is free in the unlock table (V `unlocks-sorceress.json` mustFree).

## 3. Mana cost per cast against the pool

Method (V, run in this worktree, offline, nothing committed): a temporary test file in `internal/leveler` (deleted before commit) reused the repo's `replaySkills` body with a table directory override (`LoadBuild(name, dir)`), the real `v3Req` rule plus rows for Fire Bolt, Ice Bolt (clvl 1) and Nova (clvl 12, needs Static Field) added to the rule, and the modelled quest points (Den 7, Radament 20, Izual 33; the SKPASS schedule used by `TestBuildV3SpentInTableOrder`). Cost formulas are the section 2 values; pool = 35 + 2 (clvl - 1), no Energy and no gear (the v3 rows put 0 into Energy, V rows). "Regen s" = seconds of natural regen to pay one cast at that pool. Command, per table: `BOLT_DIR=<table dir> go test -p 1 -run ZZBoltline -v ./internal/leveler` (per-package, the small build host-safe). Three tables compared: v3 as it is on main (Lightning line), the swap on `agent/skb-sorc-lightning-plans`, and the candidate in section 4.

With quest points:

| clvl | pool | v3 main: attack, cost, casts/pool | swap: Charged Bolt, cost, casts/pool | candidate: Charged Bolt, cost, casts/pool, regen s |
|---|---|---|---|---|
| 10 | 53 | CB L8 6.5, 8.2 | CB L8 6.5, 8.2 | CB L8 6.5, 8.2, 14.7 |
| 20 | 73 | CB L13 9.0; Chain L3 11.0, 6.6 | CB L13 9.0, 8.1 (Ice Bolt L3 3.0) | CB L16 10.5, 7.0, 17.3 |
| 25 | 83 | Chain L8 16.0, 5.2 | CB L13 9.0, 9.2 (Ice Bolt L8) | CB L20 12.5, 6.6, 18.1 |
| 30 | 93 | Chain L12 20.0, 4.7 | CB L13 9.0, 10.3 (Ice Bolt L12; mastery L1) | CB L20 12.5, 7.4, 16.1 |
| 40 | 113 | Chain L20 28.0, 4.0 | CB L13 9.0, 12.6 (Ice Bolt L20) | CB L20 12.5, 9.0, 13.3 |

Without quest points the candidate reaches CB L19 at clvl 25 (cost 12.0, 6.9 casts per pool), the same shape two levels late. The replay refused no point in either run (`refused: []`), after the Lightning Mastery rows were moved to clvl 32 so the point arrives at clvl 30 (see 3.2).

### 3.1 Reading

- At clvl 30 the candidate's attack costs 12.5 (13.4 % of the 93 pool, 7.4 casts per pool) against the main-table Chain Lightning's 20 (21.5 %, 4.7 casts). Chain Lightning was the tightest spell in the repo; Charged Bolt L20 is 37 % cheaper at clvl 30 and wins the "casts per pool" count the SME cares about ("potion-fed", `docs/sme/class-sorceress.md:79`).
- Bolts per cast: L20 22 against the swap's L13 15 (S formula), so damage per mana is better on the candidate (cost per bolt 0.57 vs 0.60 mana at L20 vs L13; per-bolt damage 13.5-15.5 vs about 9-11, S matrix). The comparison assumes every bolt hits; the real hit rate is untraced (U).
- The swap spends its extra points on a cast that costs 3.0 (Ice Bolt) that cannot be combined with Charged Bolt's growth. Its Charged Bolt sits at L12/13 from clvl 17 and is the same attack through clvl 60. That is the SME's split: two attacks half-developed and a passive aimed at nothing it bought. Ice Bolt L20 at clvl 40 is a valid cheap finisher (3.0 mana, 37 casts per pool) but with no cold synergy (no Ice Blast, Glacial Spike) it is a 3-5 to about 38-50 damage bolt (S SME table).
- 12.5 mana at 93 max means about 16 s of natural regen per cast at clvl 30 (V regen model, 120 s fill). The bot must still potion or rest: that is the same dependency as any Sorceress (S SME). Warmth (4 points in the candidate) is the cheap relief; its size is U.

### 3.2 Test-tooling gaps found

- `v3Req` (V `internal/leveler/buildv3_test.go:15`) has no Fire Bolt, Ice Bolt or Nova row, so `replaySkills` refuses those points; the swap branch's own tests pass because they use other helpers (S). A Nova row needs the unlock model: use `replayUnlocks` (V `unlocks_test.go:87`) for the gated rows.
- Quest points pull rows forward by about two levels after clvl 20. A reqlevel-30 row placed at row 30 is spent at clvl 28 and refused (observed in the first run: two Lightning Mastery points refused). Place such rows two levels late; v3 documents the same practice ("Lightning Mastery 1-5 at 31-35, spent at clvl 30-33", V v3 `note`).

## 4. Recommended table (plan JSON shape, NOT applied)

Same shape and stat columns as `build-fallback-lightning-v3.json` (98 rows, clvl 2..99; `class` sorceress, `combat` lightning, `respec` null, `schema` unchanged). Only the `skills` arrays differ. Compact form (a row range means one point per clvl; Den is the quest-tagged point as in v3):

```
clvl 2-4        Charged Bolt
clvl 5          Charged Bolt (quest "den_of_evil"), Frozen Armor
clvl 6          Frost Nova                   (unchanged from v3; Den-gated, a skipped Den flows to Charged Bolt)
clvl 7-10       Charged Bolt
clvl 11         Telekinesis                  (Teleport prerequisite)
clvl 12         Static Field                 (replaces Lightning; unlock boss:bishibosh|waypoint:cold_plains;
                                              a missing unlock flows to the next row; also Nova's prerequisite)
clvl 13-17      Charged Bolt
clvl 18         Teleport
clvl 19-25      Charged Bolt                 (replaces Chain Lightning 19-25; Charged Bolt 20 at clvl 25)
clvl 26-29      Warmth                       (replaces Chain Lightning 26-29; mana relief, level count U)
clvl 30-31      Static Field                 (to L3; replaces Chain Lightning 30)
clvl 32-51      Lightning Mastery            (first point spent at clvl 30 with the quest schedule; reqlevel 30)
clvl 52-61      Nova                         (boss:andariel gate: unlocked in practice long before 52; before
                                              that the point flows to the next row)
clvl 62-78      Static Field                 (to L20)
clvl 79-94      Warmth                       (to L20)
clvl 95-99      Frost Nova                   (filler, U like v3 rows 85-99)
```

JSON for one changed range, to show the shape (all other rows keep their `strength/dexterity/vitality/energy` values from v3):

```json
{ "clvl": 12, "strength": 0, "dexterity": 0, "vitality": 5, "energy": 0,
  "skills": [ { "skill": "Static Field", "points": 1 } ] },
{ "clvl": 19, "strength": 0, "dexterity": 0, "vitality": 5, "energy": 0,
  "skills": [ { "skill": "Charged Bolt", "points": 1 } ] }
```

Notes on the choices:
- Row 12 kept as the "Lightning slot" so rows 13..18 are untouched; v3 spent Lightning here only as the Chain Lightning prerequisite.
- Charged Bolt reaches 20 by clvl 25 (20 points by row 25, V replay: L20 at clvl 25 with quest points). v3 had it at 13 by clvl 17 and 20 only after clvl 60.
- Lightning Mastery moves from "to 5 at clvl 30-35" to 20 points over clvl 32-51. Two thirds of that is the same as v3; the point is that it is a lightning passive and the line keeps one lightning attack.
- Nova (S: 15 mana L1, 24 at L10) is sized as 10 points after mastery. It is unlock-gated, so the table is legal before Andariel (points flow). A Nova-heavy build is not claimed; its per-cast mana is above Charged Bolt's (24 at L10) and its synergy source is Lightning (banned) (S sk-lightning-trace.md Q5).
- No Lightning, Chain Lightning, Energy Shield (ES needs the banned skills, S SME), Fire Bolt or Ice Bolt rows. The leveler test guard (`TestSorceressPlanTablesSkipBrokenLightning`) would then see zero spends and `knownGap` can be emptied (TASK-1348 AC2).
- Combat profile: `sorceress/lightning` bands list Chain Lightning and Lightning gated by `requires`; TASK-1294 already removed them from bands and keeps both in `avoid` (V `sorclightning_test.go`). The profile's remaining order (Charged Bolt, Fire Bolt, Ice Bolt) works with this table: Fire and Ice Bolt stay in the profile as zero-point fallbacks the character does not own, so `PickAttack` drops to the staff when Charged Bolt is unaffordable (U, `docs/resource.md` low-mana ladder not re-read). A profile band for Static Field exists only on legacy characters; a fresh character with row 12 would start using `staticOpener` (S matrix 3.5, F1 resolved by `fixstatic`); that is an effect to check, not a change this doc makes.

## 5. Weaknesses of the recommendation (honest list)

1. No synergy for the whole line. A Lightning-free Charged Bolt loses the +6 %/level synergy (up to +120 % at Lightning 20, S). The d2d block makes this unavoidable; unblocking Lightning later (proof card per TASK-1348 AC1) would change the table.
2. Damage per cast is untested live: bolt count and damage per bolt are `[I]` from Skills.txt in the repo's own docs, not run here; the hit rate on a single monster is `U` (matrix 3.2). The comparison in section 3 is mana only.
3. Cast-time/step-rate: 13 ticks (S) with `castGapMs` 650 means a full pool is spent in about 5 s at 12.5 mana per cast; potion supply is the real cap (U for the bot's belt kit).
4. Nova at 15+ mana against a 93 pool and Static Field's 25 % life cut are both unproven on d2d (Static Field has PR #155 open, Nova "experimental", S `sorceress-table-plan.md` item 1).
5. `fallback` (legacy) and `-v2` were not replayed; their rows differ from v3 (Static Field at 6, Telekinesis at 10, Frozen Armor at 22 in legacy; matrix header). Same substitution should be replayed on each before applying.
6. Nothing here was verified in game. A Sorceress at clvl 19+ with Charged Bolt L16-20 has never been run live in a drill (matrix 3.2 (d): "per-cast mana / hp / missile-count drill: none").

## 6. Next steps (for the card that applies it)

- Apply the substituted rows to `build-fallback-lightning-v3.json` (and `-v2`, `fallback` after their own replay), empty `knownGap`, add a replay assertion that Charged Bolt reaches 20 at clvl 25 with the quest schedule and that no row is refused (extend `v3Req` with Fire Bolt, Ice Bolt, Nova).
- One live drill (instance owner's call) at clvl 20-25: Charged Bolt casts per kill and mana per kill against the swap table; that is the only evidence that would settle the damage question.
- Ask the SME about Warmth point count and Static Field at 12 (the opener only fires on elites and bosses, S matrix 3.5).
