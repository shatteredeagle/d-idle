# Coordinator runbook

> status: current, first revision of the lane layout (ADR 0044, owner 2026-12-14), extended 2026-12-22 (queue knobs, owner scripts, ready lists, feeder, hygiene ratchet, evidence). Source: [lanes-proposal-2026-12-14.md](../research/lanes-proposal-2026-12-14.md), sections "The coordinator" and "Restart from the repo". The short form a session loads is `lanes/coordinator/CLAUDE.md`.

## What a fresh session can rebuild, and from what

| State | Where it lives | Rebuilt with |
|---|---|---|
| The board (cards, status, dependencies, lane) | `backlog/tasks/` on `origin/main` | `python3 -I tools/backlog/plan.py`, `board.py` |
| What merged and when | git history of `origin/main` | `git log --merges --first-parent`, `docs/plan/STATUS.md` generated block |
| Cards that disagree with git | computed | `python3 -I tools/backlog/drift.py` |
| Decisions | `docs/decisions.md` ("Current truth" first), `docs/adr/`, the `lanedec-*` cards | read them; `backlog task list -l lane-ops --search lanedec --plain` |
| Lane boundaries | `tools/lanes/lanes.tsv` | `python3 -I tools/lanes/check.py --list <lane>` |
| The wire contract | `internal/watch/testdata/contract/`, `docs/watch-api.md` | `python3 -I ui/tools/wirecheck.py` (when present, card uiwirecheck) |
| Work in flight that is not merged | the `agent/*` branches and their worktrees | `git worktree list`, `git branch --no-merged origin/main` |
| What the lab last checked and found | the lab's result index, outside the repo on the machine that ran it (`~/.cache/d2lab/index.tsv`); the findings themselves are cards | read the last lines of the index on that machine; the cards are on the board like any other |
| The merge queue | the queue's own store, outside the repo (ops) | `tools/ops.sh run mergeq.sh list` |
| What the last session was in the middle of | the handoff file `~/.cache/tick/coordinator-handoff.md` (home cache, outside every repo) | read it |

Not in any repo today, and so lost on a fresh machine: the queue store, the handoff file (it stays in the home cache until the ops move of decision lanedec-08 is done), the owner's answers that were only said in chat. The rule that closes the last gap: an answer is not a decision until it is in a `lanedec-*` card's `result:` or in `docs/decisions.md`.

## Handoff file

Location: `~/.cache/tick/coordinator-handoff.md`. Five headings, at most 40 lines, written at the end of every session and at the session cap:

1. Running now (agent, branch, card, what would tell you it finished)
2. In the queue (entry, state, what to do if it fails)
3. Waiting on the owner (card ids only; the question is in the card)
4. Next three cards per lane (ids)
5. Not finished (what, where the partial work is)

It holds pointers, not content: anything that needs more than a line belongs in a card.

## Card batch to main

```sh
git worktree add ../board-$(date +%F) -b agent/board-$(date +%F) origin/main
cd ../board-$(date +%F) && tools/ops.sh link
python3 -I tools/backlog/new_task.py "<card>: <what>" --card <card> --owns <path> --component <c> --kind <k> \
    --milestone m-N -l lane-<lane> --branch agent/<card> [--after <card>] --ac "<a check that can fail>"
git add backlog && git -c user.name=Claude -c user.email=noreply@anthropic.com commit -m "board: <what>"
tools/preflight-local.sh
tools/ops.sh run mergeq.sh add agent/board-$(date +%F)    # takes minutes: run it in the background, confirm with `list`
```

`--branch agent/<card>` matters: without it every new card carries the batch branch and the merge step sets them all Done.

## Splitting a job that crosses lanes

1. Name the lanes: `python3 -I tools/lanes/check.py --lane-of <path>` for every path of the job.
2. One card per lane, bottom-up (core, bot, api, ui), each `--after` the one below.
3. Each card states: what it adds, that main is green after it alone, the rollback, the green checks.
4. The lower card's `result:` carries what the upper card needs (function name, JSON path and type).

## Session lanes (first revision, owner 2026-12-14)

