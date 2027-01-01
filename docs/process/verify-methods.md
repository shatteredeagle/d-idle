# Verify methods: proof criteria, tagging protocol, closing rule

> status: current. Protocol decided by the owner 2027-01-01 (answers below); stage 1 (WARN) implemented by card verifyby. Drafted 2027-01-01 from origin/main; V = read in the cited file, U = judgment or not found in the repo.

Sources: [1] docs/process/proving-ground.md, [2] run-labels.md, [3] variable-control.md, [4] live-checks-policy-2026-12-21.md, [5] docs/backlog-howto.md, [6] tools/backlog/check.py, [7] tools/provingground/asserts/evaluate.py, [8] AGENTS.md, [9] docs/decisions.md Current truth, [10] tools/prequeue.sh, [11] docs/barbdual.md.

Board when drafted (V, script over backlog/tasks): 435 Verify cards; 232 own a play path [4], 396 say "not verified", 120 all-ticked, 25 docs-only. These counts go stale; the live WARN count is `python3 -I tools/backlog/check.py | grep -c verify_by`.

## Decisions (owner, 2027-01-01)

1. A drill with generated setup (setup writes declared) alone may close a play-mechanism card, worded as mechanics proof ("mechanics proof, regression test"). Outcome claims still need `live-arm`.
2. `none` cards are bulk-closed after a second read (section E).
3. No new status for outcome cards waiting on an arm: they stay Verify with two tags.
4. Enforcement: WARN first. FAIL for new play cards 7 days after the warning pass merges. FAIL for all Verify cards once the `unsure` count is 0.
5. Act 2 drills stay allowed as regression tests, never quoted as progress (the freeze of [9]).

Note: CHEATED was redefined by the owner on 2027-01-01 (tampered run, impossible setup, or a setup that handed over the quantity under test; a generated, realistic setup on a clean run is not CHEATED). The definition is GLOSSARY CHEATED; this doc defines nothing beyond it, and where it says "generated setup" it means that class.

## A. Methods

Cost: S no lab; M one lab slot; L hours of slots; X owner or hardware.

| Method | Counts as proof when | Never proves | Validity checks | Cost |
|---|---|---|---|---|
| Unit test (mem.Fake, fixtures) | pure logic, data or wiring; test named; two builds for combat/economy [8 V] | the rule fires in play (barbdual: offline green, live 97+ pct shield [11 V]) | test fails on the base tree | S |
| Preflight, hygiene, merge gate | never alone; it is the floor | behaviour: the queue runs no scenario tier [9 V] | green on the merged commit | S |
| Fail-before/pass-after | line `proof: fail-before/pass-after` [10 V] | more than the unit test | `NOT PROVEN` is nothing | S |
| Offline scenario tools (validate, smoke) | the row is well-formed | that the row passes | goldens reviewed [1 V] | S |
| Oracle or differential (d2why, d2ddet, navledger) | engine fact or equality; 0 differences, inputs named | bot behaviour | pin stated; a must-fail case exists | S to M |
| Proving Ground scenario | GREEN, `writes after start: 0`, run id, bot pin contains the merge; verdict from game state [1 V] | a quantity the generated setup handed over (gold for economy, level or kit for levelling pace); outcome claims still need live-arm (decision 1) [1][2][8 V]; BLOCKED or PENDING is never a pass [1 V] | `hero_profile` exercises the path; positive assert | M |
| Drill (scenario on two pins) | same row, seed and class: RED on the merge's parent, GREEN on the merge; both run ids | outcome rates | RED on the asserted signal, not BLOCKED; a positive signal, plus a trigger count for an absence; long enough for the state to form (mercdowndrill lesson, U) [3 V] | M |
| Fault drill | a drill whose row injects the fault (failed chore, stuck flag, timeout) | how often the fault occurs | injection declared in the row; only socket fault sets exist (cmd/d2scenario/faults.json V) | M |
| Arm assert (stored Earned arms) | asserts.jsonl row reads PASS on at least `min_arms`, none FAIL [7 V] | anything when NOT-EXERCISED; outcome on a bundle arm [7 V] | merge is an ancestor of the arm pin; Earned; pattern grepped in merged code first (TASK-75707: asserted text never logged, V) | S |
| Live arm (G1 attempt) | Earned label, registered fresh seeds, `writes after start: 0`, runner verdict, decision rule written before [2][3 V]; 10 seeds, stop-loss | which fix caused the change on a bundle | every fix since the last attempt has a short proof (owner 2027-01-01) | L |
| Soak, baseline, fidelity | stability or rate over hours, same label rules | one mechanism | same config as the baseline [2 V] | L |
| UI check | headless screenshot or scripted API call [9 V, ADR 0031] | taste, feel | captures own window only | S |
| Hardware, packaging | run on the named OS or device, bundle hash | other platforms | exact bundle | X |

