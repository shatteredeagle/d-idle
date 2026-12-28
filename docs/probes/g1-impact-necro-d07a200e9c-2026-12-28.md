# G1 impact note: Necromancer carry-forward from pin d07a200e9c, 2026-12-28

> status: verdict: stays valid; confirmation by lane-hero and lane-bot pending (J on code paths). Modelled on [g1-impact-druid-d07a200e9c-2026-12-28.md](g1-impact-druid-d07a200e9c-2026-12-28.md).

Card g1necro (TASK-76078). The owner's principle: earlier evidence carries forward unless there are signs it may be cleared. Tags: V = measured (git, `go run ./cmd/effcfg`), J = reasoned. Read-only work; nothing was run on the game.

Evidence: 8 GREEN Earned Necromancer Andariel kills of 8 judged arms, 0 RED, seeds 129408 to 129415 (two more arms, 129416 and 129417, pending at drafting), row `level.fresh-andariel-necro-b` (build `sololeveling_necromancer_start`), pin `d07a200e9caccd29d2bb523a622718a85327d305`, row effective-config hash `2a03d1f7653c`; arm dumps carry `d9b54f41dfe4` (the row plus the arm knob `bot.deathPauseResumeMin=30`), writes after start 0 on every arm (V: [g1-necro-2026-12-28.md](g1-necro-2026-12-28.md)).

## Touched paths since the pin

Range `d07a200e9c..origin/main` (main at `c08f41aef7` at drafting). Counts are V (`git log --no-merges`, `git diff --numstat`).

- 341 non-merge commits, 446 files, +17644/-1422 lines.
- Files per area (tests and docs included): backlog 154, docs 86, ui 76, tools 41, `data` 26, `internal/watch` 18, `cmd/d2bot` 10, `cmd/didlebundle` 8, `internal/automation` 6, release 3, `internal/unlock` 3, `.github` 3, `cmd/d2scenario` 3, `internal/savingspot` 2, `internal/quest` 2, `internal/playcap` 2, `internal/bot` 1, GLOSSARY and CHANGELOG 1 each.
- Zero changed files under `internal/combat`, `internal/town`, `internal/resource`, `internal/mem`, `internal/input`, plandata, `internal/nav`, `internal/hero`, `internal/scenario` (V: numstat has no such path). The one `internal/bot` change is `questauto_test.go` (test only, +6/-3); the three `cmd/d2scenario` files are tests.
- Non-test Go files changed (V: numstat): `internal/automation/{automation,gate,spend}.go` (spend.go new), `internal/savingspot/savingspot.go` (new), `internal/playcap/playcap.go`, `internal/unlock/{engine,ladder}.go`, `internal/watch/{unlock,funwire,serve,unlocktreeapi}.go` (unlocktreeapi.go new), `internal/quest/baaldone.go`, `cmd/d2bot/{automation,automationpay,playcapwire,d2dbackend,funwire}.go`, `cmd/didlebundle/{uiapp,version,settings,update}.go`, `data/savingspot/data.go`, `tools/uishots/fixtures_actions.go`. Same set as the Druid note plus the watch server and unlock tree API files.
- Most frequent subject families (V: `git log --no-merges` first word): uiplaycap 7, playcap30 6, playcapunlock 5, ladderpayer 5, gates 5, g1dru 5, g1consist 5, unlocktreeapi 4, savingspot 4, uigoldmac2 4, rel0111cut 4, leakimpl 4, plus winsign and rel0111fold (5 each). None is combat, town, resource, plan or a Necromancer change; the ladder, savings, play-cap and tree-API cards sit in the packaged-app unlock and spend layer (J).

## Effective-config diff of the Necromancer row

Method (V): `go run ./cmd/effcfg --scenario level.fresh-andariel-necro-b --class Necromancer` in a detached worktree at the pin and one at `origin/main`; then `go run ./cmd/effcfg --app` in both. Both worktrees removed afterwards.

| section | pin `d07a200e9c` | main `c08f41aef7` |
|---|---|---|
| Necromancer row hash | `2a03d1f7653c` | `2a03d1f7653c` |
| plan `tables_hash` | `8cefe080d1c6` | `8cefe080d1c6` |
| app hash | `54e671621ef6` | `c2b1ba0fd83f` |

The two scenario dumps are byte-identical (V: `cmp` clean, 46082 bytes each). Default-on value changes on the Necromancer row: 0. New knobs: 0. Removed knobs: 0. Both dumps hold 561 knobs. The arm hash `d9b54f41dfe4` differs from the row hash only by `bot.deathPauseResumeMin` 30 (V: key-by-key compare, see the probe doc). The app dump differs between pin and main (hash only compared, `cmp` differs at one point, not diffed line by line here, U); the Druid note records the same two app hashes and attributes the change to the automation unlock catalogue text, which acts after the Andariel kill (that attribution is carried over, not re-derived for this class, J).

## Verdict

VERDICT: stays valid. Nothing in the range invalidates the Necromancer evidence: the row hash and plan tables hash are identical at the pin and at main, 0 default-on value changes (V), and no file under combat, town, resource, plandata, mem, input, hero or nav changed; the bot has one test-only change (V). The app hash moved through packaged-app layers (unlock catalogue, purchases ledger, play cap, tree API) that apply after the Andariel kill or not at all in a lab row (J on code paths: lane-hero and lane-bot to confirm).

## Caveat

The note says the code on the Andariel path did not move, not that the gate is met beyond the reading in the source doc. Two arms were pending at drafting and the potion and invariant findings of the logs were not read (U). The Necromancer arms show 5 to 19 deaths before the kill; the range does not touch the code that decides that.

## Confirmation

lane-hero and lane-bot have not yet confirmed the path-level read. Pending.
