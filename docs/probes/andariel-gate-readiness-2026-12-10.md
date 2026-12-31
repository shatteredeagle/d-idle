# G1 Andariel gate readiness, Paladin and Sorceress (2026-12-10)

> status: superseded in part 2026-12-27: G1 evidence is no longer invalidated automatically by a config-hash change; the impact note decides (docs/decisions.md 2026-12-20 line, amended 2026-12-27).

> status: current, docs only, nothing run (card g1ready). Tags: V = read in the named file this session, S = derived from V numbers (arithmetic mine), U = unverified or estimate. Classic 1.14d engine d2d, no D2R facts. Times EST. Companions: [gate-evidence-plan](../process/gate-evidence-plan-2026-12-10.md) section 1, [night-plan-v2](night-plan-v2-2026-12-10.md), [andyrecert-runbook](andyrecert-runbook.md), [phase2 interim](../research/phase2-interim-results-2026-12-09.md), [risk register](../research/earned-run-risk-register-2026-12-10.md) (rows A1-4 and X5 point here).

## 1. Short answer

| | Paladin | Sorceress |
|---|---|---|
| Best Earned rate on any engine | 9 of 9 kills (control, seeds 2620-2628) | 4 of 4 kills (control `-b`, seeds 2721-2724) |
| Measured on the shipping engine `e882f88b` | 0 runs | 0 runs |
| Measured on `e1c33aac` (the engine of the flip, same game rules) | 0 Earned runs (control seeds 3020, 3021 are only commands in the doc) | 0 |
| Gate-grade count today (valid Earned, shipped engine) | 0 of 10 | 0 of 10 |
| Tonight (night 1) can add | about 8 to 10 runs | 4 runs (6110-6113) |
| Earliest MET | morning 2026-12-12, needs both nights clean | same |

V sources: phase2 interim section 2 (rates), `docs/probes/fork-flip-2026-12-09.md` ("Re-baseline commands (NOT run)"), `release/gates.json`, gate-evidence-plan section 1. Today `docs/probes/andariel-table-*.md` does not exist, so G1 reads MISSING (V `ls`, gate-evidence-plan gate table).

## 2. What the gate says (V)

- `release/gates.json` G1: "Andariel kill, 8 of 10 seeds per class, shipping engine"; evidence file glob `docs/probes/andariel-table-*.md`, marker `^GATE G1: MET`.
- Owner decision 2026-12-04 (`docs/decisions.md`, testrules): first-release pass = 8 of 10 fresh seeds per class, one attempt per code version, runner-judged. 2026-12-08 owner: the 8 of 10 rule counts strict Verified only, "Verified from gate" never counts (run-labels.md section 6). The recert rows are fresh hero, zero setup writes, so the expected label is Earned (runbook), which `docs/process/run-labels.md` section 4 says is reported with confidence intervals while "the 8-of-10 pass rule stays on strict Verified until Earned has enough data". So the label the gate counts is a judgment the judge script makes for you: `andyrecert.py` counts Earned only (V `andyrecert.py` docstring), not strict Verified. U whether the owner accepts Earned for the rule; ADR 0037 item 2 says only that the table "stays hard".
- ADR 0037 (V `docs/adr/0037-...md` item 2): the Andariel table (8 of 10 per class on the shipped engine) stays a hard gate. Item 5: stable 0.1.7 = the 0.1.6 rc contents, evidence bound to commit 1767faa24 and config hash bfaf8094fdc6 carries over; config-changing branches (opener1 Sorceress default build, andyarms) wait for 0.1.8.
- What counts as a kill (V `andyrecert.py`): `boss_killed` assert ok, ledger label Earned, writes after start 0, engine equals the pin. VOID (no measured event, window cut, other engine) is skipped and replaced by a spare. MET needs 10 valid runs per class and at least 8 counted kills each.

## 3. Evidence today, per class

All numbers from phase2 interim section 2 unless another file is named. All those runs: label Earned, writes after start 0 (V), engine `d7e6d7769` (`rebase-20261130`), host mostly the M4 (macOS build) for controls, NOT the Linux engine the gate uses.

