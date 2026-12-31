# Evidence matrix floor: 2 classes x 3 seeds (proposal)

> status: proposal of 2026-12-28 for the coordinator. Card evmatrix (TASK-76096). Owner decision 2026-12-28, relayed by the coordinator: non-release evidence claims need a matrix floor of 2 classes and 3 seeds instead of the "2-of-3 flake rule" (review item r1128-06-fix10). Read-only analysis, nothing run, no game. Tags: V verified by reading the file named, S secondary, U unverified.

## 1. Where the 2-of-3 rule lives today

- **r1128-06-fix10 itself is not in this repo as text.** (V) `git grep -i 'r1128-06-fix10'` finds only the card and `docs/research/fable-review-audit-2026-12-28.md` (lines 318 and 883): verdict `keep_open_owner`, value medium, effort medium, empty note. The source review (set r1128, section 06, the 2026-11-28 review) and the audit's per-item text are not committed (the audit says its "because" and citation columns live in a workflow output). U: what fix10 said word for word; this page infers it from the card title.
- **The private ops repo has no evidence flake rule.** (V) Its "flake" hits (`tools/flake_retry.py`, `tools/mergeq-flakes.json`, `tools/nightly_race.py`) are about CI and merge-queue test retries. Unrelated to evidence claims; do not touch.
- **The "2 of 3" that exists is the smoke bar** (V, read):
  - `data/seeds/heldout.json` line 8: `"pass_rule": "smoke only: boss killed on 2 of 3 held-out seeds (the release rule is release_rule)"`, seeds 101 to 103 (lines 3-7); line 18 (inside `release_rule.note`): "The 2-of-3 pass_rule and the results marked smoke below are smoke bars: they never support the word solid".
  - `data/seeds/heldout.json` lines 28, 36, 50, 252: per-row `pass_rule` / `outcome` "2 of 3" (Andariel smoke rows).
  - `GLOSSARY.md` line 321 (protected): "the older 2 of 3 is a smoke bar, never solid".
  - `docs/process/variable-control.md` line 22 (end of item 1): "The older 2-of-3 result is a smoke bar and never supports the word solid".
  - `docs/decisions.md` line 184 (2026-12-04, protected): 8 of 10 per class replaces it for release.
- **2-of-3 as an acceptance or evidence rule outside seeds** (V): `data/darklaunch/quests.stepExec.json` line 6 (`enable_criteria`: scenarios "green 2 of 3 runs each"); `data/capabilities/proven.json` line 66 (Paladin proof "pass in 2 of 3 seeds"). Rows of `docs/BACKLOG.md` saying "acceptance 2 of 3" are generated task-checkbox counts, not this rule.
- So the "flake rule" is a working convention, not one written clause: any claim "green 2 of 3" is tolerated as evidence (a third seed may fail and be called a flake). That is what the floor replaces. U: whether r1128-06-fix10 wanted exactly this; owner-confirmed by the decision above.

## 2. Definitions

**Evidence claim (proposed).** A statement that a behaviour, fix or arm works, that is cited as the reason to merge, flip a knob, graduate a switch, close a card as verified live, or list a capability as proven. Forms (all in scope): a probe doc under `docs/probes/`, a card `result:`/`evidence:` line that says "verified live" or a pass count, a `data/capabilities/proven.json` entry, a dark-launch `enable_criteria` row, a `heldout.json`/`heldout.d` row whose `pass_rule` is below the release rule. Out of scope: offline unit tests, fixtures, mechanics-only (CHEATED) runs that claim no pass, and the G1 gate marker.

**Floor.** A non-release evidence claim that says "works" must carry a matrix of at least 2 classes x at least 3 seeds per class (6 judged Earned or Verified cells minimum, labels per `docs/process/run-labels.md`). Every cell is a runner-judged run (GREEN or RED), zero writes after the start (observed), registered seed, clean tree, commit on origin/main (V `run-labels.md` section 1, "Clean means"). A claim that cannot run two classes (a mechanic one class owns, for example a class-only skill) says so, names the single class and is tagged "single-class, direction only"; it does not support the word "verified" or "proven".

**Which seeds.** Drawn, not hand-picked: `python3 -I tools/provingground/seedpool.py draw EXPERIMENT MANIFEST_HASH --n N` takes the next N unspent seeds of the registered weekly pool (`data/seeds/heldout.d/labpool-*.json`, `registered_before_any_run: true`) and writes them to the spent ledger (V: `seedpool.py` docstring: one draw per experiment, a seed is spent once, a second draw with the same manifest hash is refused, the manifest hash is fixed before the first arm). One draw covers the whole matrix: N = 3 per class (6 for 2 classes), the same 3 seeds for each class or 3 separate ones, stated in the manifest before the first run. Seeds from older rows, the 101-103 smoke set, 13 and anything before 2026-12-03 are exploratory (V `heldout.json` line 9) and never count toward the floor.

**Pass.** Wording below: all 6 cells GREEN is a pass. One RED in a class is a flake only when the rerun rule below clears it; the claim is then reported with the RED listed, not hidden.

## 3. Interaction with the release rule

- Release rule unchanged (V `data/seeds/heldout.json` `release_rule` lines 11-18; decisions 2026-12-04, 2026-12-14, 2026-12-20, 2026-12-27): G1 = 8 of 10 Earned GREEN per class, one attempt per class per pin per set of fresh seeds, 3 RED fail that class (owner wording of the brief; the file says 8 kills of 10, so 3 non-kills fail), VOID cells are reruns not fails. `release/gates.json` G1 reads `docs/probes/g1-<class>-*.md`; the floor does not touch it.
- The floor is below the release rule and never replaces it. A claim at the floor cannot use "solid" (GLOSSARY 321); a G1 table needs no floor claim because 8 of 10 per class already exceeds 2 x 3.
- A pool draw for a floor claim must not reuse seeds that a G1 set needs: the G1 sets are drawn from their own registered rows (`heldout.d/<card>.json`) and the spent ledger already refuses a respend.

