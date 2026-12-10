# Held Group 1 branches: integration check (2026-12-10)

> status: one-off check, offline. Scratch merge only; nothing here was queued. Tags: V = verified by running it.

Branches (tips at check time): w-hop c07df787e, w-act3 f5b155fcd, w-act4 60352fa3c, w-act5 a519a5f01, w-seals a3e4f8f7c,
w-stairs 64a854fc8 (1 commit, so included), drillrows f0477e891. All are off origin/main.

## 1. Pairwise textual conflicts (V: `git merge-tree --write-tree` for all 21 pairs)

Exactly one pair conflicts: **w-hop x w-act4** in `internal/saves/saves_test.go` (both append a new test function at the
same spot: `TestQuestStridePerDifficulty` vs `TestAct4QuestWordsFollowGameExe`). Every other pair is clean, including
w-act5 x w-seals (both edit `internal/boss/sim_test.go`, different hunks) and w-act3 x w-act4 (both edit `cmd/d2bot/objects.go`).

## 2. Combined merge in order w-hop, w-act3, w-act4, w-act5, w-seals, w-stairs, drillrows (V, scratch branch, deleted)

- Conflict 1, `internal/saves/saves_test.go` (w-act4 step): keep both functions; resolution is the two blocks separated by
  the closing `}` of the first. gofmt clean.
- Semantic overlap, no textual conflict: **w-act3 adds a "Durance stairs" object click** that
  `TestHandlerObjectsAreKnownToTheAdapter` (`internal/bot/campsim_objects_test.go`) does not classify; the test fails
  ("object clicks the adapter test does not classify: Durance stairs"). w-act4 edits the same list of plain objects
  (adds "Harrogath portal"). Fix, one word: add "Durance stairs" to that list. It belongs in w-act3 (U: w-act3 alone does
  not touch the test, so it should fail on its own branch; not run separately).
- w-act4 vs w-hop (hop tables, dialog): w-hop edits `internal/quest/dialog.go`, `internal/talk`, `cmd/d2bot/task.go`;
  w-act4 edits `internal/quest/hops.go`, `internal/saves/progress.go`, `internal/task/act4.go`. No shared file other than the test above.
- w-act5 / w-stairs (boss, nav): w-act5 touches `boss/act5.go`, `waves.go`; w-stairs touches `boss/act45.go`, `summit.go`.
  No shared file, merged clean, tests pass.
- drillrows only touches `tools/provingground/*` and merged clean.

## 3. Checks on the merged result (nice 19, -p 1)

- `go vet` of internal/talk quest task boss nav saves bot, cmd/d2bot, internal/scenario, cmd/d2scenario: clean (V).
- `go test -short -count=1 -p 1` of the same: all ok except internal/bot, whose only failure was the Durance stairs
  classification above; with the one-word fix `TestHandlerObjects*` passes (V). The full internal/bot package was not
  re-run after the fix (about 3.5 minutes); the other failure-free runs were the first pass.
- `go run ./cmd/effcfg --app --check` (env clean): config `bfaf8094fdc6` (V).
- `tools/preflight-local.sh`: everything ok except `cardstate` ("no card carries branch: agent/integ-held"), expected for the scratch branch (V).

## 4. Recommended queue order

1. w-hop (touches saves_test.go first).
2. w-act4 (rebase onto main after w-hop: resolve the saves_test.go conflict by keeping both tests).
3. w-act3 (rebase after w-act4 is optional; textually clean; add "Durance stairs" to `plain` in `campsim_objects_test.go`
   BEFORE queuing, or its mergeq preflight tests fail; if it goes before w-act4, w-act4 then needs a one-line rebase on that list).
4. w-act5, w-seals, w-stairs, drillrows: independent, any order, no rebase needed (w-act5/w-seals share sim_test.go in
   different hunks; merged clean).

Only w-act4 (after w-hop) needs a manual rebase; w-act3 needs the one-word test fix.