## B. Decision procedure (first match wins)

1. Result or evidence already holds the closing evidence of section C for some tag: `proven`.
2. Result reads as failed or was measured on an old pin and looks worse: `reopen`.
3. Every `owns:` path under docs/ or backlog/, or kind research, or a diagnosis with no code change (its live check belongs to the fix card): `none`.
4. Needs Mac, Windows, a device, a signed bundle or the owner's machine: `hardware`.
5. Owner decision or taste (ADR 0031 items 3, 4): `owner`.
6. Page or watch-web change: `ui`.
7. Component ops or lab tooling whose check is "first real use shows X": `ops-run`.
8. Claim is a game or engine fact, or fork-equals-game: `oracle:<tool>`.
9. Card is a scenario row, assert or lab verb: `scenario:<id>`.
10. Owns a play path [4]:
    - fixed path is a rare fault: `drill:<id>` with injection; no row: `scenario-new`;
    - a row exists (named on the card or in tiers.json): `drill:<id>`;
    - live_check is "an earned arm logs X": `arm-assert`;
    - otherwise: `scenario-new`.
    - add `live-arm` (or `soak`) as a second value when the claim is an outcome: a rate, deaths, kills, "fewer", "vs baseline", a changed default.
11. Remaining code with tests: `unit-only`.
12. Not decidable from the card: `unsure`.

Dark-knob cards: same tags, proof runs with the knob on.

## C. Tags and closing evidence

`verify_by:` holds one or two values; the card closes when each has its evidence in `proof:`.

| Tag | Verify to Done needs in `proof:` |
|---|---|
| `none` | the file, and "docs only" |
| `unit-only` | test names, the `proof:` line of prequeue or a named must-fail test, merge hash |
| `oracle:<tool>` | command, inputs, pass line, pin |
| `scenario:<id>` | run id, class, seed, GREEN, `writes after start: 0`, setup tag, pin |
| `drill:<id>` | the scenario fields twice: RED run id on the old pin, GREEN run id on the new pin, the positive signal |
| `scenario-new` | cannot close; `verify_ref: TASK-n` names the scenario card; retag when the row exists |
| `arm-assert` | table row, PASS count, arm ids, pin |
| `live-arm`, `soak` | experiment id, label Earned, seeds, verdict against the pre-written rule |
| `ui` | screenshot or API transcript path |
| `ops-run` | date, job or queue id, the observed line |
| `hardware`, `owner` | date, who, what was seen |
| `proven` | the existing evidence, copied |
| `reopen`, `unsure` | cannot close; one-line reason |

A proof with generated setup (setup writes declared) closes a mechanism claim only; the result says "mechanics proof, regression test" [8 V] (see the CHEATED split in decisions.md 2027-01-01).

## D. New cards

- A card that owns a play path, or carries `verify: live`, states `verify_by:` at creation and the planned proof in `live_check:` (row id, assert, old and new pin).
- No row exists: the author files the scenario card first and sets `scenario-new` plus `verify_ref:`. The fix may merge; no long arm starts while any fix since the last attempt is `scenario-new`, `unsure` or unproven (owner 2027-01-01).
- A log-line proof names the exact string and the file that prints it on main.
- A tag changes only with a reason in the card notes; to a stronger method freely, to a weaker one by the coordinator only.
- Long arms stay the final gate.
- The first barbdual drill was invalid (played profile never equips, U): a drill names the profile that exercises the fix.

