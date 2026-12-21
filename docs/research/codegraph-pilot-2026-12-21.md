# codegraph pilot (colbymchenry/codegraph), 2026-12-21

> status: pilot result for card TASK-75261 (card `codegraph`). Not adopted anywhere: no AGENTS.md, .mcp.json or CI change. Consumer: the owner's decision whether lane sessions get a code-graph MCP server.

Tags: V = measured in this run, S = read in a doc or script, U = not tested.

## Verdict

**Adopt for some lanes (bot and api lead sessions, as an optional read-only helper); do not adopt for the Runner-count, layer or knob questions.** It answers "who calls X", "what implements interface Y" and "who imports package Z" in about 0.2 s with fewer reading steps than grep, and it is exact on production call sites. It is blind to string keys and struct fields, misses some calls in test closures, and has no layer concept. The vendor benchmark claims were not used (V: none of them were tested).

## Setup (V)

- Version npm package `@colbymchenry/codegraph`, exact version 1.6.7 (npm, MIT, no install scripts; the platform bundle comes in as the optional dependency `codegraph-linux-x64`), installed with `npm i --prefix <scratch> ...` on the worker host at nice 19. Install dir 303 MB.
- The release installer `install.sh` was downloaded and READ, not run (S, 5.9 KB, `set -eu`): it resolves the latest tag from the GitHub releases redirect, downloads `codegraph-<os>-<arch>.tar.gz` from GitHub Releases into `~/.codegraph/versions/<tag>`, symlinks `~/.local/bin/codegraph`, prunes older versions, and prints a PATH hint. No checksum or signature check, no sudo, no other network. That is why the pinned npm install was used instead.
- `codegraph telemetry off` was run before the first index (V: `telemetry.json` shows `enabled: false`). The tool kept its config under a scratch HOME; the real home got no `.codegraph` dir.
- Index lives in `<checkout>/.codegraph/` of a throwaway detached worktree, excluded through the worktree's git exclude (V: `git status` clean). Nothing from the tool is committed. No API keys, no MCP server was started, no daemon was left (V: `pgrep` empty).

## Cost (V, one run on a 16-core host, nice 19, 19,084 tracked files)

| item | value |
|---|---|
| full index (`init -y --local-only`) | 47 s wall, 135 s CPU |
| peak RSS of one process | 2.8 GB (largest single process; a WAL valve fired at 612 MB WAL, so on a 4 GB box this would hurt) |
| index on disk | 322 MB (`.codegraph/`, SQLite) |
| nodes / edges | 98,818 / 317,813 |
| files indexed | 5,856: Go 4,195, Python 1,022, JavaScript 204, Dart 193, C++ 138, Swift 31, YAML 29; Markdown, HTML, JSON not indexed |
| one query | 0.15 to 0.2 s (grep: about 0.02 s) |

Go and Dart are both present; Dart files appear in the file count and a file-level dependents query returned Dart files, but no Dart question was asked (U).

## The 5 questions (V; ground truth by grep at the same commit; commit differs from the review's, so counts moved)

| # | question | tool answer | correct? | calls tool / grep | time tool / grep |
|---|---|---|---|---|---|
| 1 | callers of the town-trip function `advanceTrip` | 7 production callers (arbChores, runGoal, rest, boardRestock, choresStep, startRepairTrip, lowLifeGate) plus 5 test functions, 16 sites | Production exact (8 sites in 7 functions). Missed 2 test call sites inside closures (`repairtrip_test.go:107,205`); grep total 18 sites. The "about 20" of E2 is the count with tests | 1 / 2 (grep, then group by function by eye) | 0.19 s / 0.02 s |
| 2 | methods on `*Runner` (E1: 838) | "Members (841)" from `node Runner -f internal/bot/runner.go` | Near: grep gives 838 in non-test files and 842 with tests; the tool is off by 1 from the larger and does not say which files it counted. Needed the `-f` narrowing: 10 types are named Runner | 1 / 1 | 0.21 s / 0.02 s |
| 3 | the 10 layer-violation edges | No answer. The tool has no layer or lane table. Raw ingredient only: `query <pkg path> -k import` listed all 89 files importing `internal/bot` (89 of 89 vs grep), so edges can be built from import nodes and then checked against `tools/lanes` | MISS for the question as asked (the edges come from `lanegraph.py`) | 1 (ingredients) / 1 | 0.16 s / 0.02 s |
| 4 | who reads knob `town.tripMaxPerHour` by its string key | Found `tripCapHeld` and `routineTrip` by matching doc comments (the word is in a comment), not by key. Missed the declaration `env/tuning_town.go:168` (string literal) and the second reader `tripcap.go:41`. Struct fields are mostly not indexed (65 field nodes in 98k) | MISS as expected: partial hit by comment luck. grep on the key finds the declaration and docs, grep on the field name `TripMaxPerHour` finds all 4 sites | 3 / 2 | 0.15 s / 0.02 s |
| 5 | interface: implementers of `Runner` in cmd/didlebundle and who calls `Start` through it | `implementations`: ExecRunner and fakeRunner (2 of 2, marked synthesized). `callers Start -f supervise.go`: `spawn` only | Correct on both; grep for `.Start(` returns 16 hits that need type reasoning to cut down to 1 | 2 / 3 | 0.16 s / 0.02 s |

Tool calls are CLI calls (`callers`, `node`, `query`, `implementations`); the MCP server was not driven (U). The agent-side saving is steps and reading, not seconds.

## Gaps

- String keys: knobs are strings; the tool cannot resolve them (Q4). Field reads are not edges.
- Interface dispatch: handled well through `implementations` and `callers` with `-f` (Q5), but only the direct interface edge was tested; embedded interfaces and func values were not (U).
- Test closures: calls inside closures in test files were missed (Q1), and tests are mixed into counts without a flag.
- Layers: no concept of lanes or allowed imports (Q3). `tools/lanes` stays the authority.
- Generated code, build-tag-excluded files and Dart-to-Go links: not tested (U).
- Multi-definition names (10 types called Runner) need `-f`; the plain name answers with a list.

## Cost against benefit

47 s and 2.8 GB peak once per checkout, 322 MB per index, and the index must be kept per worktree and re-synced (`codegraph sync` ran clean; its time was not measured, U). Lane leads work in 12 or more worktrees, so a shared index would be needed; not tried (U). The tool is MIT, runs offline after install and its telemetry can be turned off, but the stock installer has no checksum.

## Not tested

The MCP server and its token savings; the daemon; `affected` and `impact`; Dart and cross-language edges; sync time and incremental correctness; a shared index across worktrees; Windows; the agent loop with the tool in place (does a lead session actually ask fewer questions).

## If adopted (proposal only, nothing done)

Pinned npm install per lane host, telemetry off written into the install step, index outside the repo tree, lane leads (bot, api) only, never a CI step, tools/lanes keeps the layer checks.