### Paladin (row `level.fresh-andariel-b`, seeds 2620-2628)
| arm | n | kills | deaths | virtual min to kill (min / median / max) | label | engine |
|---|---|---|---|---|---|---|
| control `-b` | 9 | 9 | 0 | 372 / 456 / 463 | Earned | d7e6d7769, M4 x9 |
| nofloor, potion, chicken (treatments, not the shipped config) | 3 + 2 + 2 | 3 + 2 + 2 | 0 | 394-616 | Earned | d7e6d7769, mixed |

- V: 9 of 9, tight (IQR 13 vmin). The recert row `level.fresh-andariel-b-recert` is a copy of the control row with the shipped config (V `levelfresh.json`, runbook), so the control is the right predictor, but it ran on another engine and build tree (`tree-7be77c52ed28`; 8 of 9, seed 2628 `tree-d418cd2bdf62`).
- Older: Paladin T18 kit, 2 of 3 on seeds 104-106 (`andariel-recert-paladin-2026-12-03.md`): SETUP-EQUIPPED and later declared exploratory by the methodology review, not gate evidence (V).
- Wall time (V phase2 section 6, runbook): 20 to 50 min on the M4 at pace about 13.5; 64 to 96 min on the Linux worker (runbook S).
- Open unmeasured risk: A1-4 of the risk register (U) and fight-row sensitivity to engine rebases (`fork-flip` "a rebase moves single-cast rows"). The e1c33aac and e882f88b monster-think changes (Andariel `5ef931dcf`, Fallen Shaman, Fetish) are named in `fork-flip` as not exercised by its smoke; the Andariel row is the first test of them (V fork-flip).

### Sorceress (row `level.fresh-andariel-sorc-b`, seeds 2721-2724)
| arm | n | kills | deaths | virtual min to kill (min / median / max) | label | engine |
|---|---|---|---|---|---|---|
| control `-b` | 4 | 4 | 5 (1,1,2,1) | 1931 / 2259 / 2402 | Earned | d7e6d7769, M4 x4 |
| `-nofloor` | 4 | 4 | 16 | 1262 / 1562 / 2950 | Earned | M4 x1, Linux x3 |
| `-potion` | 4 | 4 | 10 | 1859 / 2325 / 3859 | Earned | M4 x3, Linux x1 |
| `-chicken` | 2 | 2 | 6 | 2172 / 2312 / 2452 | Earned | M4 x1, Linux x1 (2829 later RED `potion-not-drunk`, 2828 VOID at the 600 min wall cap; V night-plan-2026-12-10) |
| `-sorc-c` (other build, not the shipped one) | 5 | 5 (one RED run still killed) | 12 | 1319-2457 | Earned | M4 x5 |

- V: all kills are counted, but only 4 control runs on the very row the recert copies. Same-row n is the smallest of any cell.
- Earlier, before the fixes: arm A (default `sorceress_normal30_atk`) 0 of 4 and the first earned seed 2710 died twice to adds with the wrong skill table (V `sorc-earned-2026-12-07.md`, `earned-sorc-andariel-2710-2026-12-07.md`); fixed since (card sorcaheadhold). Seed 2722 (pre-gearScore, Unverified, 6 deaths, vmin 2551) is not in the control (V phase2 section 2).
- Sorceress deaths: 1.25 per control run, 2.5 to 4 per run in the treatment arms (V). A kill with deaths still counts; the margin to a miss is unknown (U).
- Slow path: 2722 lost about 1800 game minutes to the life-100 road guard (V `sorc-b-slow-2026-12-08.md`); 2720 on the other table never met it. U whether the guard can still bite a recert seed: it is still in `admission.json` and the row uses the same table.
- Wall time is the real exposure: virtual minutes to kill range 1262 to 3859 (V), at the planned about 6 virtual s per wall s that is 210 to 640 wall min against the 490 min start-by rule and the 08:30 `timeout` (S, night plan v2 sections 3 and 4). Run lengths at or above about 3000 vmin cannot finish in the window even when started at 00:00 (S). In the phase 2 data 1 of 19 Sorceress kills exceeds 3000 (3859; 2950 is close) (S). Such a run is VOID, not a miss, and costs a night.
- Sorceress not on the Linux d2d with the shipped engine yet: Linux Sorceress runs took 3.4 to 7.8 h wall (V phase2 section 6), the longest was cut by a 4 h TTL on 12-08.

## 4. Engines (V)

