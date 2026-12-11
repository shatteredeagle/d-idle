# What the G1 recertification claims, and whether tonight's rows can pass (2026-12-10)

> status: current, docs only, nothing run (card g1meaning). Tags: V = read in the named file or `ps`/`ls` this session, S = derived (reasoning mine), U = unverified. Classic 1.14d engine d2d. Times EST. Companions: [andariel-gate-readiness](andariel-gate-readiness-2026-12-10.md), [m4-act2-andariel-stall](m4-act2-andariel-stall-2026-12-10.md), [run-labels](../process/run-labels.md), [andyrecert-runbook](andyrecert-runbook.md).

## 0. Short answer

1. The brief's premise is half wrong, and the correction matters: the recert rows have NO standard setup kit. They are the pure earned path (fresh level 1 hero, no gold, no potions, no merc, no gear tier, zero setup writes). If G1 reads MET it means an EARNED hero killed Andariel, which is the strong claim, not the weak one. The risk is the opposite of silent kit dependence: the rows are the same economy that stalled the two Act 2 runs, so they can fail honestly.
2. The Act 2 stall ran on the same shipped engine `e882f88b` with the same start, knobs and build as the Paladin recert row (V `~/.cache/act2m4/jobs.txt`). Both runs: 0 kills, 11 attempts. All 13 earned kills ever recorded (9 Paladin, 4 Sorceress) were on the old engine `d7e6d7769`. I would not predict MET tonight or on 12-12 for the Paladin (S, section 3).
3. Two plumbing problems found while checking, independent of the economy question (section 5).

## 1. What a recert row starts from (V `tools/provingground/scenarios/levelfresh.json`)

| item | `level.fresh-andariel-b-recert` (Paladin, seeds 6100-6109) | `level.fresh-andariel-sorc-b-recert` (Sorceress, 6110-6119) |
|---|---|---|
| `pre` | `{"hero_profile": "banked"}` only: no level, gold, items, belt, merc, quests, waypoints, `gear_tier`, `gate_profile` | same |
| hero | fresh level 1, town start, "kit earned by play" (row `provenance`) | same |
| build | `sololeveling_paladin_start` | `sololeveling_sorceress_leveling` |
| knobs | `quests.board`, `resource.pointsDecisions`, `resource.gearDecisions`, `boss.retreat`, `leveler.gearScore` all 1 (default shipping config, no treatment) | same |
| driver | board-taps: den_of_evil, sisters_burial_grounds, search_for_cain, forgotten_tower, tools_of_the_trade, sisters_to_the_slaughter | same |
| budget | 4000 virtual min, 600 wall min, stop 90 s after `boss_killed` | same |
| asserts | `no_writes`, `boss_killed` Andariel | same |
| `expect_label` | Earned | Earned |

`banked` means "every point left unspent" (V `docs/process/proving-ground.md` section on `pre`); on a level 1 hero it writes nothing, and `docs/process/test-heroes.md` lists such rows as truly zero-write (V). No merc: the bot hires nothing at start and the first Act 2 hire window (Rogue Encampment, free Rogue) is not part of this chain (S; `merc=none` in the act2 stall logs, V).

## 2. Label: Earned is achievable, Verified is not

- Verified (kit) needs a declared `pre.gear_tier`; Verified from gate needs `pre.gate_profile`. These rows declare neither, so they can never read Verified or Verified from gate, whatever the outcome (V run-labels sections 1, 5, 6).
- Earned needs: fresh hero, zero writes after start observed, scored equip (`resource.gearDecisions` 1 and `leveler.gearScore` 1: present), registered seed (present, `data/seeds/heldout.d/andyrecert.json`), clean tree, commit on origin/main, runner judgment (V run-labels section 1). All achievable; the judge refuses a kill that is not ledger-labelled Earned (V `andyrecert.py` `judge_run`).
- Label rule tension, needs an owner word (V + U): run-labels section 4 and decisions 2026-12-06 and 2026-12-08 say the 8-of-10 rule "stays on strict Verified until Earned has enough data" and "counts strict Verified only". The recert judge counts Earned only, and these rows cannot be Verified. ADR 0037 item 2 says only that the table "stays hard". The coordinator's weekly review chose the Earned path (card andyrecert). The memory rule "gates never depend on drops" (user, 2026-12-04: unkitted earned runs are informational, never gates) points the other way. Nobody has written down that the earned path now IS the gate. Ask once, in the morning (section 4).

What G1 claims, exactly (V `release/gates.json` G1, `andyrecert.py`, seeds file): "Andariel kill, 8 of 10 seeds per class, shipping engine"; Paladin and Sorceress only (the other five classes are not in the table); each counted kill is `boss_killed` ok, ledger label Earned, writes after start 0, engine equals the pin `e882f88b`; MET needs 10 valid runs per class and at least 8 kills each; a VOID run is replaced by a spare, a cap or death-loop run that never kills is a miss. One attempt per code version.

## 3. Can the rows pass? Prediction from code and data

Evidence for the earned path killing Andariel (V `docs/research/phase2-interim-results-2026-12-09.md`, readiness doc): Paladin `-b` 9 of 9, median 456 virtual min, 0 deaths, clvl 18; Sorceress `-b` 4 of 4, 1931 to 2402 vmin, 1.25 deaths per run. All on engine `d7e6d7769`, mostly the M4 macOS build.

