# Project review 2026-12-18: evidence against claims, rule breaches, gate trust

Card: `projreviewfable` (TASK-75027). Read-only review asked for by the owner. Tree read: `origin/main` at `663c3ae35` plus the card commit. Nothing was run on a game; no lab instance was started; the only Go commands were `go run ./cmd/effcfg --app` and the Python checks named below.

Tags: VERIFIED = read in the named file or produced by the named command in this run; UNVERIFIED = inference or a cause I could not confirm. "ops" means the private ops repo (`tools/...` there); the merge queue's cache directory is called "the queue cache".

Severity order inside each question: blocker, high, medium, low.

## Summary (the five things to act on)

1. The go-race "failures" of 2026-12-18 are not test failures. The race gate is started in parallel with the whole-repo gate, the gate host accepts one job at a time, and the second job is refused with exit 7. The queue records that refusal as `gate go-race failed`. It is deterministic for any branch whose whole-repo gate runs longer than 120 s (Q3-1).
2. A failed attempt keeps its output only when a line matches `--- FAIL`, `FAIL` or `panic:`. A refused job, a toolchain error or a timeout matches none, so the per-entry fail log keeps the text of an older attempt (Q3-2).
3. 9 of the 19 evidence lines that end in "verified live" were stamped by a bulk commit onto cards whose own `result:` says nothing was verified live (Q1-1).
4. A measured run (`D2BOT_RUN` set) plays a different configuration from the packaged app: bot-decided gear and points, no repair controller, no quest givers, different engine flags. The earned Andariel evidence is honest about its label but it is not the shipped configuration (Q1-2, Q2-1).
5. The hygiene gate has a calendar trigger: on 2026-12-24 two dark rows pass their review-by date and every branch fails hygiene until someone edits the ledger (Q3-4).

## Question 1: evidence against claims

### Q1-1 (high) Bulk-stamped "verified live" evidence contradicts the card result. VERIFIED.
- Commit `9423a47a0` ("closepass: evidence lines on 381 finished cards", 2026-12-15) added `evidence: "merged via queue #N (commit X, date); verified live"` or `...; not verified live` to finished cards. Script over `backlog/tasks/*.md` in this run: 19 cards carry the "verified live" form, 363 the "not verified live" form.
- In 9 of those 19 the `result:` of the same card denies it: TASK-50800 gidpr ("Verified live: no (emulator and unit test only)"), TASK-51600 baalfix (same words), TASK-47002 baalpr (same words), TASK-74446 ("nothing applied, nothing verified live"), TASK-74417 mqreview, TASK-74442 mqreread, TASK-32631 cfgscope, TASK-64604 gatesdesign, TASK-74559 hashpinship (all "nothing verified live").
- Cause (VERIFIED for the classifier, UNVERIFIED that the one-off script used the same test): the closing tools test for a positive substring. ops `tools/auto_done.py:134` sends a card to Verify only when the result matches `\bnot verified\b`; "Verified live: no", "nothing verified live", "unverified live" and "not run live" all read as verified. `tools/backlog/verify_sweep.py:30-31` has a wider negative pattern that the closer does not share.
- Recommendation: correct the 9 lines; make the closer use one shared classifier (the `NEG` pattern of `verify_sweep.py` plus "verified live: no" and "nothing verified live"), with those nine results as test rows.