| engine | what it is | Andariel evidence |
|---|---|---|
| `d7e6d7769` rebase-20261130 | every phase 2 run, all 60-odd Earned rows above | all of it |
| `e1c33aac0` rebase-20261208 | the lab default since the 12-09 flip; differential smoke only (Blood Moor, 2 seeds), oracle 221 of 224 cells match, the 3 misses explained (fork-flip) | none; control seeds 3020 and 3021 were "NOT run" |
| `e882f88bd` line-20261209 | the shipped line: e1c33aac0 plus 11 commits, no game-rule file changed (fork-flip, `git diff` of 17 files, S) | none. `andyrecert.sh` refuses any binary whose name lacks `e882f88b`; the build exists (V night-plan-v2 prereq 1, night-preflight item 2: sha256 a176430d...) |
| `d2d.current` link | still `e1c33aac` as of the preflight; flipped at 23:30 to e882f88b (night-preflight). The drain ignores the link and uses `PG_D2D_BIN` | |

Reading (S): three engines in 24 hours means the 13 of 13 is evidence about the bot and the route, not the fights of the shipped engine. The Andariel think commit (`5ef931dcf`) lies between d7e6d7769 and the shipped line (V fork-flip), so the Andariel fight itself changed.

## 5. What tonight measures (V night-plan-v2, preflight)

| item | value |
|---|---|
| window | 00:00 to 08:30 EST, 510 min, worker host, up to 8 concurrent |
| Sorceress | 4 runs, seeds 6110-6113, all start 00:00; 4 of 10 tonight, 6 remain for night 2 (U night plan) |
| Paladin | 2 extra slots from 01:00 only if the speed reading is at least 5.6 virtual s per wall s and load per core at most 1.5; 8 to 10 runs if clean, 0 if not (U) |
| engine, label | `e882f88b`, expected Earned, writes after start 0 |
| spares | Paladin 6120-6123, Sorceress 6130-6133; replace VOID only |
| what a kill-free VOID costs | a run alive at 08:30 is killed with no `rc` line, redone next night |

Sample size per class after tonight (S): Paladin up to 10 of 10 valid (needs no VOID), Sorceress at most 4. G1 cannot read MET after night 1 for Sorceress under any outcome. After night 2 with 6 Sorceress slots it can, with no VOID: the gate-evidence plan says the earliest MET is about 08:30 on 12-12 (V).

## 6. Statistics: what 8 of 10 can and cannot prove (S, arithmetic mine)

Exact (Clopper-Pearson) and Wilson 95 percent intervals for a true kill rate p:

| result | exact 95% | Wilson 95% |
|---|---|---|
| 10 of 10 | 69 to 100% | 72 to 100% |
| 9 of 10 | 56 to 99.7% | 60 to 98% |
| 8 of 10 | 44 to 97.5% | 49 to 94% |
| 7 of 10 | 35 to 93% | 40 to 89% |

- 8 of 10 does NOT prove a true rate of 80 percent. The one-sided 95 percent lower bound on 8 of 10 is about 49 percent. It cannot rule out a coin flip (p = 0.5 passes 8 of 10 with probability 5.5 percent, so a lucky coin flip is rare, but a 60 percent hero passes 16.7 percent of the time and a 70 percent hero 38 percent).
- What it can say: the hero reached and killed Andariel in a fresh run 8 times in 10 on this engine and these seeds; against a true rate of 50 percent or lower it is a real test (about 5 percent to pass by luck).
- The pass chance as a function of the true rate (P of at least 8 of 10): p 0.95: 99 percent; 0.9: 93; 0.8: 68; 0.7: 38; 0.6: 17; 0.5: 5.5 (S). So the test is lenient to a true 80 percent hero (fails him a third of the time) and also passes a true 70 percent hero about 4 times in 10. It is a smoke test with a floor near 60 percent, not a proof of 80.
- Relation to existing data (S): 9 of 9 Paladin and 4 of 4 Sorceress on d7e6d7769 give one-sided 95 percent lower bounds of about 72 and 47 percent (0.05^(1/n)). The Sorceress control (4 of 4) alone cannot support a claim of 80 percent either.
- A fair claim in the notes (S): "Andariel killed in k of 10 fresh seeds per class on the shipped engine"; avoid "80 percent" and avoid "reliable". Run-labels section 4 already requires intervals with Earned results.

