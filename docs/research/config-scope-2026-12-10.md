# Config consolidation: scope and challenge review (2026-12-10)

> status: current (agent cfgscope, branch agent/cfgscope, card cfgscope). Docs and two Proposed cards only: no Go, no data, no knob changed, no run launched. Author: Claude (agent cfgscope, single reviewer).
> Question (owner, 2026-12-10): is d.idle's configuration too spread out, should we consolidate, is it worth the effort?
> Tags: V = read or run in this worktree at origin/main `228938add` (the command or file is named); S = taken from a doc or card without re-running; U = my inference.
> Consumers: cards shipdigest and cfgorder (section 3).

## 0. Answer in five lines

1. The spread is real but it is not the thing that hurt us. Two things hurt: evidence was bound to a hash that covers about 39% of the shipped data and none of the shipped code, and the knob layers were merged in three places with no written order.
2. Do NOT widen the config hash. Add a second, separate identity (a digest of the shipped closure: code and embedded data) and keep `config_hash` as it is. This invalidates nothing bound to `bfaf8094fdc6` and can start before the 0.1.7 cut.
3. The precedence bug is already fixed (tunefix). What is left is small: one written order, one table test over all layers, three stale texts, one open ordering question.
4. The gate-owner registry is an inventory, not enforcement. Stop growing it; derive or delete a copy when it bites (the resistown pattern).
5. Knob deletion is not worth a card of its own: each deletion changes the config hash. Batch it into a release that already bumps the hash, or skip it.

Total recommended: about 14 to 19 agent-hours, zero lab nights, two cards now and two optional later.

## 1. Independent assessment

### 1.1 How spread out is it (V unless tagged)

| kind | count | where | how counted |
|---|---|---|---|
| tuning knobs | 546 in 18 groups (bot 115, resource 80, combat 80, town 68, loot 48, nav 34, ...) | `internal/env/tuning_*.go`, `internal/resource/tuning.go`; listed in `docs/knobs.md` | rows between the `knobdump` markers |
| knobs the dump counts as having no reader | 53 | `docs/knobs.md` column "readers" | heuristic only: `combat.crowdAbandonQuestN` reads 0 and is plainly live, so this is NOT a list of inert knobs |
| JSON under `data/` | 205 (darklaunch 66, seeds 52, stepgrounds 14, questboard 9, ...) | `data/*/` | `find data -name '*.json'` |
| JSON under `internal/` outside testdata | 201 (plandata 96) | next to the package that reads it | `find` |
| `//go:embed` directives outside tests | 124 | 100+ packages | grep |
| shipped closure of `cmd/d2bot`, `cmd/didlebundle`, `cmd/d2dview` | 147 packages, 1466 Go files, 403 embedded files of which 247 are data (JSON, CSV) | `go list -deps` | script, this session |
| knob layers | 8: code default, handicap profile (7 profiles), mode overlay, player preset, d.idle preset, config file, saved `tuning.json` (per instance and per character), post hooks (ladder flag, earned automations); plus the measured-run policy and scenario row knobs in the lab | `internal/bot/tuner.go`, `cmd/d2bot/ladder.go`, `cmd/d2bot/automation.go`, `cmd/d2bot/gearpolicy.go`, `internal/effcfg` | read |
| environment variable names read by Go | 177 (38 in `cmd/d2bot`, `internal/bot`, `internal/env`); effcfg tracks 6 as behaviour-changing | grep `Getenv("...")` | heuristic |
| `d2bot` flags | about 30 | `cmd/d2bot` | grep, heuristic |
| scenario rows | 55 | `tools/provingground/scenarios` | ls |
| hard-coded gates in Go | 33 rows, 23 in no register | `docs/research/gates-hardcoded-2026-12-08.md` | S |
| dark-launch register | 66 rows: 26 default-on, 20 by_design, 10 retired, 8 enabled, 2 dark; 39 past `review_by` | `data/darklaunch/` | script |