### Q1-2 (high) "Earned" measures the measured-run configuration, not the packaged app. VERIFIED for the differences, UNVERIFIED for their effect on the kill rate.
- Run 6140 effective config (`...6140.effcfg.json` in the run dir): `resource.gearDecisions` 1 and `leveler.gearScore` 1 from the scenario row, engine argv `--lockstep` only, `D2BOT_RUN` set.
- Packaged app on the same tree (`env -u D2BOT_RUN go run ./cmd/effcfg --app`): `resource.gearDecisions` 0, `leveler.gearScore` 0 (gear is the player's until the unlock, ADR 0036), engine argv `--toggle autoloot=off,autoparty=off --overlay-dir ... --ladder-runewords --item-verbs --vault-verbs --vault-pay --read-combat`.
- The label rule requires this (docs/process/run-labels.md section 1: Earned needs both knobs at 1), so the label is correct. The claim that goes wrong is the gate wording: `release/gates.json` G1 and the "Current truth" bullet say "on the shipping engine", which a reader takes as "what ships". A new player's hero equips nothing by itself; the gate does not measure that hero.
- Recommendation: say in the G1 title and in docs/process/labels-and-claims.md that Earned is "bot-equipped, measured-run paths"; add one report-only arm that runs the app preset (see proposed card 4).

### Q1-3 (medium) The pinned release config hash is stale. VERIFIED.
- `release/gates.json:3` pins `config_hash` `7b7012c6c52b` and says it is "the effective app config hash that `go run ./cmd/effcfg --app` must print (bump it in the same commit that changes the shipped config)". The same value is the default of `tools/night.sh:22` and `tools/night-precheck.sh:12`.
- This tree prints `97739ada4ec3` (command above, no `D2BOT_RUN` in the environment). The earned-Andariel doc cites a third value, NIGHT_CFG `9cb406b13948`, as secondary.
- Nothing in `tools/ci/check.sh` compares the pin with the tree (`check.sh:139` runs `effcfg --app --check`, which checks `release/features.json` only); `tools/didle-gate-check_test.sh:46` checks only that the key exists. So the "same commit" rule is unenforced and was missed when the alignment flips merged on 2026-12-17.
- Recommendation: a hygiene line that fails when `effcfg --app` differs from the pin unless the diff touches `release/gates.json`, or drop the sentence.

### Q1-4 (medium) 263 Done cards changed play packages with a result that says "not verified live". VERIFIED count, heuristic selection.
- Script in this run: status Done, `result:` matches "not verified live" or "merged, not verified", `owns:` under `internal/{bot,combat,town,loot,supply,quest,nav,route,power,leveler}`: 263 cards (970 Done cards carry such a result in total, most of them docs or tools).
- AGENTS.md, "EARNED EVIDENCE": a behaviour change to play is Done only with an earned or zero-write run. The 2026-12-10 `cardclose` sweep and the Verify sweeps closed them on "every box ticked or merge hash is an ancestor".
- Recommendation: do not reopen them. Add the label `merged-not-verified` (already used by verify_sweep class d) to these 263 so `plan.py` can count them, and stop counting Done as evidence anywhere.

### Q1-5 (medium) Release gate G1 has never been met; the "Current truth" bullet is behind. VERIFIED.
- Waiver files exist for four versions in a row: `docs/probes/waiver-G1-0.1.7-2026-12-11.md`, `-0.1.8-2026-12-12.md`, `-0.1.9-2026-12-14.md`, `-0.1.10-2026-12-15.md` (each holds `GATE G1: WAIVED`).
- `release/gates.json` G1 title reads "WAIVED for 0.1.10 (owner 2026-12-15)"; `docs/decisions.md:32` still says the file "lists it as WAIVED for 0.1.8" and that the bar is 5 of 10 for 0.1.9. The earned-Andariel doc says "G1 (8 of 10 per class)" without the 5-of-10 step.
- Not edited here (decisions.md is the owner's). Proposed text in card 6.

### Q1-6 (low, good news) The Paladin Andariel record matches its run data, and is already out of date in the right direction. VERIFIED.
- `docs/probes/earned-andariel-f6140-2026-12-18.md` against the run dir: pin `6c033f5d1` is an ancestor of `origin/main` (`git merge-base --is-ancestor`); seed 6140 is listed under `seeds` in `data/seeds/heldout.d/andyrecert.json:13`; the cheat ledger holds one line, the `runstart` marker, so zero setup writes and zero writes after the start; ledger `run_label` Earned, `writes_after_start` 0, verdict GREEN; bot.log lines 166506 and 166577 read as quoted; `label_basis` all true.
- Small disagreements: RUN.txt start 00:10:47Z against ledger `started` 00:12:09Z (the doc uses the first); ledger `branch` is `agent/nightF` while `on_main` is true (correct by the rule, the commit is on main, but the reader sees an agent branch); `stability` is "candidate".
- At the time of this review the other three arm F Paladins had finished: ledgers of 6120, 6141 and 6142 read GREEN, Earned, writes 0 (486, 484 and 454 game minutes). The doc's "1 of 1 finished" is now 4 of 4 on one pin, at host load 26 to 34. Still one class, one pin, no repeat seeds.

### Q1-7 (low) Prefilled evidence reads as a result; plan.py's list is noisy. VERIFIED.
- 21 open `skp-*` cards carry `evidence: "scenario rows for <class>/<build>; GREEN in 2 of 3 zero-write runs"` from the card template while their result says not GREEN or not run (TASK-1291, TASK-1292). It is the acceptance wording, not a reading.
- `plan.py` "MERGED, OPEN BOXES" (48 rows) includes cards with no work at all: this review's own card, which had no work yet, three "card only" investigation cards with 0 boxes (TASK-74864, 74865, 74866), four umbrella cards (TASK-1331 to 1334) and TASK-2430, which has no file. The rule is "a merge commit names the branch or id" (`tools/backlog/plan.py`, header). Most of the others are real follow-ups whose result lines say so plainly ("not verified live", "NOT RUN", "started, not finished").
- TASK-1492 paldiffs says the v2 belt changes "from clvl 18"; the data now says 23 (`internal/plandata/build-paladin-normal30-v2.json:5`, changed later and noted at line 464). Stale result, honest data.

## Question 2: rule breaches

### Q2-1 (high) `D2BOT_RUN` is a behaviour switch in play code. VERIFIED.
The crutch rule is about writes; this is its mirror: the measured run takes other code paths than the product.
- `cmd/d2bot/gearpolicy.go:19-24`: a measured run lays gear and points decisions "so gates, soaks and drills keep the old equip, swap, buy and spend-the-points paths".
- `cmd/d2bot/repairwire.go:130`: the repair controller is bound only when `D2BOT_RUN` is empty; a measured run "keeps the legacy durability rule" (line 19), while "Repair is automatic" is the product decision of 2026-12-06.
- `internal/bot/givers.go:12`: quest-giver town visits are off in a named run. `internal/bot/farmreset.go:123`: no farm reset. `cmd/d2bot/playcapwire.go:24`, `pausewire.go:17`, `recallwire.go:13`, `vaultkeep.go:39`, `automation.go:21`: not wired.
- 32 non-test reads of the variable in 24 files (17 under `cmd/d2bot`, the rest in `internal/{bot,loot,watch,ops,d2dctl}`; grep in this run). Each has a reason; together they mean no gate or soak has exercised the product's repair, giver, vault-keep or unlock paths.
- Recommendation: split the variable. Refusals of player orders and writes stay keyed on the run marker; play-path choices move to named knobs that a scenario row sets and that `effcfg` shows, so a row can run the app preset.

### Q2-2 (medium) Class and skill literals outside the ratchet. VERIFIED.
`tools/ci/literalcount.py` ratchets only `internal/combat` and `internal/power` (class 35, skill 111, baseline 35 and 112). The same patterns over all non-test Go find these rule breaches elsewhere (builds are data, no class check in Go):
- `internal/bot/plan.go:115` `MeleeTank` = Paladin or Barbarian; `internal/bot/task.go:377` Blood Raven line by three classes; `internal/bot/routeguard.go:26` Imbue useful for three classes, and the switch at `:517`; `internal/bot/actgate.go:275` `"Double Swing"`; `internal/bot/plan_gate.go:30` `"Teleport"`.
- `internal/town/ammo.go:407`, `internal/town/rebuy.go:121` and `:126`, `internal/loot/pickup.go:342`: `d2.Amazon` checks. `internal/merc/policy.go:116-123`: aura names and `class == "Amazon"`. `internal/resource/earlygear.go:14` and `swing.go:18-19`: per-class tables in Go. `internal/env/tuning_boss.go:54-55`: a per-class literal table. `cmd/d2bot/telewire.go:32` and `:54`: `"Teleport"`. `internal/task/act5.go:285` and `internal/quest/act5.go:170`: hire label `"Bash"`.
- Recommendation: extend `PKGS` of literalcount to `internal/bot`, `internal/town`, `internal/loot`, `internal/merc`, `internal/resource` with today's counts as the baseline (no code change needed to turn it on).

### Q2-3 (medium) Silent Sorceress defaults. VERIFIED.
- `internal/leveler/build.go:144-146`: a build file with no class becomes `"sorceress"`. `cmd/d2dsetup/wizardclass.go:49-51` and `cmd/didlebundle/wizard.go:93-95`: a plan table with no class header is listed as Sorceress. `internal/setup/steps.go:376-379`: empty `CharClass` clicks Sorceress. `internal/effcfg/effcfg.go:175-178`: a scenario row with no class resolves as Sorceress.
- The rule says return an error that names the table. `internal/scenario/hero/hero.go:5` and `internal/watch/setupapi.go:124` already do.

### Q2-4 (medium) Wall-clock ceilings in default unit tests. VERIFIED.
Real `time.Since` bounds with no `raceEnabled`, `testing.Short` or skip in the file:
- `internal/d2dtown/adapter_wait_test.go:25` (400 ms), `internal/d2denv/freeze_test.go:77` (100 ms after a real 100 ms sleep), `internal/d2dworld/linkabort_test.go:47` (2 s), `internal/d2denv/env_test.go:82` (2 s), `internal/d2denv/waits_test.go:35` and `fixobj_test.go:87` (3.5 s), `internal/d2dctl/waits_test.go:33` (5 s), `internal/bot/runner_test.go:936` (3 s, its own comment says such bounds flake under load), `internal/input/client_test.go:118` (300 ms to 1 s).
- The head box read load 25 to 30 during the failing attempts (`load1_head` in the queue records), so these are live flake sources. The other 30-odd hits of the same grep use a fake clock and are fine.
- `TestRunFirstRunWebSetup` (`cmd/didlebundle/webwizard_test.go`) failed the whole-repo gate of #3654 on 2026-12-17 (saved fail log) and once more in the batch, where it passed on the retry and was recorded as an unlisted flake. The two other whole-repo failures of that hour (#3652, #3653) are probably the same test (UNVERIFIED, their output is gone). Cause not read.

### Q2-5 (low) Crutch rule: no breach found in what was read. VERIFIED for the paths named.
- Every write verb reachable from `cmd/d2bot` (`internal/d2dctl/{paygold,credit,direct_equip,direct_merc,respec,respecgold}.go`) is player-ordered, ledgered before it is sent, and refused in a measured run (`Measured: measuredRun`, `cmd/d2bot/respecd2d.go:311-320`, `vaultkeep.go:109-110`, `:159`).
- One edge: the bot's own automatic Akara respec has a typed fallback to the fork verb `debug respec` when the dialog fails (`internal/d2dctl/respec.go:15-19`). It needs the capability `hero.respec`, which the packaged engine flags do not include, so it is inert in the product and refused in measured runs. If the flag ever ships, bot play would proceed through a write. Worth one sentence in docs/cheats.md.
- Not checked: `internal/drill` and `tools/rigs` (setup and drill code by design), the fork side.

### Q2-6 (low) Dark-launch rule: enforced only for knobs that carry the marker. VERIFIED.
- `tools/darklaunch/check.py` passes today. It is a declared contract ("not a heuristic over all default-0 knobs"), so a default-0 feature switch without `[dark-launch]` is invisible to it. Candidates with no marker and no ledger row: `bot.repeatSiteEscalate`, `resource.recoveryEndOnKit`, `route.towerNeedsMerc`, `loot.vaultAll`. Whether each is a dark launch or a player option is UNVERIFIED.
- The cap ratchet has been due since 2026-12-11 and only warns.

### Q2-7 (low) Windows vet. VERIFIED by reading.
`tools/ci/windows-check.sh` covers the CI packages plus changed packages, which is enough for compile errors. Its weak point is on the queue side, see Q3-3.

## Question 3: gate trust

### Q3-1 (blocker) go-race fails because the gate host is busy, and the queue calls it a gate failure. VERIFIED.
- Queue records of #3653 (`agent/restockloop`) and the batch of #3652 to #3654, `log_tail` in `queue.jsonl`: `merge.sh: gate go-race failed:` followed by `labrun: another labrun job is using <gate host> (one job at a time); try again when it ends`. No test line. `gates` reads `go-whole ok, wingate ok, go-race fail`.
- Mechanism: the worker settings turn on `MERGE_GATE_PARALLEL=1` and `MERGE_RACE_PARALLEL=1` (speed round 2, 2026-11-27) and, since 2026-12-13, `D2_LABRUN_HOST` names the one-job gate host. ops `tools/merge.sh:651-654` starts the race job once the whole-repo log contains `running:` or after 120 s. Only the rsync-mirror path of labrun prints `running:` (ops `tools/labrun:538`); the one-job path prints `gate OK; job ... on WSL ...`. So the race job always starts at 120 s. ops `tools/labrun:650-654` takes a non-blocking lock and exits 7 when the whole-repo job still holds it.
- Why these two branches and not `agent/seeds-sorc2`: the scoped gate ran 11 packages for seeds-sorc2 (whole-repo 94 s, finished before 120 s, race ran, merged) and 139 packages for restockloop and sldrink (232 s wall in the saved log). Any branch that touches a widely imported package fails every time.
- Retrying does not help and is not counted: a batch-level failure is retried alone with "the attempt is not spent" (ops `tools/mergeq.py:2099`), and worker.log prints `attempt 1` for all five runs of #3654 and all three of #3653 between 23:13 and 00:38, about six minutes of gate each. Who started the later retries (the worker or a manual `retry`) is UNVERIFIED; either way the record cannot show how often an entry was tried.
- `tools/gate_infra.py:11-12` knows only the rsync wait lines; exit 6 ("gate host refuses") and exit 7 (busy) are unknown to it. `gate_unavail` (exit 9, hold, ops `tools/merge.sh:604`) exists but is used for the Windows gate only.
- Fix, smallest first: (a) set `MERGE_RACE_PARALLEL=0` in the worker settings while the gate host is the one-job host (one line, the owner or ops lane); (b) in `race()` and the parallel block treat labrun exit 6 and 7 as `gate_unavail go-race` after one blocking retry; (c) make the one-job path of labrun wait for the lock with a bound instead of failing at once.

### Q3-2 (high) Failure output is lost unless a Go test printed FAIL. VERIFIED.
- ops `tools/merge.sh:230-239` builds `fail_lines` from lines matching `^(--- FAIL|FAIL\b|panic:)`. ops `tools/mergeq.py:2085-2089` writes the per-entry fail log only when `fail_lines` is non-empty and never removes an old one.
- Result for #3654: the fail log dated 23:49 holds the first attempt's whole-repo failure (`TestRunFirstRunWebSetup` in `cmd/didlebundle`); the four later attempts (race refused three times, then the preflight toolchain error) left it untouched. `mergeq list` prints `fail_lines` and the fail-log path, so the operator is shown the wrong failure.
- The true text survives only as the last 25 to 40 lines in `log_tail` of the queue record, which the next attempt overwrites. The gate work directory is deleted.
- Recorded gate host is the configured name, not the observed one: the regex at ops `tools/merge.sh:204` matches the rsync line only (`gate_host_src: "config (no labrun line in the gate logs)"` in every record of that night).
- Fix: keep `g.*` of every failed attempt under the queue cache as `attempt-<id>-<n>/` (prune by age); write the fail log on every failure with the gate name, exit code and the last 60 lines when no FAIL line matched; add the labrun job id and exit code to the record.

### Q3-3 (high) A broken local toolchain read is reported as a branch failure. VERIFIED symptom, UNVERIFIED cause.
- #3654 at 00:38: preflight hygiene failed in the Windows check with `package slices is not in std (<GOROOT>/src/slices)` and the same for `internal/testlog`, `crypto/cipher`, `encoding/binary`, `compress/bzip2`. The SDK directory is complete and unchanged since October (checked in this run), so the go command could not read its own tree for a moment. The entry is now `failed` and needs a manual retry; the branch did nothing wrong.
- The same text appears in three merged records of 2026-12-07 and 12-08 (script over `queue.jsonl`), so it recurs.
- Cause candidates, none confirmed: a damaged or concurrently trimmed module index in the Go build cache; file-table or memory pressure at head-box load 30; a job that rewrites the cache while another reads it. `wingate.py` already has an UNAVAILABLE exit (3, hold) but this path printed FAILED.
- Fix: classify `is not in std (` with a GOROOT path as environment (hold, exit 9) in `wingate.py` and `tools/ci/windows-check.sh`; on that match dump `go env`, `go version`, `ls` of the named directory and the load into the kept attempt log so the cause can be found next time.

### Q3-4 (high) The hygiene gate fails by date. VERIFIED.
- `tools/darklaunch/check.py:136` fails any dark or trial row whose `review_by` is past. `python3 -I tools/darklaunch/check.py --today 2026-12-24` prints FAIL for `loot.rulesEngineLate` and `respec.planSwitch` (both `review_by` 2026-12-23, owner coordinator). `tools/ci/check.sh:51` runs it in `--hygiene-only`, which is the preflight of every branch.
- Card dlnodates (TASK-74792) removed dates from 56 rows but these two keep theirs. On 12-24 every branch fails hygiene for a reason unrelated to it, during a holiday week.
- Fix: make the past-date finding a WARN in the per-branch gate and a FAIL only in a scheduled daily check that files a card, or have it fail only when the branch touches `data/darklaunch/`.

### Q3-5 (medium) Gates that pass for the wrong reason. VERIFIED.
- `MERGE_RETRY_ANY` defaults on (ops `tools/merge.sh:657-660`): any failing test, listed or not, is re-run once and a pass lets the gate continue. The retry counts file holds 20 tests, 16 of them unlisted. A change that makes a test fail one time in two still merges about three times in four. The listed-flake file has 10 entries.
- `tools/ci/check.sh:70` and `:143` skip the areas test and the Windows check when `go` is not on PATH, silently.
- `tools/ci/check.sh` runs 20 self-tests as `>/dev/null 2>&1 || bad "<name>"`: a failure names the file and nothing else.
- `release/gates.json` G6 and G8 have `marker: null`; `tools/didle-gate-check.sh:35` counts an existing file as MET. G6 ("release files and manifest sanity (offline tests)") is MET because two test scripts exist, not because they ran.
- CORRECTION of 2026-11-24 in `docs/decisions.md` still holds: the queue runs no scenario tier, so "bot changes merge only with a green scenario" is not enforced by any gate.

### Q3-6 (medium) Shared-state checks fail every branch when main is wrong. VERIFIED by reading.
`check.sh --hygiene-only` checks all cards (`cardstate.py`), all docs (`docs_hygiene.py`), the knob budget, pointer and literal counts over the whole tree. That is the intended red-main behaviour, but the message does not say "this is on main, not your branch". One line that reruns the failing check on `origin/main` and prints "also fails on main" would save a round trip per agent.

### Q3-7 (low) Load. VERIFIED numbers, UNVERIFIED effect.
The head box ran the earned Andariel arms at load 26 to 34 while it also ran preflight, hygiene, the Windows check and `go build` for the queue (`load1_head` 23 to 30 in the records). The gate host itself was idle (`gate-loadavg: 0.00`). Local steps with wall-clock tests (Q2-4) are the exposed part.

## Proposed cards (text only, filed by nobody)

1. `racebusy` (ops lane, high, `fixes:` none): go-race is refused by the one-job gate host. Set `MERGE_RACE_PARALLEL=0` for that host now; then treat labrun exit 6 and 7 as `gate_unavail` after one blocking retry; test with a fake labrun that exits 7. Acceptance: a 139-package branch merges; a busy host gives "held", not "failed".
2. `gatelogs` (ops lane, high): keep the gate logs of every failed attempt (`attempt-<id>-<n>/g.*`, pruned after 7 days); always rewrite the per-entry fail log with gate, exit code, job id and tail; record the observed gate host for the one-job path; count attempts on batch fallback and stop after 3 with a hold.
3. `stdmissing` (ops lane, high): classify "is not in std (GOROOT...)" as environment in `wingate.py` and `tools/ci/windows-check.sh`; dump `go env`, the directory listing and load on the match. Acceptance: a fake `go` that prints the line gives exit 3 or 9 and the dump.
4. `apparm` (lab lane, high): one report-only Andariel arm that runs the app preset (gear decisions and gear score 0, product engine flags, repair controller bound) with a scripted player who equips by the default policy row; say in G1's title which configuration it measures. Depends on card 5.
5. `runswitch` (bot lane, high, hot file `internal/bot/goal.go` not touched): move the play-path choices keyed on `D2BOT_RUN` (gear policy, repair gate, quest givers, farm reset) to named knobs visible in `effcfg`; the run marker keeps only the refusals of player orders and writes. Two-build test per AGENTS.md.
6. `verifiedwords` (ops lane, medium): one shared result classifier for `auto_done.py`, `verify_sweep.py` and any close pass, with the nine contradicted cards as test rows; fix the nine evidence lines; proposed owner text for decisions.md: "G1 is WAIVED for 0.1.10 (2026-12-15); the bar is 5 of 10 per class for the first release that is not waived, 8 of 10 after."
7. `dldate` (ops lane, medium, before 2026-12-23): past review-by is WARN in the per-branch hygiene and FAIL only in a daily job; or extend the two rows.
8. `cfgpin` (ops lane, medium): hygiene line that compares `effcfg --app` with `release/gates.json` `config_hash` and the night-script defaults; bump the three pins to the current value or say why not.
9. `litwide` (bot lane, medium): extend `literalcount.py` `PKGS` to bot, town, loot, merc and resource with today's counts as baseline; replace the five silent Sorceress defaults with errors that name the table.
10. `wallclock` (bot lane, medium): the nine wall-clock ceilings of Q2-4 get a fake clock or a `raceEnabled` and load guard; read and fix `TestRunFirstRunWebSetup`.
11. `retryany` (ops lane, low): `MERGE_RETRY_ANY` off for tests in packages the diff touches (a new flake in changed code fails); expire flake-list entries after 14 days without a retry.
12. `planmerged` (ops lane, low): `plan.py` "MERGED, OPEN BOXES" skips cards with zero boxes, umbrella cards and cards whose only commit is the card itself; clear the 21 prefilled `skp-*` evidence lines.

## Limits of this review
- Cards: the 48 rows of the plan list were all read at the level of status, result and evidence; about 45 Done cards with live or Earned claims were read; three were checked against code or data. 2132 Done and 726 Verify cards exist; this is a sample.
- Rule greps are text matches; a hit list is a floor, not a count.
- The queue's history before 2026-12-17 was read only through its records, where each entry keeps its last attempt.
- No fix was tried. The cause of Q3-3 is open.
