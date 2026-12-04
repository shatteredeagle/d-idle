# Governance and process review, 2026-12-03

> status: current (card governrev, TASK-1587). Reader: the owner, who asked for it on 2026-12-03 and approves section 5 item by item. Read-only review: no code, no tool and no rule was changed. Base `origin/main` at `2bdb5b14a`.

Tags: **V** = read in the named file or log, or run, in this job; **S** = my inference from V facts; **U** = not checked. Costs in agent-hours are S estimates unless a number is quoted from the queue.

Sources read: AGENTS.md, the private overlay rules, docs/START-HERE.md, docs/decisions.md, docs/backlog-howto.md, docs/agents/rules-short.md, docs/process/ (fast-lane, dark-launch, threshold-governance, timing-tests, flaky-tests, worker-capacity, generated-files, ci-checks, hooks, coordinator-efficiency, queuespeed, pipeline-audit-2026-11-24, public-split, test-heroes), docs/contracts/README.md, docs/cheats.md, docs/review-strategy.md, ADR titles plus 0033, tools/ci/check.sh, ownscheck.py, knobbudget.py, tools/backlog/cardstate.py, .github/workflows/ci.yml; in the ops repo docs/merging.md, docs/merging-generated.md, tools/merge.sh, tools/gate_scope.py, the worker's env file, and the queue record and worker log of the last 20 hours.

## 0. The day in numbers (V, queue record `queue.jsonl` and `worker.log` of the merge worker)