Reading: most of the count is by design. Build and class data is data on purpose (AGENTS.md "Build flexibility"), and a JSON file embedded next to its one reader is good locality, not sprawl. The 96 plan tables, 52 seeds and 66 register rows are 214 of the 406 files and nobody is confused by them. "Too many files" is not a finding.

### 1.2 Where the same value lives twice (V from the registers, spot-checked)

- Gate numbers: 8 conflicts in `docs/research/gates-conflicts-2026-12-08.md`; after gateown and resistown, rows 1 and 4 are closed (the copy is gone), 2 is pinned by a golden test, 3, 5, 6 are display copies, 7 and 8 are different units.
- Den of Evil: the registry names one owner (`NoKitMinLevel`) but the code takes `max(knob, entry MinLevel, noKitFloor)` and two more potion walls sit in `bot/goal.go` (H01 to H05, S). "One owner" is not true for this row today.
- Act 2 to 5 step-gate level literals are a second home of the campaign entry floors (H13, S).
- The duplicate knob `resource.potionTripMinGold` / `town.potionTripMinGold`: only the `resource.` key exists on main (V: grep of Go and `docs/knobs.md`). Already resolved; drop it from the problem statement.
- Precedence text: `docs/knobs.md` section 1 says "defaults -> handicap profile -> config.json" and "null resets to the profile value"; the code has 8 layers and resets to the preset or config value (V `Tuner.Edit`). `docs/process/effective-config.md` "Limits" and the comment at `cmd/d2bot/ladder.go:646` still say a saved file replaces the override map; tunefix changed that (V `TestTunerSavedFileLayersOverPreset`).
- Dark-launch register against the shipped app: `data/darklaunch/respec.planSwitch.json` says `status: dark` while the app preset sets the knob to 1 and `release/features.json` advertises it (V). The register describes the code default; the product is the preset. Two true statements that read as a contradiction.

### 1.3 What the hash covers and misses (V `internal/effcfg/effcfg.go`)

`Config.hash()` is sha256 over the whole dump. In it: schema, mode, the overlay flag (a bool), the engine pin and argv, every knob value with the layer that set it, six environment names, the plan source text, `tables_hash`, the three automation rows (id, unlock text, knobs), warnings.

`tables_hash` walks `plandata.FS` only: the 96 JSON files of `internal/plandata`.

Not covered:

| what | size | example of a miss |
|---|---|---|
| embedded data outside plandata | 151 of 247 data files, in 54 packages (39% covered) | `internal/boss/encounters.json`, `scriptlines.json`, `internal/combat/classdata/*.json`, `data/questboard/*.json` (9), `internal/decide/*.json` (7), `internal/danger/*.json` (4), `internal/survival/params.json`, `internal/loot/*.json`, `data/unlocks/ladder.json`, `data/modevars/hardcore.json` |
| Go code | 1466 files | every literal in section 1.1's hard-coded gates |
| overlay content | 3 files under `data/overlay/didle-v1` | the hash knows the overlay is on, not what is in it |
| per-hero state | saved `tuning.json` (unless `--state`), automation ledger, plan choice, handicap profile | stated in the doc's own "Limits" |

Two corrections to the coordinator's list: the automation unlock rows ARE in the hash (id, text, knobs; V `c.Unlocks`), only `ladder.json` and the feat logic are not; and the gap is 151 files, not three named ones.

One defect found on the way (V, run): the app hash depends on the caller's environment. `D2BOT_RUN=x go run ./cmd/effcfg --app` prints `97f090d74ef5`, a clean shell prints `bfaf8094fdc6`, because a warning line is appended and warnings are hashed. Any harness that computes the app hash inside a measured-run environment gets a false mismatch. Fix: do not hash warnings (an empty list is omitted from the JSON, so the clean-shell hash stays `bfaf8094fdc6`). Folded into card shipdigest.

### 1.4 What actually hurt (incidents)

