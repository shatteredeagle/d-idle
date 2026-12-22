# codegraph verdict, 2026-12-22

> status: tally of the codegraph measurement (cards TASK-75261 pilot, TASK-75277 deploy); proposes one decision card, files nothing. Sources: docs/research/codegraph-pilot-2026-12-21.md, docs/research/codegraph-deploy-2026-12-21.md, docs/agents/codegraph.md, the two cards' `result:` lines. Tags: V = measured in those runs (read here as a report, not re-run), S = stated in a doc, U = not measured or no record found.

## What the evidence covers

Two measurement runs, both offline on the worker host, one scratch worktree each (V in the sources). No card, probe doc or merge line in the repo records a lane session or worker using codegraph on a real card (grep of `backlog/tasks`, `docs/probes`, `docs/research`, `docs/process`: only the pilot, the deploy card and the how-to mention it). The deploy card's own result says "not yet used by a lane lead in a live session" (S).

## Tally

### Useful (V, from the pilot and deploy runs)
- Callers and implementers: `advanceTrip` production callers exact (7 functions, 8 sites); `implementations` of the didlebundle `Runner` 2 of 2; `callers Start -f supervise.go` gave 1 where grep gives 16 raw hits.
- Import lookups: 89 of 89 files importing `internal/bot` matched grep.
- Dart callers (`ui/lib`): 3 of 3 questions exact against grep (`FullVideoView`, `AwayPanel`, `_HeroSkills`).
- Query time 0.15 to 0.2 s, MCP explore 0.09 s to about 1.1 s with two sessions; saving is reading steps, not seconds (the pilot says so).
- Sync after one edit: Go file visible in 2.2 s, Dart in 9 s; copying `.codegraph/` into a second worktree and syncing took 15.9 s for 25 changed files against 43 s fresh.

### Not useful or noisy (V unless marked)
- Knob string keys and struct-field reads: missed (Q4 miss, 65 field nodes in 98k).
- Layer violations and lane edges: no concept; `tools/lanes` stays the authority (Q3 miss).
- Calls inside test closures: 2 sites missed, so counts need a grep check; the how-to already says so.
- `Runner` method count 841 against grep 838 non-test and 842 with tests (near, needs `-f`).
- Multi-definition names (10 types called `Runner`) and free-text `codegraph_explore` on a Dart class name return unrelated Go symbols; use `callers` with the exact name.
- Shell scripts: not indexed (languages indexed: Go, Python, JavaScript, Dart, C++, Swift, YAML; shell is not in the file list) (S, pilot table).
- Small changes: no measurement exists (U). The pilot's cost table is per checkout, not per task.

### Init and running cost (V)
| item | pilot | deploy |
|---|---|---|
| full index | 47 s wall, 135 s CPU | 42.6 s (43.5 s wall) |
| index on disk | 322 MB | 322 to 345 MB per worktree |
| peak memory | 2.8 GB RSS (one process) | daemon 0.96 to 1.39 GB after explores, about 180 MB per session |

The coordinator's figure of 71 s init does not match either run (47 s and 42.6 s on a 16-core host at nice 19). It may come from a loaded host or another worktree; no record of it exists in the repo (U). Treat 45 s as the measured number and 71 s as unconfirmed.

## Checking the coordinator's summary
- "Useful for multi-package Go flow lookups": supported in kind (cross-package callers, implementations, imports; V), but the named examples elapsed-clock, sltables and doorbench variants have no report in the repo using codegraph (U). The measured Go examples are `advanceTrip` and the didlebundle `Runner`.
- "Not used or noisy for shell, import graph, small changes": shell not indexed (S) agrees; the import graph is not noisy, it matched grep 89 of 89 (V), so this part is wrong as stated. Small changes: U, no data.
- "Init cost 71 s": not matched, see above.

## Risks that stay (V)
- The daemon starts outside the session process group, outlives it by up to 5 minutes and is invisible to `agentreap`; one daemon per index, up to about 1.4 GB.
- Worker host only; the entry shows a failed server on other hosts (harmless).
- The server instructions say "do not grep"; the how-to overrides that with a count check.
- Untested: token savings, whether a lead asks fewer questions, shared index across worktrees, embedded interfaces and func values.

## Verdict
Both sources agree: an optional read-only helper for lane leads on the worker host, never a CI step, never required. The evidence for "worth it in daily use" is thin: two synthetic measurement runs and no recorded use on a real card (U). Keeping costs one `.mcp.json` entry and a how-to that already exist.

## Proposed decision card (text only, not filed)
Title: codegraph: keep as an optional helper.
Body: Keep the codegraph MCP entry and docs/agents/codegraph.md as an optional read-only helper for lane sessions on the worker host. It stays out of CI and out of credit-runner runs, and `tools/lanes` and grep counts stay the authority. Review-by: 2027-01-19 (four weeks): drop the entry if no card result names a codegraph lookup by then. Acceptance: (1) at least one lane lead records a real lookup in a card result (what asked, answer matched grep or not); (2) the 71 s init figure is either reproduced or struck from the coordinator notes; (3) the daemon is added to `agentreap` or the how-to says to stop it.
Live check: owner says keep or drop.
