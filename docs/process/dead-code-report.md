# Dead-code report (advisory)

> status: advisory since card deadcodeci (TASK-76408). Neither script gates anything until the owner flips them. Evidence for the choice: `docs/probes/dt-deadcode-experiment.md` (card deadcodeexp). Pins and vetting: `docs/process/dependencies.md`.

Two scripts in `tools/ci/`, both run a pinned tool through `go run` (go.mod and go.sum are not touched), both always exit 0.

## deadcode.sh
Runs `deadcode -test ./...` (x/tools v0.54.0, `GOTELEMETRY=off`). The tool lists functions and methods that no main and no test can reach, by rapid type analysis. The script strips line and column (`path: func`, methods as `Type.Method`), sorts, and compares with `tools/ci/deadcode-allow.txt`:

- `NEW  path: func`: reported now, not in the allow-list. Vet it (three lenses: callers, data/reflection/JSON uses, owner or contract reason) and either delete it or allow it.
- `GONE path: func`: in the allow-list, no longer reported (deleted or now used). Delete the line.
- Clean means `0 NEW, 0 GONE`. A tool failure prints `tool failed` and the first error lines, still exit 0.

What it cannot see (fields, constants, branches, data rows, knobs) stays with the manual vet. It is conservative about interface methods, so an implementation nothing calls may be missed; a function reached only through JSON or reflection would be flagged.

### The allow-list
`tools/ci/deadcode-allow.txt`: one `path: func` per line, no line numbers, `#` comments. To accept a finding add the line with a reason: `internal/x/y.go: Store.ClearBuild  # interface member, kept for the save format`. Reasons that are valid: interface implementation, dark-launch row, documented for a later source, owner decision. Pure "nobody calls it" is a deletion, not an allow. Seeded 2027-01-05 with the 103 functions then reported minus the 61 that branch agent/deadfn1 deletes (42 left); until that branch merges, the report shows those 61 as NEW.

## staticcheck.sh
Runs `staticcheck -checks 'SA*,U1000' ./internal/... ./cmd/...` (honnef.co/go/tools v0.8.2) and prints the findings with a count. U1000 is unused unexported code including fields and constants (which deadcode cannot see); SA* are correctness checks (SA4006 value never used, SA4000 identical operands, ...). Known noise: SA4000 on calls with side effects in tests. Run from the repo root; the tool's own exit 1 on findings is swallowed. `-tests=false` is not set: a U1000 that only tests use shows as used.

## Cost (measured 2027-01-05 on the worker host, nice 19, load about 7 to 9, whole repo, scratch GOCACHE and GOMODCACHE)
| Run | Wall | Peak RSS | Output |
|---|---|---|---|
| deadcode `-test ./...`, cold (tool download and build included) | 16 s | 3.6 GB | 103 lines |
| deadcode, warm | 6 s | 3.4 GB | same |
| staticcheck `./internal/... ./cmd/...`, cold | 39 s | 2.0 GB | 146 findings (98 U1000, 28 SA4006, 12 SA4000, 3 SA1012, 4 other SA) |
| staticcheck, warm | 1.2 s | 0.1 GB | same |

The scratch cache held about 1.1 GB afterwards. A CI job needs the Go proxy and about 4 GB RAM for deadcode; do not run both at once on a small box.

## Flipping to a gate (owner decision)
Not done. Before it: merge deadfn1, review the allow-list reasons, triage the 146 staticcheck findings into fixes or an ignore list, then make the scripts exit 1 on NEW (deadcode) or on any finding (staticcheck) and wire them into `tools/ci/check.sh`.