| Lane | Session | Workers | Writes |
|---|---|---|---|
| ui, api, bot | a lead each (api only if the split is decided after the pilot) | yes, one per card | its paths, through cards |
| lab | a lead | none | run results outside the repo, and cards; never code |
| core, release (ship), ops | none | workers briefed by the coordinator or by the lane that needs the change | through cards |

The lab's cards reach main the same way as yours: a card-only branch that you queue.

## What the coordinator may write

`backlog/tasks/`, `backlog/milestones/`, and, only when the owner decided and the card has `allow-adr: true`, `docs/decisions.md`, `docs/adr/` and `GLOSSARY.md` (the owner's grill session or a brief that names the file writes them; no worker does). Exception (owner 2027-01-01): dated lines appended to docs/decisions.md on the board branch need no `allow-adr` flag; ADR, GLOSSARY and Current-truth edits still do. Nothing else: code, tests, tools, workflows and lane docs are cards for a lane. The generated shared files are written by the merge step.

## Session start, the owner and the tick

The first five commands are in `lanes/coordinator/CLAUDE.md`. The owner is reached through `docs/needs-you.md` and AskUserQuestion popups. The tick cron (`7,22,37,52 * * * *`) is session-only: recreate it with CronCreate from the handoff's tick section and confirm with CronList. Messaging between sessions: `lanes/MESSAGING.md` when present (coordinator session `didle-coordinator`; `supervise.sh` adds `--remote-control didle-coordinator` to the coordinator start automatically, no hand-set CLAUDE_ARGS needed; `LANESUP_NO_RC=1` opts out).

## Backlog hygiene

`python3 -I tools/backlog/hygiene.py` (read-only, about 10 s) counts the open cards without a lane label, with a wrong lane, Verify cards that are stale or fully ticked, dead dependency roots, idle In Progress cards and the rest (docs/process/backlog-hygiene.md). Per tick: run it; when a count rose, find the cards with `--json`, send each to its lane and never let a branch add debt.

- Two checks (V: header of `tools/backlog/hygiene.py`). `--check` was the blocking gate and is WARN-ONLY since 2027-01-01 (owner; it exits 0 and prints the WORSE lines; the text here describes the comparison): CI compares the branch with its base ref, a delta, and WARNS on a worse count. `--check-baseline` compares with the committed `tools/backlog/hygiene-baseline.json` and is a warn-only reference (workflow hygiene-baseline.yml). A baseline below the real counts turns that workflow red on every push (V: docs/probes/mergeq-ci-pending-2026-12-22.md, run with "WORSE hygiene verify_all_ticked: 104 > baseline 99"); the merge queue judges only the `ci` workflow, so it is a WARN line, never a hold.
- Ratchet rule: `--write-baseline` only AFTER the sweep cards (dead dependency, idle In Progress, all-ticked Verify, epics) have merged, on a `backlog/`-only branch with the tool unchanged, and only when every count is at or below the old one. Writing it earlier freezes today's debt as the reference. To see which cards raised a count since a baseline, run `hygiene.report` on the baseline commit and on `origin/main` and diff the id lists (the measurement in the probe above, V: it names the five all-ticked Verify cards behind 99 to 104).
- Clock metrics (V: header) are enforced in the delta only on the worker host (`HYGIENE_CLOCK=1` or a queue file present) and are report-only in a CI clone.

## Merge queue: knobs, holds, restarts

Source (V): the header block of `tools/mergeq.py` and `docs/mergefast.md` in the ops checkout (read-only for you; `tools/ops.sh run mergeq.sh <cmd>` is the way in). Lower `--priority` runs first (default 5).

| Knob (worker env) | Default | What it does |
|---|---|---|
| `MERGEQ_BATCH` | 1 | docs-only items that are eligible together merge as one batch: per-item preflight, ONE gate pass, ONE push, ONE CI wait; a batch gate failure rolls back and the items run one by one (`nobatch`) |
| `MERGEQ_BATCH_MAX` | 8 | most items per batch |
| `MERGEQ_BATCH_CODE`, `MERGEQ_BATCH_CODE_MAX` | 0, 4 | a Go-diff item may start a batch with others whose changed files are disjoint (go.mod and go.sum never); one gate pass; a failure rolls back and each runs alone |
| `MERGE_BATCH_PF_PAR` | 1 | item preflights of a batch run N side by side (read-only worktrees) |
| `MERGEQ_DOCS_NOWAIT` | 1 | after a docs-only push the next docs-only item or batch starts without waiting for that run's CI |
| `MERGEQ_NOWAIT_CODE` | 1 | the same for a code item (its own preflight and gates still run); 0 restores the wait for green |
| `MERGEQ_NOWAIT_MAX` | 3 | at most this many pushed heads with CI still pending (auto-Done follow-up heads do not count); at the cap the worker waits for the oldest |
| `MERGEQ_GATE_FALLBACK` | unset = hold | when the usual gate host refuses a whole-repo gate, gate on this second host for `MERGEQ_GATE_FALLBACK_FOR` (1800 s) instead of holding |
| `MERGEQ_DOCS_PRIORITY` | 3 | priority given at `add` to docs-class branches so they run before code (5 switches it off) |

V for each default: `tools/mergeq.py` header and the `os.environ.get` lines (BATCH_MAX 8, DOCS_NOWAIT 1, NOWAIT_CODE 1, NOWAIT_MAX 3, GATE_FALLBACK unset). `MERGE_BATCH_PF_PAR` is read in `tools/merge_batch.sh` (default 1).

Why "CI of main is pending" holds appear (V: docs/probes/mergeq-ci-pending-2026-12-22.md, read of `nowait_decision`, the env file and the worker log): a pushed head stays pending until a later head's CI goes green (`resolve_pending`). Merges take about 2 minutes and main's CI 14+ minutes under load, so pushed heads pile up; at `MERGEQ_NOWAIT_MAX` the worker sets `pending_ok=False` and every item, docs-only included, reads "CI of main is pending". That is the cap, not a rule that docs branches wait. A red CI of any pending head holds ALL items ("holding all items, fix main"); there is never an auto-revert. The probe found the cap at 6 with six distinct pending heads; a later read of the env file showed 10 (V, 2026-12-22). Check the live value in the env file before you reason about a hold. A fix-forward lane for a red main exists (`mergeq add BRANCH --fix-red`, `docs/mergefast.md`).

Where the settings live (V: the `_load_env_file` docstring in `tools/mergeq.py`): the worker env file, `~/.config/d2-mergeq/env` (KEY=VALUE lines; a variable in the real environment wins; of two lines for one key the FIRST wins and the later one is only logged at worker start). The worker reads it at start only, so EVERY env change needs a daemon restart (`tools/mergeq.sh daemon stop; tools/mergeq.sh daemon start`), and the restart is the owner's step (see the next section). Queued items survive a restart (the queue file keeps them).

Proposed, not applied (U: branch only, not on the ops master when this was written): the ops branch `agent/nowaitload` makes docs-only pushed heads count 0 against the cap and makes `merge_batch.sh` run preflights one at a time when load1 is above `MERGE_BATCH_LOAD_MAX` (40). Check the ops checkout's git log before you cite either as live.

## Launch evening

No deploys on launch evening: freeze the launch inputs by 21:00 (owner decision 2026-12-28).

## Owner apply scripts

Anything that changes the worker env file, restarts the daemon or needs the ops master is the owner's step. You write a small script in the coordinator's cache directory (`~/.cache/tick/apply-<what>.sh`) and hand the owner ONE line: `! bash ~/.cache/tick/apply-<what>.sh`. Pattern (V: read `apply-gatefallback.sh` and `apply-nowaitload.sh` in that directory):
- Header comment: what changes, why, the run line, the rollback (for an env edit: delete the line from the env file, then daemon stop and start; for an ops branch: `git revert -m 1 <merge commit>` in the ops checkout, then the restart).
- It refuses with exit 2 when: a merge item is RUNNING or the merge lock is held (the env-only script also refuses on a QUEUED item); the ops branch it loads is not yet an ancestor of the ops checkout's HEAD (the script does not merge it; the owner merges by hand first); or the setting is already present (exit 0, "already set").
- It changes one variable or one thing per script, appends a dated comment line above an env edit, restarts with `tools/mergeq.sh daemon stop; ... daemon start`, sleeps 5 s and prints `status` and the running and queued items so the owner sees the worker came back.
- You never run it yourself and never edit the env file by hand.

## Ready lists and standing pull rules

Each lane lead has a ready list (`lane-<lane>.md` in the coordinator's cache directory, under `ready/`) and works under the standing rules file there (`RULES.md`, owner go 2026-12-22; V: read just now). The coordinator is the backstop, not the engine:
- Keep 1 to 2 Sonnet workers running per lane lead while the ready list has cards (this is the coordinator's queue-pull limit, not an agent cap; coordinator-efficiency.md rule 6 keeps at least 3 running in all). Pull the next card when running workers < 2, the worker host's 1-minute load < 40 and total code workers on the box < 5 (these are the coordinator's queue-pull resource limits, not lab-run limits; owner 2027-01-01, Q16: lab arms have no load gate, see docs/decisions.md section 2027-01-01); send the coordinator one line ("started <card> branch agent/<x>"), do not ask first.
- Queue priority (owner 2026-12-26): lab branches queue at priority 1, ahead of CFG and dark-knob cards; CFG cards go alone, then repin.
- CFG-changing cards (they bump `release/gates.json` config_hash) never start or queue without the coordinator's word, one at a time through the queue.
- Heavy steps (whole-repo test or vet, builds) run at nice 19 on the worker host, `-p 2`, only when load < 30 (coordinator resource management, same note as above). Rule 3b and rule 8: `tools/preflight-local.sh` once per branch tip, at nice 19 (`nice -n 19 tools/preflight-local.sh`), never in a loop; a failed tip is fixed, then one rerun.
- Self-refill: with fewer than 2 cards left, the lead reads the READY section of `python3 -I tools/backlog/board.py` and `python3 -I tools/backlog/plan.py --lane next`, keeps its own lane's cards, skips CFG-changing and owner-decision cards, orders by the owner's priorities, appends them to its ready file and pulls the first, and says so in the same line. A lane at zero workers with an empty list is a failure of this rule.
- Questions for the owner go on the card and to the coordinator; popups come from the coordinator only.
- You refill a list by appending a dated `## refill <time>` block with card ids and one line each.

## Queue feeder

`tools/queue-feeder.sh` adds finished `agent/*` branches to the merge queue one at a time from a list file, skipping the skip-list branches and any branch whose worktree is dirty or whose preflight is not clean; it waits for each item to merge or fail before the next and never retries a failure. Behaviour, flags, the owner's start steps and the idle report (`tools/idle-report.sh`) are in `docs/process/queue-feeder.md` (V: read; its tests are shell tests, the real queue was not touched). Your job: keep the list and the skip list (CFG-chain branches stay there until you release them), and read the feeder log when a branch stays unqueued. The feeder has no daemon unit: it runs under `tools/agentrun.sh queuefeeder --ttl ...`, so after the ttl it is restarted by the owner.

## Honest evidence

- Never tick a live box (a `live check` criterion) without a run: those boxes stay open and move to `docs/live-checks.md` at merge; the card still closes.
- A play-behaviour change without an earned or zero-write run is "merged, not verified live" in its `result:` (AGENTS.md, "Earned evidence").
- A card whose job is not finished carries `partial: true` and a `partial_reason`; `finish.py` writes them when non-live boxes are still open (docs/backlog-howto.md). A result line says what was verified and what was not; an unverified claim is tagged U in docs and reports.
- Do not accept a worker report that ticks everything and says "verified" without a log line, scenario or merge commit in `evidence:`; send it back.

## Reconcile after merges

`python3 -I tools/backlog/drift.py`, then `python3 -I tools/backlog/board.py` (READY list), then one line per lane lead: what merged, what is now unblocked.