| incident | evidence | root cause | would "consolidation" have prevented it |
|---|---|---|---|
| main cannot be tagged as 0.1.7: 7 shipped files differ from the soaked rc while the hash is equal | `docs/process/didle-cut-0.1.7-from-rc.md` section 3 (S); hash equal on main (V, run) | the release gate binds a config identity, the evidence needs a code-and-data identity | no; 6 of the 7 files are Go (placerwire, stat35, resistown) |
| queued act34auto and hcwire change behaviour, cards say hash unchanged | `git diff --stat origin/main...agent/act34auto` (1 JSON, 5 Go), `...agent/hcwire` (Go only) (V) | same | a wider data hash catches act34auto's `act3.json` and misses hcwire entirely |
| the tuner replaced the app preset twice (Identify with gold off) | tunefix, `internal/bot/tuner_test.go` (V) | layer order lived in code comments, three merge sites, no test | no; it needed a test, and has one now |
| advertised features shipped off | `docs/process/effective-config.md` header, `release/features.json` (S) | nothing printed the resolved config | fixed by effcfg |
| contradicting resist floors on the board | gates-conflicts row 1, closed by resistown (S) | a copied number | fixed by deleting the copy |
| Den wall is five numbers | gates-hardcoded section 2 (S) | literals in Go, not spread-out data | no; it is a gate-tuning question |

Four of six are identity or ordering problems, one is a copy, one is hard-coded policy. None was caused by data living in many files.

### 1.5 Not worth doing

- Moving the 201 `internal/**/*.json` files under `data/`, or merging files into one config tree or one loader: 124 embed directives of churn, no behaviour value, real merge-conflict cost.
- A generic schema or config framework over the 8 layers. effcfg says of itself "it observes the layers, it does not merge them"; keep that.
- Growing `data/gates/owners.json` to the 33 hard-coded gates or to the knobs. A registry no loader reads is one more copy.
- Turning the 33 literals into knobs as a consolidation goal: it adds knobs to 546 and each one changes the config hash. Expose a literal only when a paired run needs to move it (that is what the hardgates doc already says).
- Piecemeal knob deletion (section 2, item 4).
- Hashing per-hero state into the release identity.

## 2. Verdict on the four items

| # | coordinator's item | verdict | effort | nights | risk |
|---|---|---|---|---|---|
| 1 | config hash covers all behaviour-changing data | RESHAPED: separate shipped-closure digest, config hash untouched | 7 to 9 agent-hours | 0 | low (additive, report-only first) |
| 2 | one owner per gating value, enforced by a test | MOSTLY NOT: strengthen the existing test (2 h), no new registry rows | 2 agent-hours | 0 | low |
| 3 | one written, tested precedence rule | WORTH IT, but smaller than framed: the fix exists | 5 to 7 agent-hours | 0 | low to medium (one owner question) |
| 4 | knobs.md generated, delete knobs proven inert | KEEP the first half (already true), DEFER the second | 0 now; 3 h if batched later | 0 | medium if done alone |

### Item 1, reshaped

Why not widen `tables_hash`:
- It still misses code. hcwire, placerwire and stat35 are Go only (V). The claim "the hash covers all behaviour-changing data" would be true and the release would still be unbound.
- It changes `config_hash`, so every record bound to `bfaf8094fdc6` is orphaned, for a partial fix.
- It makes the config hash noisy: 151 more files, 44 of them under `internal/watch` (page wording and assets), would bump the "which knobs" identity on a typo.

What to build instead: `effcfg --app --digest` prints a digest that is NOT a field of `Config`: `code` (non-test Go files of the module packages in `go list -deps` of the shipped programs), `data` (their embedded files, `data/overlay/didle-v1`, `release/features.json`, `release/fork-pins.json`), each with a per-package breakdown so a diff is readable, and `--digest-diff A B` lists the shipped paths that differ between two commits. That automates what the 0.1.7 cut doc did by hand in its section 3. `release/gates.json` gains `shipped_digest`; evidence writers record it next to the config hash; the gate check compares and, on a mismatch, accepts only a generated bind-by-diff file. Report-only for one release, then blocking.

