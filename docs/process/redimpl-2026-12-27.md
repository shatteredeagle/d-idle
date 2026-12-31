# Class-scoped red hold in the merge queue (TASK-76027)

> status: implemented in the ops repo on branch `agent/redimpl-ops`, NOT deployed (2026-12-27). Owner chose option B of `red-class-hold-proposal-2026-12-27.md`. Tags: V = read in the code or run in the tests, U = unverified live. Line numbers are of the ops repo branch `agent/redimpl-ops` (`tools/mergeq.py`).

## Behaviour
- V: `MERGEQ_RED_CLASS` (:1494, default on; `=0` is today's hold-everything, byte for byte: every new branch starts with `if not RED_CLASS`).
- V: when main is red, `red_jobs_of(head)` (:1526) reads the failed JOBS of that head's judged runs (`gh run view <databaseId> --json jobs`, one call per failed run, cached per head in the queue home `red-jobs.json` so a restart keeps it) with the failed step names.
- V: `red_class_of` (:1556) says `go` only when every failed job is one of `test, test-go, test-vet, test-scripts, crossbuild, test-windows`. Anything else is `all`: `checks`, `hygiene`, `leakcheck`, `ui`, `area-tests`, any unknown name, a red with no readable job (API error, run missing from the last 20, `startup_failure`), the nightly red.
- V: `red_class_pass` (:1599): only an item whose diff is `docs-only` (`merge_classify`, the same test `merge.sh` uses, `docs_only` :1223) may pass, and only when EVERY red head in `red_hold` plus the tip is `go`. ui-only, Go, shell, workflow and mixed items stay held (ui is `other` or `code`; wirecheck runs in `checks` anyway, so a golden break is an `all` red).
- V: the main loop (just before the FIXRED line, :2593) logs `RED-CLASS #id ... passes the Go-class red`, writes the event `red-class-pass` (`id, branch, heads, jobs`) and treats the item as merging on green with `nowait` off (its own CI verdict is awaited). No `over_red` is recorded and FIXRED / the owner token are untouched.
- V: tests `tools/tests/test_mergeq_redclass.py` (15): docs passes a `test` red and a crossbuild plus test-windows red; Go, ui and shell items held; `checks` red and `checks` plus `test` hold docs; hygiene step inside `test` holds; `test` with no step info holds; unknown job holds; unreadable jobs hold; switch off holds; boundary table; `_covers` cases.

## Why a docs green cannot clear a Go red (`_fixed_by`)
- V: the old rule cleared a red when any later green head contained it (:1609, plus the green-tip shortcut in `red_hold`, :1970 and :1977). A docs head merged on a Go red is green because its `test` job SKIPS the heavy steps, so it would clear the Go red.
- V: `_covers(g, h)` (:1586) is now part of both rules: for a red whose failed jobs are known, the clearing head must have those jobs concluded `success` (a skipped job is not success). Unreadable green data leaves the red standing. An unknown red keeps the old rule (it held everything anyway). Unit test `test_docs_green_does_not_clear_a_go_red`.

## Risks
- Hygiene used to run inside `test` (proposal section 5, scenario 1). V on current main: hygiene, leakcheck, gofmt and wirecheck run in `checks`; `test` runs Gate (`check.sh --go-only`), Tests and Scripts. Kept safe both ways: a `test` red passes only with a known failed step, and any step matching `hygiene|leakcheck|wirecheck|checkout|set up|setup-go` makes it `all`.
- The `cifast` / `citestsplit` cards may rename or split jobs. A new name not in `GO_RED_JOBS` is unknown and holds all (fail closed); extend the set when those jobs land. U: the real job and step names of those cards.
- U: not run against real GitHub data; the tests use a fake `gh`. Verify with the grep below after the first real red.
- A docs head that passes a Go red keeps the Go red standing for Go, ui and shell items until a head that ran `test` goes green.
- Run-level failures with no failed job and the 20-run window limit mean some reds stay held; that is intended.

## Interplay with the other ops branch
- V: `git merge-tree --write-tree agent/redimpl-ops agent/pfbudget-ops` exits 0 (no conflict). The hunks here are in `ci_state` neighbours only (new block before `_fixed_by`, two lines in `red_hold`, a block in the main loop); none in `run_merge`'s preflight-hold code.

## Deploy (not done; the owner or coordinator runs it)
```
OPS=~/code/d2lod-ops            # the primary ops checkout, stays on master
git -C $OPS diff master..agent/redimpl-ops --stat
(cd $OPS/tools/tests && python3 -m unittest test_mergeq_redclass test_mergeq test_procq)
git -C $OPS merge --ff-only agent/redimpl-ops      # after agent/pfbudget-ops if both go: merge that first, then rebase this one
$OPS/tools/mergeq.sh status                        # must be idle
$OPS/tools/mergeq.sh daemon stop
$OPS/tools/mergeq.sh daemon start
```
## Rollback
- Fast, no code change: set `MERGEQ_RED_CLASS=0` in the worker's environment and restart the daemon (`daemon stop`, then `daemon start`); behaviour is today's.
- Full: `git -C $OPS revert <the merge commit>` (or `reset --hard` to the previous master tip if nothing else merged), then restart as above.

## Verification after deploy
```
grep red-class-pass ~/.cache/d2-mergeq/events.jsonl | tail     # id, branch, heads, jobs=["test"]
grep 'RED-CLASS' <the worker log>                              # one line per pass
python3 -c "import json;print(json.load(open('$HOME/.cache/d2-mergeq/red-jobs.json')))"   # failed jobs and steps per red head
```
Expect: no `red-class-pass` for a non-docs item, and the red head recorded `red (fixed by <sha>)` only after a head on which `test` ran.
