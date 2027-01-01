# Program spec: a level plan for every class (0.1.9 Group 2)

> status: plan, docs only, nothing run, no data changed. Tags: V = read in a file this run (named), S = from a doc of ours (named), U = estimate or judgement, not verified. Target classic 1.14d. Inputs: docs/research/levelplan-sources-2026-12-10.md (branch agent/lpsources, #2798, not on main when this was written), barb-level-plan-proposal and barb-sololeveling-read, class-audit-{amazon,assassin,barbarian,druid,necromancer}, past-clvl30-continuation, skillcap-paladin-sorc, decomp71-skill-cap (all docs/research, 2026-12-10). The Barbarian spec of the barbspec agent has not landed (V: only docs/process/barbarian-support.md exists in that worktree); this doc uses the proposal instead.

> status: plan, superseded in part: class order by the owner order of 2026-12-15 and the per-act rule of 2027-01-01; the Barbarian rows by the 2026-12-20 SoloLeveling decision and audit Q4. Use as the data-work inventory only.

## 0. Starting point (V unless noted; all from the lpsources doc, sections 1 to 3)

- Only the Paladin row of `internal/plandata/levelplan-normal.json` is `active:true`. Every other class has an inactive review row of 15 or 16 slices.
- A class without an active row gets `ApplyFarmBand` bands: martial family (Paladin, Barbarian, Amazon, Assassin; 10 of 16 rows "copied from the shipped Paladin level plan v3 row") or caster family (Sorceress, Necromancer, Druid), plus the shipped Act 2+ progression rows and Den of Evil.
- An ACTIVE class takes ONLY its own slices (`stepsFor`, `internal/bot/plan.go:395`), so flipping `active:true` on a row that ends at `catacombs_late` drops the shipped Act 2 farm rows (U, read from code, not run). Act 2 slices must exist first.
- Only Normal has per-class data. Nightmare and Hell use `progression-nightmare.json` (20 rows, clvl 35 to 50) and `progression-hell.json` (19 rows, clvl 64+) for every class.
- Any edit under `internal/plandata/` moves `plan.tables_hash` (V `tablesHash()` in `internal/effcfg/effcfg.go`, per the Barbarian proposal section 1). Group 2 of 0.1.9 is where config-hash-changing data goes; every class activation needs fresh G1 to G5 evidence after the edit.

## 1. Order of classes

Confirmed against memory `d2-class-rollout-order` (owner 2026-11-08: Paladin and Sorceress first, then each other class one by one; do not start per-class fixes for the rest unprompted). This spec is the owner-requested start of that sequence, so it is the brief that authorizes the work; nothing starts before the 0.1.7 and 0.1.8 cuts.

| # | Class | When | Why this position |
|---|---|---|---|
| 1 | Paladin | already active; 0.1.7 | Own v3 rows (22 slices). Needs Nightmare/Hell only. |
| 2 | Sorceress | 0.1.7 evidence, 0.1.8 data | Caster bands equal its own rows before clvl 13 (V lpsources 3); one real fix: `sorceress_normal30_atk` is one Fire Ball point late at clvl 20 to 22 (V skillcap-paladin-sorc, "fix in 0.1.8, hash change"). Banking past clvl 30 only for a Sorceress locked on `sorceress_normal30_atk` (V past-clvl30 1, point 4). |
| 3 | Barbarian | 0.1.9 first | Owner order; proposal rows exist, paste-ready (V proposal section 4); stalls seen (Neo log, Stony Field at clvl 5). Needs Act 2 slices, a Blood Raven row. |
| 4 | Necromancer | 0.1.9 second | Class audit: default table obeys the cap (0 breaks in 29 rows), most developed minion code (V audit summary 2, 4); scope doc already lists cards N1 to N6 (V necro-rollout-scope section 5). |
| 5 | Amazon | 0.1.9 third | Row is a U copy of the Barbarian row; supply (quiver) is the blocker, not the plan (V audit summary 4: Andariel 2 of 8 at clvl 18, 3 of 8 at 22, quiver lost in 6 of 24 runs). TASK-204 amazonammo stays Proposed until her turn (S memory). |
| 6 | Druid | after Amazon | Default is a pure fire line with no Energy or defence skill; class SME path differs; no earned run (V audit summary 2, 5). |
| 7 | Assassin | last | Both default tables break the cap rule `clvl >= reqlevel + points held` (37 points, V audit verdict 1); trap planner only ever ran on a CHEATED hero. |

Open: the owner order after the Barbarian reads "then Necromancer, Amazon, Druid, Assassin" in the brief; the memory file only says "one by one". Positions 4 to 7 are therefore the brief's order, U for the owner's intent.

## 2. Per class: slices, who writes, evidence, effort

Common to every class (V lpsources 6 and the Barbarian proposal):

- Act 1 bands: the class's own row or proposal, entry/exit/kit levels per slice (table in lpsources 3).
- Act 2 slices: Rocky Dry Hills to Ancient Tunnels (areas 41, 42, 43, 44, 58, 61, 65), copied from the Paladin tail and reviewed per class; windows in the Barbarian proposal are the template (entry = Paladin entry + 1).
- A Blood Raven quest row (band classes have none; V lpsources 3).
- Nightmare and Hell: a shared slice set first (not per class; no per-class source exists, V lpsources 1), then per-class overrides only where a class audit shows a gap. This is NEW design with no source: needs an SME pass and a decision whether to create `levelplan-nightmare.json` / `levelplan-hell.json` or extend `farmband.json` `difficulties` (U, both are data edits).

Writers (all three roles per class, in this order):
1. `d2-sme` (advice only): per class entry levels, kit levels, exit levels, Blood Raven / Andariel readiness, Nightmare floors.
2. `d2-worker`: the data edit (JSON), the two-build tests (section 3), `go test -p 1` per package for what it changed, `tools/preflight-local.sh`.
3. Lint pass (can be the same worker, separate commit): `go run ./cmd/buildlint --class <class>` on the class tables (V cmd/buildlint exists on main), the decomp71 skill-cap replay (rule: nth point needs `clvl >= reqlevel + n - 1`, V decomp71 and skillcap-paladin-sorc), and the B5 stat gap noted by every audit (stat allowance credits the Lam Esen 5 from the first row; V each audit, summary 1).

Evidence a class needs to be called "supported" in a release (V `docs/process/didle-promote-rc-to-stable.md` G1, `gate-evidence-plan-2026-12-10.md` section 1):
- G1 row: fresh hero of the class kills Andariel in 8 of 10 registered seeds on the shipping engine, label Earned, writes after start 0 (`docs/probes/andariel-table-<engine>-<date>.md` with the class line). Note: 7 of 10 is PARTIAL, not accepted without an owner waiver (V cut-0.1.7-evidence-collection section on 7 of 10).
- An `actgates.json` / andyrecert row for the class (V: none exists for Amazon, Barbarian, Necromancer; Druid uses the generic caster 18; the Barbarian audit says the board applies melee 15/14 against an unwritten 26).
- A soak on the packaged app for the class (G2/G5 shape, V gate-evidence-plan) before the notes name it.
- Any CHEATED character is mechanics evidence only (V AGENTS.private provenance rule).

| Class | Data work (slices) | Class-specific blockers before activation | Agent-hours (U) | worker-host nights (U) |
|---|---|---|---|---|
| Paladin | Nightmare and Hell rows only | none for Normal | 4 (data) + 2 (SME) | 2 (G1 table) |
| Sorceress | fix `sorceress_normal30_atk` Fire Ball point; Act 2 slices; flip row | `freshBuild` vs catalogue default mismatch (V past-clvl30 point 2) must be settled by the owner | 6 + 2 | 2 (V gate plan: Sorceress took 2 nights for 10) |
| Barbarian | 16 proposal rows into own row or own family (V proposal section 3); Act 2; Blood Raven | B5 lint gap; `main_attack` dead data, Bash vs Double Swing disagreement (V audit summary 2); no actgates row (V) | 8 + 3 | 3 (best cell 2 of 8 at clvl 18, V audit summary 4) |
| Necromancer | Act 1 own row from review row; Act 2; Blood Raven | summon caps and census ids are U (V audit summary 4); `necromancer_poison_nova_sme` breaks the cap (14 row-levels, V audit summary 2); data-name drift (V audit summary 5); no andyrecert row | 10 + 3 | 3 (V necro-rollout-scope N1 one night, N6 two nights) |
| Amazon | Act 1 own row (U copy today); Act 2 | quiver supply line (`internal/supply/priority.go:14` lists `ammo` as future, V audit summary 4); B5; no survival model | 12 + 3 | 3 |
| Druid | rows from the review row; Act 2 | default table lacks Energy, defence and summon; shapeshift handling absent (V audit summary 2, 3); capability table says "never cast" though skill proof cast (V audit summary 4); no earned run | 12 + 3 | 3 |
| Assassin | rows; Act 2 | 37 points break the cap rule in both default tables; fire-skill name bug (`Fire Blast`, `Dragon Flight`) disables the immune workaround (V audit verdict 1, 3); trap planner never run earned | 12 + 3 | 3 |

Totals (U, sum of the table): about 64 agent-hours of worker plus 19 of SME, 19 worker-host nights, run one class at a time. The hours are my estimate by analogy to the Necromancer scope doc (which prices nights, not hours); no source prices agent-hours.

## 3. Shared infrastructure

### 3.1 Activation mechanism
`active:true` on the class row in `levelplan-<difficulty>.json` (V lpsources 1). One line per class per difficulty. Activation is a separate commit after the slices and tests are in, so a revert is one line. Alternative used by the Barbarian proposal: a new family in `farmband.json` (`"barbarian": ["barbarian"]`, removed from `martial`; V proposal section 1, `Families` rejects a class in two families, `farmband.go:79`). Recommendation (U): use the v3 row and `active:true` for every class so there is one mechanism, and shrink `farmband.json` to the Act 1 fallback of unsupported classes only; decide this before card 2.

### 3.2 The silent fallback is a build-flexibility bug (file a card)
AGENTS.md "Build flexibility": never fall back silently to another class's table. Today:
- `ApplyFarmBand` gives Barbarian, Amazon and Assassin the Paladin's numbers through the `martial` family (10 of 16 bands say "copied from the shipped Paladin level plan v3 row", V lpsources 1). Family lookup itself errors for an unknown class (V `farmband.go:137-147`), so the bug is that the FAMILY is the fallback, not an unknown class.
- `stepsFor` (V `internal/bot/plan.go:395`) returns shared progression rows for any class without an active plan; its comment says "it is never given another class's plan", which is true for v3 rows but not for the bands.
- Route and admission floors use only the `caster` trait, so Amazon and Assassin get Barbarian/Paladin floors although `MeleeTank` is false for them (V lpsources 4).

Guard to add (card 2 below): a plandata test that for each supported class, in each difficulty it ships, the steps come from a row keyed to that class (a `Purpose` containing `level plan v3 <id>` or an own-family band), and a fail-closed rule that a class not listed as `supported` in a new `classPlanStatus` table logs `level plan: class X on shared fallback` once per run (a visible, not a silent, fallback) and the plan page names it. Two-build rule: tests run Paladin plus one other class (V AGENTS.md).

### 3.3 Lint
Extend `cmd/buildlint` (V exists; the Amazon audit says its B5 is wrong and it lacks "main attack never bought", "catalogue vs Go default drift" and the skill cap, V audit summaries) with: B5 fixed (stat allowance limited to 5 per level plus quest credits at their quest level, not from the first row), B8 skill cap (decomp71 rule), B9 "hotkey or main-attack skill never bought". Each class activation card runs it with `--class <c>` and pastes the result line.

## 4. Wording for the 0.1.7 and 0.1.8 notes

Draft 0.1.7 already says "Supported classes: Paladin and Sorceress ... other classes ... are not tested for this release and may not clear Act 1" (V docs/releases/0.1.7-draft.md line 86). Recommended wording to keep (U, my draft):

> Only the Paladin and the Sorceress are tested to kill Andariel. The Amazon, Barbarian, Necromancer, Druid and Assassin can be played, but they use general level plans, not plans written for them: they may enter an area too early, die more, or stall. No Andariel result exists for them. Each gets its own plan in a later release; we will say so when its result is in.

Rules: do not say "supported" or "beta" for them; do not quote a number without its table; keep "Barbarian default is experimental" (V 0.1.7 draft line 71). 0.1.8: same paragraph, plus a line only if the Sorceress `normal30_atk` fix ships. Release notes belong to the cut cards, not this one.

## 5. First three cards (ready to assign)

All docs/data only; ids are suggestions (48100 was free across the worktrees at write time, V `ls`). Branches `agent/<name>`; Paladin and Sorceress cards keep their 0.1.7/0.1.8 timing.

1. **`lpguard` (d2-worker, Go test and a log line, no data):** the fallback guard of 3.2. Owns `internal/bot/plan_farmband.go`, `internal/bot/plan.go`, `internal/plandata/farmband.go`, tests `internal/bot/levelplanguard_test.go`, `internal/plandata/farmband_test.go`. Done when a two-class test (Paladin plus Barbarian) fails if a band-derived Barbarian step says Paladin, and the picker logs `class X on shared fallback`. Ships ON, no hash change (log and test only; U that no band data is touched). Effort about 6 agent-hours, no worker host.
2. **`lpact2` (d2-sme advice then d2-worker, data, 0.1.9 Group 2):** Act 2 slices (areas 41 to 65) and the Blood Raven quest row for every class, shared by the later activations, with a test that an active class keeps at least one row for every clvl 1 to 35. Owns `internal/plandata/levelplan-normal.json` and its test. Hash-changing. About 8 agent-hours, 0 worker-host nights (fresh G1 happens per class).
3. **`lpbarb` (d2-worker, data, 0.1.9 Group 2):** activate the Barbarian: proposal rows (V barb-level-plan-proposal section 4) with the SoloLeveling deltas (Double Swing from 12, Den deferred; V barb-sololeveling-read summary 3) checked by the SME, lint pass (buildlint, cap rule), two-build tests, `active:true`, then a fresh 10-seed Andariel table. Depends on 1 and 2. About 8 agent-hours plus 3 worker-host nights; "supported" only after 8 of 10 and a soak.

Questions for the coordinator: (a) v3 row vs farmband family as the one mechanism (3.1); (b) whether Nightmare/Hell get their own files or farmband difficulties; (c) the owner's order after the Barbarian (section 1).