What could go wrong: (a) the digest changes on almost every bot merge, which is correct but means carried-over evidence always needs the bind-by-diff step, so that step must be one command or people will route around it; (b) `go list` needs the toolchain, fine in CI and tools, not in the bundle (the bundle already carries the bot commit); (c) build tags and per-OS files: compute per GOOS or over the union, decide in the card; (d) a blocking check added in the week of a release cut stalls the cut, hence report-only first.

Sequencing: the coordinator's "after the 0.1.7 cut" applies to widening the hash. The reshaped card does not touch `config_hash`, so it can merge at any time; only the blocking flip waits for 0.1.8. If the owner still wants the wide config hash, do it in the 0.1.8 release commit, which bumps the hash anyway when opener1 ships (`docs/process/didle-0.1.8-plan.md` section 2, S).

### Item 2, mostly not

`TestGateOwnersRegistry` checks that each named file contains the key as a substring, ids are consecutive and the status word is known (V `internal/plandata/gateowners_test.go`). It does not check that a display copy is unread by a decision, that numbers agree, or that there is one owner (row 5 is a max of three). Calling it enforcement overstates it. The pattern that worked was resistown: delete the copy and make the reader ask the owner. Recommended: a 2 hour card that, for rows 3, 5 and 6, asserts the display number against the owner number (equal, or a stated offset) and corrects row 5's text; then no further registry work. Open conflicts are handled as gate cards with a decision, not as config consolidation.

### Item 3, worth it, small

Done (V): saved file layers over the base, only edited keys are saved, reset falls back to the preset, per-character file covered, `effcfg --state`.

Left:
1. The order is written nowhere correctly (three stale texts, section 1.2).
2. The order is implemented three times: `withPlayerTuning`, `Tuner.build`/`NewTuner`, and effcfg's own `applyLayers`, which does not model the profile, the mode overlay or the post hooks. The "replay equals the real code" test covers the app defaults only.
3. One real ordering question (V code, U intent): earned-automation knobs are a post hook, so they are applied after a saved dashboard edit and overwrite it on every rebuild, yet a config-file key beats them (`automationPost` skips keys in `cfg.Tuning`). A player who edits `quests.autoGapMin` on a hero with quest auto-start earned would see the edit ignored. Needs an owner line: either "the per-hero switch is the only control" or "a dashboard edit wins".

What could go wrong: refactoring three merge sites into one is where a new preset-replacement bug would come from. So the card is tests and text first; the single-implementation refactor happens only if the table test shows the three sites disagree.

### Item 4