## E. Tagging pass over the existing cards

- "not verified" in the result: never `proven`; ticked boxes and `verified: offline` are not proof for a play card.
- Evidence that is only a merge hash, "board-drift", "board-close sweep" or "groomapply" (V, sampled cards) is not proof: tag from `live_check:`.
- All-ticked non-play cards: `unit-only` or `none`, Done candidates; all-ticked play cards stay Verify [4 V].
- Result says "verified live": `proven` only with a run id or log reference and a date; else `unsure`.
- `unsure` always carries a reason; never guess a scenario id: it must exist in tiers.json.
- Output: one TSV (task, tag, reason), applied in one commit after the audit.
- Second reader re-checks: every `proven`, `none`, `reopen`, `unsure`; every `unit-only` on a play path; 10 percent of each other tag (at least 5). Above 10 percent disagreement in a tag: redo that tag.

## F. Schema (stage 1 implemented)

Keys, both optional in stage 1:

- `verify_by:` one or two values from the vocabulary of section C (block list, or a flow list `[a, b]`). Grammar: `none`, `unit-only`, `scenario-new`, `arm-assert`, `live-arm`, `soak`, `ui`, `ops-run`, `hardware`, `owner`, `proven`, `reopen`, `unsure`, and `oracle:<tool>`, `scenario:<id>`, `drill:<id>` with a non-empty id. An unknown value, or more than two, FAILS check.py.
- `proof:` free text, the closing evidence of section C.
- `verify_ref:` (a task id, required with `scenario-new`) is stage 2, not implemented.

Stages:

- Stage 1 (now): `check.py` prints `WARN` for a card in status Verify, or a card that owns a play path, without `verify_by`; `cardstate.py` warns the same for the branch's cards. `new_task.py --verify-by V` (repeatable, validated) is required with `--worker` and with `--verify live`. Nothing else is strict.
- Stage 2, 7 days after the warning pass merges: FAIL for cards created on or after that date that own a play path or carry `verify: live` without `verify_by`; FAIL a Done card with `verify_by` and no `proof`; check that a `scenario:`/`drill:` id exists in tools/provingground/scenarios/tiers.json (U: not done in stage 1, ids are only shape-checked). The stage 2 extras here are coordinator detail, not an owner answer.
- Stage 3, when the `unsure` count is 0: FAIL any Verify card without `verify_by`.

"Play path" is the policy of [4]: `owns:` has a path under `internal/bot`, `internal/combat`, `internal/nav`, `internal/town`, `internal/pickit`, `internal/plan` or `internal/game` (V, same list as `PLAY_PREFIXES` in the ops tool). The list lives in check.py as `PLAY_PREFIXES`.

## Contradictions found (drafting time)

- [5] says Verify to Done adds `verified: <date> <where> <how>`, but [5] "Closing fields" and [6] allow only `live|offline|U`. The code wins; free text goes in `proof:`.
- [8] "a behaviour change to play is Done only with an earned or zero-write run" against closing on a drill with generated setup: resolved by decision 1 (mechanics proof only; outcome claims need `live-arm`).
- ADR 0020 "merge only with a green scenario" against [9]: Current truth wins, the gate proves no behaviour.
- The drafting brief said 389 scenario ids. tiers.json has 453 rows (V); the status page shows 375, generated 2026-12-10 (V, stale).
- Private rules: night window 23:00 to 07:00, 3 runs. [9]: 00:00 to 08:30, unlimited. Both superseded 2027-01-01 (owner): the worker host is open all day; the private file in the ops repo still carries the old window (follow-up).

## Rollout

1. This doc, the schema and the WARN (card verifyby).
2. Tagging pass over the existing cards (section E), a separate job and commit.
3. Stage 2 seven days after (1) merges; stage 3 when `unsure` is 0.