## 4. Flaky or RED seed

1. **VOID** (no measured event, wall cap, infra, stall; V `variable-control.md` lines 11 and 26): the cell is not a fail and not a pass. Rerun with the same seed and the same code once; two VOIDs on a seed replace it by the next unspent seed from the same pool (a new draw under a new manifest hash that lists the replaced seed, same as `heldout.d/palrepl.json` "replaced" practice, V).
2. **RED** on a cell: it counts. One RED does not become a pass by retrying the same seed (a seed is not a fixed outcome; V `docs/process/lab-trust-report.md` line 83). The claim is "N of 6" and the verdict word is "mixed" until a fresh matrix (new draw, new manifest) is all GREEN, or the RED is explained by a named cause with a fix, after which the fix needs its own fresh matrix.
3. **Two or more RED in the matrix**: claim fails; do not draw extra seeds to dilute it.
4. A RED run's seed is spent. List every draw (experiment name, manifest hash, seeds) in the claim, as the release rule already requires.

## 5. Replacement rule, ready to paste

> **Evidence matrix floor (owner, 2026-12-28; replaces the 2-of-3 flake convention, review item r1128-06-fix10).** A non-release evidence claim ("verified live", "proven", a dark-launch enable criterion, a probe doc result) needs at least 2 classes x 3 seeds, 6 cells, each runner-judged, Earned or Verified, zero writes after the start, on a registered seed drawn with `tools/provingground/seedpool.py draw EXPERIMENT MANIFEST_HASH --n N` (one draw per experiment; hand-picked seeds and exploratory seeds never count). All cells GREEN passes. A VOID cell is rerun once on the same seed and code, then replaced by the next unspent seed. A RED cell counts and is listed; one RED makes the claim "mixed", two fail it; a fix needs a fresh matrix, and extra seeds are never added to dilute a RED. A claim that can only run one class is "single-class, direction only". The matrix never supports the word "solid" and does not change the release rule (G1: 8 of 10 Earned GREEN per class, one attempt per class per pin per set of fresh seeds; 3 RED fail; VOID reruns). The 2-of-3 smoke bar of `data/seeds/heldout.json` is retired for new claims; existing rows keep their smoke label.

## 6. Files a follow-up card must change

Lane of each path from `python3 -I tools/lanes/check.py --lane-of <path>` (V, run 2026-12-28).

| File and lines | Change | Lane | Gate |
|---|---|---|---|
| `docs/process/variable-control.md` line 22 (end of item 1) | add the floor section; keep the smoke-bar sentence, say "retired for new claims" | commons | card with this file in `owns:` |
| `docs/process/run-labels.md` (section 1, after "Clean means") | one line: a claim of "works" cites a matrix (2 x 3) not a single run | commons | card |
| `data/seeds/heldout.json` lines 8 and 18 | `pass_rule` text: smoke bar retired for new claims; optional `matrix_floor` key `{classes: 2, seeds_per_class: 3}` next to `release_rule` | commons | card; `data/seeds/check.py` line 69 area must accept the key; `test_check.py` |
| `data/seeds/check.py` (+ `test_check.py`) | optional: refuse a new row whose `pass_rule` says 2 of 3 without `smoke` and a retired marker | commons | card |
| `tools/provingground/seedpool.py` (+ its test) | optional: `draw --matrix 2x3` writes N = classes x seeds and records the class list in the ledger line | commons (U: lane of `tools/provingground`, run `--lane-of` before owning) | card |
| `data/darklaunch/quests.stepExec.json` line 6; `data/capabilities/proven.json` line 66 | reword "2 of 3" to the floor; `docs/process/dark-launch.md` enable-criteria text | commons | card; U whether tools read these texts |
| `GLOSSARY.md` line 321 | "the older 2 of 3 is a smoke bar" gains the floor sentence | commons, PROTECTED | coordinator or owner brief naming the file (`allow-adr`); proposed text is section 5 |
| `docs/decisions.md` (new dated line after 273) | record the 2026-12-28 owner decision | board, PROTECTED | coordinator only |
| `docs/contracts/*` | none found: no contract carries the 2-of-3 text (V grep) | n/a | |
| `release/gates.json` | none (G1 unchanged) | ship | |

## 7. Open questions for the coordinator

1. Fix10 text: fetch the 2026-11-28 review source so the card can quote it; is "evidence claim" meant to include card results of Go bot fixes, or only probes?
2. Class pairing: any two classes, or a fixed pair (for example Sorceress plus Paladin, the two with the most registered rows)? Same 3 seeds for both classes or independent seeds (the latter doubles the draw)?
3. Single-class mechanics (Necromancer summons, Barbarian-only skills): is "single-class, direction only" acceptable, or must they run one class at 2 builds?
4. Do CHEATED arena or Verified-from-gate cells count toward the floor? Proposed: no, Earned or strict Verified only, except a claim that explicitly states "setup-equipped" (kit-solid form).
5. Should the first RED be allowed one fresh matrix (new draw) per code version, mirroring "one attempt per pin"? Proposed yes.
6. Is the cost acceptable: 6 runs minimum per claim at accelerated lockstep, versus 3 today; which claims are grandfathered (`proven.json` entries, dark-launch rows)?
7. Pool capacity: the 2027-W01 pool has 400 seeds (V `labpool-2027w01.json`); at 6 per claim plus G1 draws, is a weekly pool enough?