`docs/knobs.md` is already generated between markers and `go test ./tools/knobdump` fails on drift (S, header of the file); nothing to do. Deleting a knob removes it from the dump, so the config hash changes (S: andyarms' three dark knobs changed it, 0.1.8 plan section 2). The honest proof of "inert" is cheap (delete the struct field; if the module compiles and tests pass, nothing read it; the "readers" column is not that proof), but the gain is cosmetic and the cost is a hash bump plus retired-key handling for saved files. Do it once, batched, inside a release commit that already bumps the hash, or not at all.

## 3. Recommended ordered cards (proposals)

| order | card | title | owns | ship | when |
|---|---|---|---|---|---|
| 1 | shipdigest (TASK-32632, Proposed) | shipped-closure digest beside the config hash, report-only | `internal/effcfg/`, `cmd/effcfg/`, `release/gates.json`, `tools/didle-gate-check.sh`, `tools/didle-gate-check_test.sh`, `docs/process/effective-config.md` | on, report-only (`ship: dark` needs a bot knob and there is none; the gate check only warns) | any time; blocking flip in 0.1.8 |
| 2 | cfgorder (TASK-32633, Proposed) | one knob precedence table, tested across all layers | `internal/bot/tuner_order_test.go`, `internal/effcfg/`, `docs/knobs.md` section 1, `docs/process/effective-config.md`, `cmd/d2bot/ladder.go` (comment only) | on (tests and text) | any time |
| 3 | gateown2 (not created) | display copies asserted against their owner for rows 3, 5, 6; row 5 text corrected | `internal/plandata/gateowners_test.go`, `data/gates/owners.json` | on | after 2 |
| 4 | knobprune (not created) | delete knobs proven unread, one batch | `internal/env/`, `docs/knobs.md` | on | only inside the 0.1.8 release commit window, else drop |

Acceptance criteria and zero-behaviour-change proof:

**shipdigest**
1. `go run ./cmd/effcfg --app --digest` prints `code`, `data` and a per-package list; the digest is not a field of `Config`.
2. `go run ./cmd/effcfg --app --check` prints the same config hash before and after the branch (today `bfaf8094fdc6`); `internal/effcfg/testdata/lab-default.golden.json` is byte-identical.
3. Test on a copied tree: one changed byte in `internal/boss/encounters.json`, in `data/questboard/act3.json` and in one non-test Go file each change the digest and name the package; a changed `_test.go`, doc or backlog file does not.
4. `--digest-diff A B` lists the shipped paths that differ between two commits; on `1767faa24` against `cf7282d0d` it reproduces the 7 files of the 0.1.7 cut doc.
5. Warnings are not hashed: `D2BOT_RUN=x go run ./cmd/effcfg --app` prints the clean-shell hash; test added.
6. `tools/didle-gate-check.sh` prints a WARN line on a digest mismatch and exits as before (report-only); its test covers both.
Proof of zero behaviour change: no file under the bot's packages other than `internal/effcfg` changes (ownscheck), criterion 2, and the shipped-closure diff of the branch itself lists only `internal/effcfg`.

**cfgorder**
1. One table test builds a tuning through the real `NewTuner` path for every adjacent pair of the 8 layers and asserts the later layer wins and `Value` names the right source.
2. For `--app`, `--lab` and every scenario row, the knob table effcfg prints equals the tuning the bot builds (extends the existing `cmd/d2bot` binding test past the app defaults; profile and mode overlay either modelled or reported as a warning the test asserts).
3. `docs/knobs.md` section 1, `docs/process/effective-config.md` "Limits" and the `ladder.go:646` comment state the tested order; the test fails when the documented list and the table drift (a marker block, as knobdump does).
4. The automation-versus-dashboard order is written as tested (today's behaviour) with the owner question in the card result; no order is changed without the owner's line.
Proof of zero behaviour change: no non-test Go statement changes (comment only in `ladder.go`); config hash for `--app`, `--lab` and all rows equal before and after (a before/after hash list in the card result).

## 4. What I disagree with in the coordinator's framing

1. "Make the hash cover all behaviour-changing data" aims at the wrong boundary. Behaviour is code plus data; half the cited misses are Go only. A config hash should stay a config identity, and the release needs a second identity. The widened hash would have passed hcwire.
2. "Changing what the hash covers invalidates all evidence, so sequence it after the cut" is a cost of the coordinator's design, not of the goal. The additive digest invalidates nothing.
3. "One owner per gating value enforced by a test" is not what exists. The test checks that strings exist. And one of the eight "owners" is not the only reader.
4. The evidence list is partly stale: the duplicate potion knob is already gone, the automation unlock rows are already hashed, the precedence replacement bug is already fixed and tested.
5. "Is configuration too spread out" is the wrong question for these incidents. The number of files hurt nobody. Unwritten layer order and an identity that was too narrow did. I would not call the work "consolidation" at all; it is two binding fixes.
6. Missing from the framing: the app hash is environment-dependent (section 1.3), and the dark-launch register describes code defaults while the product is the preset (section 1.2). Both are cheaper to fix than anything in the four items.

## 5. Open questions for the owner

- Should a dashboard edit beat an earned automation's knob, or is the per-hero switch the only control (section 2, item 3)?
- After one report-only release, should a digest mismatch without a bind-by-diff file block a stable tag?