## 7. What a 7 of 10 night means, and the fallback

| fact | source |
|---|---|
| 7 of 10 in one class: the judge prints `PARTIAL`, the file is written, G1 stays PARTIAL, so the stable cut is blocked | V `andyrecert.py` docstring, `gates.json` |
| rule "one attempt per code version": a second batch of 10 on the same code is not a second attempt; the owner's rule would need a new code version | V decisions 2026-12-04 item 1 |
| a code change that moves the config hash invalidates all hash-bound evidence (G1 both classes, G2 to G5) and this is what X5 in the risk register warns about | V risk register X5, ADR 0037 item 5 |
| ADR 0037 item 2: Andariel table stays hard; no owner-written wording for a softer G1 exists in `docs/decisions.md` or the ADR | V grep, U no other record |

So the file record has no fallback. What is available, as options for the owner (U, all require an owner decision, none is recorded):
1. Ship 0.1.7 as the rc line only (no stable), fix the miss cause, rerun in a new version (0.1.8), which ADR 0037 item 5 already plans for the held branches.
2. Reword the gate per class, for example "stable notes claim only the class that passed" (gate-evidence-plan section 1 already proposes that the stable notes claim Sorceress and Paladin only, open question 3 of the promote doc). A class that failed would be left out of the claim, not the gate (U).
3. Lower the pass line (7 of 10) after the fact: not supported. Moving a pass line after seeing the data defeats the point of the rule and the statistics above show 7 of 10 is within noise of 8.
4. Count more seeds (the registered spares) to turn 7 of 10 into 8 of 11: not allowed by the judge (first 10 valid runs per class; a kill beyond them is ignored, V `andyrecert.py`).

Read each failed seed's cause first (S): a VOID is not a miss; a death on a route problem (road guard, quest hop) differs from a fight loss to Andariel and the judge's `miss` note names the assert value. The classification tells whether fix 1 changes the config hash.

## 8. Evidence still missing for G1

| gap | Paladin | Sorceress | owner |
|---|---|---|---|
| any Earned run on engine e882f88b (recert) | all 10 | all 10 | tonight's drain, then the judge writes `andariel-table-e882f88b-<date>.md` (`GATE G1: MET|PARTIAL` is written by the script) |
| the shipped config is the recert row's config (default Sorceress table is `sorceress_normal30_atk`, the row uses `sololeveling_sorceress_leveling` via `-b`) | n/a | U whether the owner accepts `-b` as "shipped"; risk: the held opener1 branch changes the default after the cut (ADR 0037 item 5) | coordinator: say it in the table header |
| host: gate runs are on the Linux worker, controls were M4 | no same-seed cross-host pair exists; spread across hosts of 25 percent on Sorceress vmin could not be ruled out (V phase2 section 3) | same | n/a, accept or run a pair |
| fight check on the changed Andariel code (`5ef931dcf`) | not measured | not measured | tonight is the first one |
| Sorceress wall-time headroom | n/a | 1 of 19 phase 2 kills exceeds what 510 min holds (S); the start-by rule only lets Sorceress start before 00:20 | night 2 plan with 6 slots |
| wall/speed reading | see night-plan-v2 section 4 | same | 01:00 check |
| statement of the label accepted (Earned, not strict Verified) | U | U | owner, one line |
| classifier: `compare.py` counted two kills wrong (V phase2 section 1); `andyrecert.py` counts from the `boss_killed` assert, which is the fix | covered | covered | none |
| the risk register has no G1 row | add A1-4 follow-up: "G1 table" with source this file | | coordinator |

## 9. Reading (S, U)

Paladin: strong prior (9 of 9, 0 deaths, tight timing) but on another engine, so the night is a real test of that engine only. A pass at 8 of 10 is likely (about 90 percent if the true rate is 90 percent, S) and a miss would most likely come from a change in the Andariel fight code rather than the route.
Sorceress: weaker prior (4 of 4 with 1.25 deaths per run, the slow, wide timing), a larger exposure to the wall window (a VOID costs a night) and only 4 runs tonight. The realistic outcome of night 1 is "Sorceress 4 runs, k kills", not a gate verdict. Report the Sorceress k out of the first 4 plainly, not "on track".