Evidence against (V stall doc and `~/.cache/act2m4/jobs.txt`): the first two earned Act 2 Paladin runs (seeds 2800 and 3800, jobs started 17:06 and 17:07 on `engine=shipped-e882f88b`, commit `362e2fcbc`) reached clvl 18, then looped: `route guard (N healing potions < 5..7); needs 150-210 more gold`, gold 22 to 26, belt 0 to 6, `merc=none`, 11 failed Andariel attempts, chicken 222 to 272 times, lowest Andariel life 48 percent. Never a kill.

What differs between those rows and the recert row (V `levelfresh.json`): only the tap list (adds `radament`; 3800 also `tainted_sun,horadric_staff`), the missing `stop_on`, a 6000 vmin cap, and the engine/commit. Radament is an Act 2 quest, so it cannot change the Act 1 route before Andariel (S). So the discriminating variables are the engine and the bot tree: `d7e6d7769` (all kills) against `e882f88b` (0 for 2). The shipped line contains the Andariel monster-think change `5ef931dcf`, which `fork-flip-2026-12-09.md` says its smoke did not exercise (V). Candidate cause, U: the new Andariel plus adds (8 to 27 around her) outpace a hero with 4 to 9 Minor Healing potions.

The route guard does not help the recert row, it is the same guard (V `internal/bot/andarielfloor.go`, `routeguard.go`): floors `andariel` 11 without a merc, 10 with one (V `internal/plandata/boss_levels.go`: paladin and sorceress {rec 14/13, floor 11/10}), plus the potion count and gold needed (`andarielKitOn`: 8-potion boss kit, V comment). The row neither bypasses the guard nor provides potions or a merc. A hero that reaches clvl 18 with an empty purse is held by `needs_gold_farm` exactly as in the Act 2 runs; in the Act 2 runs the hold was a loop, not a stop, so the run burns its wall cap.

Prediction (S, not a measurement): Paladin, two shipped-engine earned runs with this start, 0 kills. If the engine is the cause, the true rate is far below 0.8 and G1 will read PARTIAL; if the stall is specific to the Act 2 tap path or those seeds, the old 9 of 9 still says about 0.9 (lower bound 72 percent). I cannot split these from the files. Sorceress: 4 of 4 on the old engine, n too small (lower bound 47 percent), and at most 4 to 6 runs tonight: it cannot read MET before 12-12 whatever happens. Chance that both classes reach 8 of 10 on this engine: low, in my judgment below one half (U, a judgment, no model behind it). The first two Paladin results tonight decide the reading; two quick misses should be read as "Act 2 stall reproduces on the recert row", not as seed noise.

## 4. Morning wording for the owner

Do not let "GATE G1: MET" be quoted bare. The evidence file header and the release notes should say:

- If MET: "G1 MET: on engine e882f88b, N of 10 fresh heroes per class (Paladin, Sorceress) killed Andariel in Normal with no setup writes, no starting kit, no merc and items and potions only from play (label Earned, writes after start 0). Other classes are not covered." That is the strong claim; it is only true when MET.
- If PARTIAL: "An earned hero does not yet reliably kill Andariel on the shipped engine (K of M)." Never "with the standard setup kit"; no recert row has a kit. A kit claim would come from the Verified-from-gate or SETUP-EQUIPPED rows, which are separate evidence (Paladin T18, 2 of 3, smoke only; V `andariel-recert-paladin-2026-12-03.md`).
- Tell the owner plainly: "G1 does not depend on a kit or a gold route; it IS the earned economy. The two earned Act 2 runs (same engine) stalled at the potion and gold floor, so a miss tonight is a product signal, not a harness flaw. Waiver does not apply: ADR 0037 has no 7-of-10 fallback."
- Ask one question: does Earned count for the 8-of-10 rule, given decisions 2026-12-06 and 2026-12-08 name strict Verified (section 2)?

## 5. Plumbing found while checking (V `ls`, `ps`, code)

1. Stale claim dirs. `~/.cache/andyrecert/sum/` holds four empty `level.fresh-andariel-sorc-b-recert-611{0..3}.claim` directories (dir created 09:54, V `ls -la`), no run folders, no running drain (V `ps`). `andyrecert.sh slot` skips any seed whose `.claim` exists (mkdir fails), so the drain starts the Sorceress at 6114, which matches the dry run in night-readiness (V). `queue()` lists only the ten primary seeds, never the spares: with 6110-6113 claimed and never run, Sorceress has 6 runnable primaries (6114-6119) and the judge can reach at most 6 valid runs: G1 Sorceress is INCOMPLETE regardless of night 2 (S). Fix before 00:00: `rmdir` the four claim dirs (nothing of any run is in them), or run the four as "VOID" explicitly. I did not touch them (read-only brief).
2. Label basis: Earned needs a clean tree and a commit on origin/main on the drain host (V run-labels section 1). Any local edit to the repo checkout the drain runs from turns every run Unverified, and the judge then counts a kill as a miss. Check `git status` there before 00:00 (U whether done).

## 6. Proposed gate wording (not applied)

`release/gates.json` G1 title today: "Andariel kill, 8 of 10 seeds per class, shipping engine". Proposed: "Andariel kill by an earned hero (no setup kit), 8 of 10 fresh seeds per class (Paladin, Sorceress), shipping engine, Earned". The marker line (`^GATE G1: MET`) stays. Same phrase for the header that `andyrecert.py report` writes ("Rule: 8 or more Earned kills of 10 valid runs per class (writes after start 0)" already says Earned; add "no starting kit, no merc"). Needs the coordinator and the owner's answer to the Earned question first.