| What | Value |
|---|---|
| Queue items in the last 20 h | 53 items, 46 branches: 44 merged, 7 failed, 2 open |
| Failures by cause | 4 ownscheck (#2019, #2024, #2025, #2053), 2 go-whole on a repo-walking test (#2047 `TestTiersCoverEveryScenario`, #2057 `TestNoNewDirectTimeCalls`), 1 preflight with no reason stored (#2067) |
| Failures that were a product bug | 0 of 7 |
| Merged heads whose own CI run never finished (`ci: superseded`) | 17 of 44 (48 of the last 150) |
| Code merges gated on a package subset, not the whole repo | 14 (`gate_scope: N package(s)`) |
| Docs-only merges | 13 (the standing rule allows 3 a day) |
| Median merge time | 5.9 min; the two go-whole failures burnt 14.5 and 10.6 min each before failing |

Not seen in the log and taken from the brief (U): the uilint CSS failures and the branch with no card. The queue itself is fast and mostly right. What costs time is everything the agent could have known before queueing and did not, and one hole that lets a repo-wide test fail on somebody else's branch.

## 1. Every rule and process: verdict

| # | Rule or process | Verdict | One line of evidence |
|---|---|---|---|
| 1 | Own worktree, branch `agent/<name>`, commit often, no `git stash` | KEEP | No lost-work incident in the 20 h log (V); cheap |
| 2 | Agents never push; only the queue pushes main | KEEP, reword | True in practice: the worker pushes (ops docs/merging.md:25, V). AGENTS.md:30 says "the coordinator pushes", fast-lane.md:50 says "never a push to main by hand", hooks.md:9 documents a hand-push bypass |
| 3 | Every job has a card; card carries `owns:` | KEEP | Auto-Done and the generated shared files depend on it (ops docs/merging-generated.md:17, V) |
| 4 | `owns:` enforced by ownscheck | FIX | 4 of 7 failures today. The matcher rejects a directory written without a trailing slash (run: `owned('cmd/d2splits/main.go', ['cmd/d2splits'])` is False, with `/` True, V); it also rejects a new card file of a follow-up task and a `_test.go` beside an owned file (#2019, #2024, V) |
| 5 | Guard on docs/adr, decisions.md, GLOSSARY (`allow-adr`) | KEEP | Enforced, never softened (ownscheck.py:100, V). Side effect in section 3, C3 |
| 6 | Shared files generated at merge | KEEP | Removed a whole class of conflicts (ops merging-generated.md:3). One stale pointer still tells agents to write lines (C6) |
| 7 | Definition of Done block (6 boxes) on every card | DROP | Warn-only by design, never gates (backlog-howto.md:67, V); 4 of its 6 lines repeat `result:`, `evidence:` and checks that are machine-checked elsewhere; it produced WARN noise on #2053 today (V) |
| 8 | cardstate (result filled, boxes ticked) | SIMPLIFY | Useful, but it runs as `warn` at `mergeq add` (ops merging.md:63), so #2056 and #2066 merged with an empty `result:` or an open box and stayed open after merge (V). Make it strict for `result:` only |
| 9 | Closed label scheme, milestone per card, Size line, assignee | SIMPLIFY | 6 label families, 8 statuses, 12 kinds (backlog-howto.md:69 to 89, V). Nothing failed on it today, but every card pays for it; keep component, kind, milestone; drop the D2d-area family and the Size line (S) |
| 10 | 8 statuses incl. Queued, Dark, Verify | KEEP | Set by tools, not people (backlog-howto.md:40, V) |
| 11 | Contracts (`docs/contracts/`, Numbers tables, check.py) | KEEP | Small (19 files), checked against knobs.md, numbers have one owner (contracts/README.md:19, V) |
| 12 | CRUTCH RULE, `writes after start: N` | KEEP | The one rule every verdict leans on; mechanically checked (cheats.md:16, V) |
| 13 | Run labels EARNED / SETUP-EQUIPPED / SETUP / CHEATED / IMPOSSIBLE | FIX | Clear in code (internal/scenario/ledger.go:21, V) but not in prose: three docs name different sets, and "solid" has no label of its own (C1, C2) |
| 14 | "Solid" = act boss kill, 2 of 3 held-out seeds | FIX | Defined once, in a dated index line, with a word ADR 0033 forbids for the only runs that have passed (C1) |
| 15 | Holdout seeds 16 to 23 never tuned on | KEEP, extend | soak-gates.md:138 (V). The solid rule uses other seeds (101 to 103) and nothing records when a held-out seed is spent (section 4, G5) |
| 16 | Fast lane: ship on, canary rollback | KEEP | Matches how 44 merges a day actually flow; honest about its limits (fast-lane.md:44, V) |
| 17 | Dark-launch ledger, cap, weekly ratchet | SIMPLIFY | Cap is 27, real count of `dark` rows is 4 (V, data/darklaunch): the cap gates nothing. The real leak is 10 rows `enabled` and not graduated, which the doc calls "a defect" (dark-launch.md:20) and no check dates |
| 18 | Knob budget `knob_net: owner-ok` | DROP the approval, keep the report | Section 2, item 5 |
| 19 | Threshold evidence rows (n >= 2 or margin model) | KEEP | Right idea, 2 files governed; still report-only (C8) |
| 20 | Timing-test and flaky-test rules | KEEP | Both name the incident that caused them and the pattern to use (V) |
| 21 | Scoped merge gates plus "push without waiting" | FIX | The pair is why a failing test reached main unblamed (section 2, item 1) |
| 22 | Whole-repo Go only on the worker host | KEEP | Head box is small (V, rules); but see G1 for the two tests agents should run locally |
| 23 | Process registry (`agentrun.sh`, `agentreap.sh`), no pkill | KEEP | No orphan incident in the window (U beyond the log) |
| 24 | One instance per agent, hidden instances only, provenance rule for test heroes | KEEP | Private overlay; clear, each line has a dated reason (V) |
| 25 | Private overlay repeats the memory-write and CRUTCH paragraph of AGENTS.md | SIMPLIFY | Two copies of the same rule already differ from cheats.md (C4); keep one, point to it |
| 26 | Docs diet: 3 docs-only merges a day, research needs a reader | DROP the number, KEEP the reader rule | 13 docs-only merges today (V); the cap is not enforced anywhere and nobody stopped |
| 27 | `> status:` banner on superseded docs | KEEP, enforce | 294 of 443 top-level docs carry one; 149 do not (V, `head -6` scan). docs/ holds 1959 markdown files |
| 28 | WIP limit 3 / agent cap 6 | FIX | Two numbers, neither held: 46 branches in 20 h (C5) |
| 29 | Brief of at most 12 lines, report under 250 words | KEEP | Cuts re-reading; the standing text lives in rules-short.md (V) |
| 30 | Model routing table | KEEP | One table, one place (rules-short.md:14, V) |
| 31 | Weekly whole-project review | KEEP, cap it | First issue today is long, with stable row ids that the next issue diffs against (docs/reviews/weekly/2026-12-03.md, V). Good format. Five sibling reviews ran the same day; one weekly plus at most one topic review is enough (S) |
| 32 | V/S/U honesty tags | KEEP | The best habit in the repo; used in nearly every doc read (V) |
| 33 | Build-flexibility rules (no skill id in Go, two-build tests) | KEEP | Backed by two ratchet checks in check.sh (literalcount, build tables, V) |
| 34 | Leakcheck `-mode fail` at preflight and gate | KEEP | Caught a real secret-class hit on #1997 (worker.log, V) |
| 35 | Pre-push hook | DROP | Warn-only, runs on a path agents never use (hooks.md:14, V); the queue runs the failing form |
| 36 | Strategy change needs a paired A/B of 8 seeds | SIMPLIFY | backlog-howto.md:112; U whether any card in the window did it. The solid rule (2 of 3) now carries the same job with fewer seeds; state one seed rule per claim type (section 5, P6) |

## 2. Top 10 friction costs, ranked, with the fix

1. **A repo-walking test fails on an innocent branch (risk: red main, wrong blame).** `MERGE_SCOPED=1` gates only the changed packages and their importers (ops tools/gate_scope.py docstring, V). `internal/gclock` `TestNoNewDirectTimeCalls` and `internal/scenario` `TestTiersCoverEveryScenario` walk the tree, they import nothing of the changed code, so they are out of scope. #2054 splitsave merged on a 118-package scope with `ci: superseded`; the next whole-repo gate, #2057 stagefix, failed on the gclock test it had not caused (V). **Fix:** in ops `tools/gate_scope.py` add an always-run list (`./internal/gclock`, `./internal/scenario` at minimum; every package whose test calls `filepath.Walk` on the repo root) appended to every `pkgs` answer. Cost: under an hour, a few seconds per merge.
2. **`ci: superseded` hides which merge broke main.** ci.yml:19 to 21 sets `cancel-in-progress: true` for the main ref, and the worker allows 6 pushes in flight (`MERGEQ_NOWAIT_MAX=6`, V). 17 of 44 heads today never had their own CI result. The pipeline audit of 11-24 raised this (row 2) and the answer was to count superseded as green. **Fix:** ci.yml `cancel-in-progress: ${{ github.event_name == 'pull_request' }}`. Cost: more CI minutes; risk: CI queue depth on a 44-merge day (U, measure for a week).
3. **ownscheck matcher (4 failures today, 11 in the worker log).** **Fix in `tools/ci/ownscheck.py` `owned()`:** treat a pattern with no glob character as a path prefix whether or not it ends in `/`; allow any `_test.go` in the directory of an owned `.go` file; allow a card file the branch ADDS under `backlog/tasks/` (only edits of an existing foreign card fail). Add the three cases to `test_ownscheck.py`. Cost: one hour. Also make `new_task.py --owns` append `/` when the path is a directory.
4. **Agents are told to run 2 checks; the queue runs about 20.** AGENTS.md:12 names contracts and backlog check only. `tools/preflight-local.sh` runs the queue's own preflight set (V) and is named in no agent-facing doc (grep of AGENTS.md, START-HERE, backlog-howto, docs/agents: no hit, V). **Fix:** replace AGENTS.md:12 and :13 and backlog-howto.md:17 with one line: "Before reporting run `tools/preflight-local.sh`; paste its last line in the report." Put the two tests of item 1 into that script. This alone would have caught 6 of today's 7 failures before queueing (S).
5. **Knob budget approval (`knob_net: owner-ok`).** Opinion: drop the approval, keep the count. Evidence: (a) it has never gated: check.sh:64 still passes `--report` 8 days after "one session" (V); (b) it reads `docs/knobs.md` at the branch tip (knobbudget.py:121), a file agents are told not to regenerate in a branch (generated-files.md:8), so a branch that follows the rules shows net 0 and only a branch that breaks them gets the finding (V both files, S consequence); (c) the count fell without it: 504 knobs on 11-26, 474 on 11-30, 478 today (V, knobdump block per date) because graduations delete knobs; (d) 6 cards ever carried the key (V). **Fix:** delete rule 3's owner-ok clause in threshold-governance.md and backlog-howto.md:14; have the merge step print `knobs: N (+a -r)` in the queue note from the regenerated file; the weekly review tracks the total. Keep the evidence-row half.
6. **Card file that the tools cannot parse turns main red.** At 18:39 the status regen failed inside auto-Done, was logged as `(ignored)`, the follow-up commit was pushed and CI went red on it (worker.log, V); a fix branch followed. **Fix:** ops `tools/auto_done.py`: a regen failure aborts the follow-up commit instead of being ignored; `tools/backlog/check.py` parses every changed card with the same function `tools/backlog/status.py` uses, so the queue preflight refuses it.
7. **Failed items do not say why, and the agent is not told.** #2067 stores "preflight failed (gate would fail); nothing touched" and nothing else (V). Audit row 9 (11-24) asked for the same. **Fix:** ops `tools/mergeq.py`: always store the first FAIL line; write failed items to the board card of the branch.
8. **Re-reporting and the add/fail/fix loop.** S: each failed add costs one coordinator round and one agent resume (about 35 k tokens of standing docs per fresh agent, coordinator-efficiency.md:7). Items 3, 4 and 7 remove most of it; no separate rule needed.
9. **Three sources for "what do I run before I report".** AGENTS.md:12, START-HERE.md:44 to 53 (7 commands), backlog-howto.md:16 to 17, ci-checks.md. After item 4 the other three become a pointer.
10. **Doc volume.** 1959 markdown files; docs/process has 94, of which 23 still discuss OpenSpec, removed on 11-04 (V). An agent told to "read the doc of your area" pays for this. **Fix:** one archive pass of docs/process (sandbox-devp*, spec-*, openspec-*, build-hosts-*, card-triage, cleanup-plan: about 30 files) into docs/archive/process/ with stubs. Cost: one Haiku job.

## 3. Contradictions and stale statements

- **C1, "solid" against SETUP-EQUIPPED.** decisions.md:164: "a build is SOLID for an act when the uncheated bot kills that act's boss ... 2 of 3 seeds, judged on held-out seeds". decisions.md:165: SETUP-EQUIPPED is "never \"uncheated\"". docs/probes/andariel-heldout-paladin-2026-12-03.md:1 and :5 call a SETUP-EQUIPPED run on a played clvl 20 clone the "Official held-out Andariel check ... PASS, 2 of 3", while the weekly review of the same day says nothing is solid (W1-1). Both are careful; the vocabulary is missing a word for "passes with the fixed kit". SOLID is not in GLOSSARY.md and not in the Current truth block (V, grep).
- **C2, three label sets.** ADR 0033:11 "a fifth ledger setup tag ... between EARNED and SETUP"; internal/splits/compare.go:63 ranks four labels and has no SETUP; decisions.md:160 adds a sub-tag "CHEATED constrained". The brief for this review named three.
- **C3, Current truth header.** decisions.md:5 "Last verified against ADR 0033 on 2026-12-03", yet no bullet in the block mentions SETUP-EQUIPPED, the solid rule or the two-class parallel decision; they sit only in the dated tail (lines 163 to 169). The guard rule keeps agents out of the file, so the block lags by design.
- **C4, cheats.md against itself.** :4 lists 14 throwaway characters, :24 "Character allowlist (Testy, Botty, Navi, Combi, Towni, Booti, Multi". :45 "Baseline for any gate soak (G1, G2, 24 h)" uses names decisions.md:23 retires ("do not use them"). :48 "a character that appears in the ledger (any kind ...) never counts toward a gate" against :34 to 37, where a ledgered gear write gives the official label of the held-out check. AGENTS.md:43 "Writing is allowed for four purposes only" against cheats.md:14 "and for one more purpose since 2026-11-21".
- **C5, how many agents.** decisions.md:24 "The WIP limit of 3 implementation agents stays"; coordinator-efficiency.md:10 "Cap concurrent agents at 6"; 46 branches queued in 20 h (V).
- **C6, shared-file lines.** rules-short.md:28 "Shared-file lines go in `backlog/merge-lines/<branch>.txt`" against AGENTS.md:8 "NEVER edit ... the merge step generates them".
- **C7, dark-launch ledger path.** AGENTS.md:52 "adds its row ... to `data/darklaunch.json`"; dark-launch.md:10 says `check.py` fails "when `data/darklaunch.json` (the old one-file ledger) comes back". Following AGENTS.md fails the gate.
- **C8, expired rollout text.** check.sh:59 "Owns findings are warnings until 2026-12-01" (the flag is now a no-op and the check is hard, which is why today was the first full day of owns failures); backlog-howto.md:13 the same; check.sh:63 and threshold-governance.md:17 "report-only until one session has passed" (written 11-26).
- **C9, a card is and is not required.** ops docs/merging.md:35 "mergeq neither requires a card nor a `Change:` trailer"; cardstate.py docstring "A branch with no card carrying its `branch:` is a problem too"; backlog-howto.md:122 "Every agent job gets a task".
- **C10, stale banners and text.** backlog-howto.md:3 says `cmd/changecheck` and the pre-push hook are "unchanged and still authoritative" (removed 11-04); fast-lane.md:52 "Proposed decision (... not in decisions.md yet)" (it is, decisions.md:17 and :159); ci-checks.md:1 "no runner exists yet" and :9 "WIP cap, overlap"; hooks.md:9 `git push forge master`; AGENTS.md:30 fixes the co-author trailer to one model name while the agent definitions and the harness each give another (three values seen in this job, V).
- **C11, docs diet.** backlog-howto.md:115 "At most 3 docs-only merges per day" against 13 today.

## 4. What is missing

- **G1. No cheap pre-merge run of the repo-walking tests.** Per-package tests are allowed on the small box. `go test -count=1 -run 'TestNoNewDirectTimeCalls' ./internal/gclock` and `-run 'TestTiersCoverEveryScenario' ./internal/scenario` belong in `tools/preflight-local.sh` and in the scoped gate's always list (section 2, items 1 and 4). Cheaper than one failure on main by an order of magnitude (S).
- **G2. No per-head CI verdict** while runs are cancelled (section 2, item 2).
- **G3. No deadline on `enabled` dark rows.** `check.py` dates only `dark` and `trial` (dark-launch.md:46); 10 rows sit at `enabled`, one with `review_by` 2026-12-01 (V).
- **G4. No single definition page for run labels and claims.** One table: label, what was written, what may be claimed, what word to use. Today it is spread over cheats.md, test-heroes.md, ADR 0033, GLOSSARY and two code files.
- **G5. No register of held-out seeds.** Nothing records that seeds 101 to 103 are now seen for the Paladin, or forbids tuning on the one that failed and re-running the same three. Also S: 2 of 3 is weak evidence (a build with a true 50 percent kill rate passes half the time); fine as a smoke bar, thin for the word "solid".
- **G6. No expiry discipline for dated rollouts.** Three "until <date>" lines outlived their date (C8). A check that fails on a past date in a `--warn-*-until` flag or a "report-only until" comment would force the decision.
- **G7. No feedback path from queue to agent** (section 2, item 7).
- **G8. Nobody owns the Current truth block between grills** (C3): the guard is right, but then the coordinator needs a standing step, for example the weekly review ends with the proposed bullet text.

## 5. Changes to approve, one by one

| # | What | Why | Cost | Risk |
|---|---|---|---|---|
| P1 | Always-run package list in the scoped gate; same two tests in `preflight-local.sh` | Item 1, G1 | 1 h | none |
| P2 | Fix `owned()` (directory without slash, sibling tests, added cards) | 4 of 7 failures | 1 h | slightly wider owns; the ADR guard is untouched |
| P3 | One pre-report command in AGENTS.md (`tools/preflight-local.sh`), remove the other lists | Item 4, 9 | 30 min docs | about 2 min per agent run |
| P4 | Drop `knob_net: owner-ok`; print the knob delta at merge; weekly total in the review | Item 5 | 1 h | a burst of knobs goes unnoticed for up to a week |
| P5 | Per-head CI on main (no cancel on the main ref) | Item 2 | 10 min | CI minutes; measure a week |
| P6 | One "labels and claims" page; add SOLID to the glossary with two forms: "solid (earned)" and "kit-solid <class>/T<n> (setup-equipped)"; seed register file `data/seeds/heldout.json` | C1, C2, G4, G5 | 2 h, needs `allow-adr` | wording only |
| P7 | Drop the DoD block from `backlog/config.yml`; make cardstate strict on an empty `result:` | Rows 7, 8 | 30 min | an agent that forgets `result:` is refused at add, which is the point |
| P8 | Auto-Done aborts on a failed regen; check.py uses the status parser | Item 6 | 1 to 2 h | none |
| P9 | Store the FAIL line on every failed item and post it to the branch's board card | Item 7 | 1 to 2 h | none |
| P10 | Fix the text: AGENTS.md:52 ledger path, :43 purposes, :30 trailer ("the model that ran"), rules-short.md:28, cheats.md:24/:45/:48, check.sh comments, backlog-howto.md:3, fast-lane.md:52, ci-checks.md | Section 3 | 1 Haiku job; none of these files is guarded | none |
| P11 | Pick one agent number: delete the WIP 3 line or the cap 6 line and state the real limit (queue depth or head-box memory) | C5 | owner decision | none |
| P12 | Dark ledger: set the cap to the real count plus 2; date `enabled` rows (7 days to graduate) | Row 17, G3 | 1 h | forces 10 graduations soon |
| P13 | Delete the docs-diet number, the pre-push hook, the Size line and the D2d-area label family | Rows 9, 26, 35 | 1 h | none seen |
| P14 | Archive pass over docs/process (about 30 files) | Item 10 | 1 Haiku job | none; stubs stay |

What I would cut outright, in order: the DoD block, the `owner-ok` approval, the docs-merge cap, the pre-push hook, the dark-ledger weekly ratchet. Each is a rule that today either gates nothing or is not followed, and each costs reading time on every card.

What I would not touch: the CRUTCH RULE and the writes counter, the guard on ADR and decisions, generated shared files, the fast lane, leakcheck, V/S/U tags, the timing-test rule. They are the reason 44 branches can land in a day without anyone reviewing a diff by hand.
