# G1 impact note: Sorceress carry-forward test, 2026-12-27

> status: verdict: stays valid; confirmation by lane-hero and lane-bot pending (J on code paths).

Card impactsorc (TASK-76037). The owner's principle (2026-12-27): earlier evidence carries forward unless there are signs it may be cleared. This note states the signs for the Sorceress. Tags: V = measured (git, `go run ./cmd/effcfg`), J = reasoned. Read-only work; nothing was run on the game.

## Evidence

- 8 GREEN Earned Sorceress Andariel kills of 10 seeds, plus 1 RED (129355) and 1 arm stopped and not judged (129349) (V: [g1-sorceress-2026-12-27.md](g1-sorceress-2026-12-27.md)).
- Row `level.fresh-andariel-sorc-b`, seeds 129348 to 129357, pin `d07a200e9caccd29d2bb523a622718a85327d305`.
- Row effective-config hash `0140026caf78`; the arm dumps carry `ae314ba347fb` (the row plus the arm knob `bot.deathPauseResumeMin=30`) (S: same doc).

## Touched paths since the pin

Range `d07a200e9c..origin/main` (main at `779448465b` at drafting). Counts are V (`git log --no-merges`, `git diff --numstat`).

- 206 non-merge commits, 244 files, +7868/-468 lines.
- Files per top directory (tests and docs included): backlog 116, docs 58, tools 38, ui 17, `cmd/didlebundle` 4, `.github` 3, `data` 3 (seed checker only), release 2, `internal/bot` 1 (a test file), root files 2.
- Non-test files outside docs and backlog: 2 Go files (`cmd/didlebundle/uiapp.go`, `version.go`, the launcher passing version stamps to the UI window), 3 `data/seeds` files (seed checker and held-out list), CI and backlog tooling, `release/*.json`, Dart UI files.
- Zero changed files under `internal/combat`, `internal/town`, `internal/resource`, `internal/mem`, `internal/input`, plandata, `internal/scenario`, `internal/nav`, `internal/hero` (V: numstat has no such path). The single `internal/bot` change is `questauto_test.go` (test only, 6/3 lines).

Commit subject families touching the listed paths (V, counts of non-merge commits): questautoflake 3 (a test wait fix), launchstamp 2 (launcher stamp), g1consist 5 and g1stale 4 (seed checker and docs), hbflake 2 (test clock). The remaining families (uiplaycap 7, winsign 5, rel0111fold 5, playcapunlock 5, leakimpl 4, ciscope 4, relevmodel, redclass, ghmac, ciwrap, citestsplit, cifast and others) touch only ui, tools, CI, release data, docs and backlog. No subject in the range names combat, town, resource, plan or a class (V: subject scan, 0 hits for combat, town, plandata, resource).

## Effective-config diff of the Sorceress row

Method (V): `go run ./cmd/effcfg --scenario level.fresh-andariel-sorc-b --class Sorceress` in a detached worktree at the pin and one at origin/main, one at a time; then `go run ./cmd/effcfg --app` in both. Worktrees removed afterwards.

| section | pin `d07a200e9c` | main `779448465b` |
|---|---|---|
| Sorceress row hash | `0140026caf78` | `0140026caf78` |
| plan `tables_hash` | `8cefe080d1c6` | `8cefe080d1c6` |
| app hash | `54e671621ef6` | `54e671621ef6` |

The two scenario dumps are byte-identical (V: `diff` empty). Default-on value changes: 0. New knobs: 0. Removed knobs: 0. Plan tables unchanged. The row hash equals the one the brief and `ARM.txt` name for the pin (V: matches `0140026caf78`), so the reading is on the same row configuration.

## Verdict

VERDICT: stays valid. No sign that the 12-27 Sorceress evidence is cleared: the Sorceress row hash, plan tables hash and app hash are identical at the pin and at main (V), and no file under the combat, town, bot, resource, plandata, mem or input paths changed except one bot test file (V). The changes since the pin are tooling, CI, UI, release data, the launcher and docs, none of which sit on the Andariel path of a headless row run (J on code paths: lane-hero/lane-bot to confirm the path-level read; the launcher `cmd/didlebundle` is not part of the bot's play loop, J).

Evidence: 8 GREEN Earned Sorceress Andariel kills, row `level.fresh-andariel-sorc-b`, pin `d07a200e9c`, effcfg hash `0140026caf78` unchanged on main (arm dumps `ae314ba347fb` with `bot.deathPauseResumeMin=30`).

## Caveat

The carried evidence is 8 of 10 with one RED and one unjudged arm; this note says only that the code did not move, not that the gate is met. Deaths per arm were high (17 to 44) in the source doc; that stays a finding of that doc.

## Confirmation

lane-hero and lane-bot have not yet confirmed the path-level read. Pending.
