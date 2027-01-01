# G1 impact note: Paladin carry-forward from pin d07a200e9c, 2026-12-27

> status: verdict: stays valid; confirmation by lane-hero and lane-bot pending (J on code paths). Supersedes [g1-impact-paladin-2026-12-27.md](g1-impact-paladin-2026-12-27.md) (pin `cf5d8010d9`, verdict re-run) for the gate; that note's re-run is what produced this evidence.

Card g1pal2 (TASK-76054). The owner's principle: earlier evidence carries forward unless there are signs it may be cleared. Tags: V = measured (git, `go run ./cmd/effcfg`), J = reasoned. Read-only work; nothing was run on the game.

Evidence: 8 GREEN Earned Paladin Andariel kills of 10 seeds, 0 RED, seeds 129368 and 129369 stopped before any outcome and not judged (V: [g1-paladin-2026-12-27.md](g1-paladin-2026-12-27.md)). Row `level.fresh-andariel-b-recert`, seeds 129368 to 129377, pin `d07a200e9caccd29d2bb523a622718a85327d305`, row effective-config hash `0f60cad55c76`; arm dumps carry `6e9168a67c57` (the row plus the arm knob `bot.deathPauseResumeMin=30`) (V: same doc).

## Touched paths since the pin

Range `d07a200e9c..origin/main` (main at `d4875a4443` at drafting). Counts are V (`git log --no-merges`, `git diff --numstat`).

- 259 non-merge commits, 333 files, +13397/-1267 lines.
- Files per area (tests and docs included): backlog 127, docs 67, ui/test 43, tools 40, ui/lib 19, `cmd/didlebundle` 8, `internal/automation` 6, `cmd/d2bot` 4, release 3, `.github` 3, `data/seeds` 3, `cmd/d2scenario` 3, `internal/playcap` 1, `internal/bot` 1, `data/unlocks` 1, `data/playcap` 1, ui pubspec, GLOSSARY, CHANGELOG 1 each.
- Zero changed files under `internal/combat`, `internal/town`, `internal/resource`, `internal/mem`, `internal/input`, plandata, `internal/nav`, `internal/hero`, `internal/scenario` (V: numstat has no such path). The one `internal/bot` change is `questauto_test.go` (test only); the three `cmd/d2scenario` files are tests (`race_on`, `race_off`, `stall`).
- Non-test Go files changed: `internal/automation/{automation,gate,spend}.go` (spend.go is new, a purchases ledger), `cmd/d2bot/automation.go` (one line wiring `Gate.Buys`), `cmd/didlebundle/{uiapp,version,settings,update}.go` (launcher), plus data `data/unlocks/automations.json` (159/18), `data/playcap/playcap.json` (minutes 60 to 30, packaged app only; lab runs never park, S: its own note), seed checker files (V: numstat).

Named cards, all present in the range (V: `git log --grep`, all dated 2026-12-27):
- ladderkinds: 4 commits (row kinds, prices, tree layout keys, vault tidy as a buy row, ADR 0046); in range, first among the four (`0813ce4`), later than the pin.
- ladderspend: 3 commits (`Gate.Buy` with gold and Ether payers, purchases ledger, ADR 0046); in range, after ladderkinds (`ad01c76640`).
- andyquest: 2 commits (`auto_quests` now unlocks at the Andariel kill on Normal, ADR 0040, gates.json config_hash pin; `592411401d`); in range.
- playcap30: 6 commits (play cap default 60 to 30 minutes, data file); in range.

Subject families on non-doc paths (V, non-merge counts): ladderkinds 4, ladderspend 3, playcap30 6 (data and tests), andyquest 2, uiplaycap 7, playcapunlock 5 (unlock/cap logic and UI), questautoflake 3 (test wait), g1consist 5 and g1stale 4 (seed checker), stallreplayrace 3 (test clocks), winsign, rel0111fold, rel0111cut, uistamp (launcher and release). None names combat, town, resource, plan or a class; the automation cards sit in the packaged-app unlock layer (J).

## Effective-config diff of the Paladin row

Method (V): `go run ./cmd/effcfg --scenario level.fresh-andariel-b-recert --class Paladin` in a detached worktree at the pin and one at `origin/main`, one at a time, timeout 100 s; then `go run ./cmd/effcfg --app` in both. Both worktrees removed afterwards.

| section | pin `d07a200e9c` | main `d4875a4443` |
|---|---|---|
| Paladin row hash | `0f60cad55c76` | `0f60cad55c76` |
| plan `tables_hash` | `8cefe080d1c6` | `8cefe080d1c6` |
| app hash | `54e671621ef6` | `c2b1ba0fd83f` |

The two scenario dumps are byte-identical (V: `cmp` clean). Default-on value changes on the Paladin row: 0. New knobs: 0. Removed knobs: 0. The row hash equals the one `ARM.txt` names for the pin (V).

The app section differs, and only there (V: `diff` of the app dumps, about 16 lines): the automation catalogue reorders, `auto_quests` unlock text becomes "Kill Andariel to unlock quest auto-start" (was Baal on Normal) and vault tidy becomes "open ... for purchase" (a buy row). The knob values inside those entries (`quests.autoAll` 1, `quests.autoDayCap` 24, `quests.autoGapMin` 10, `merc.auto` 1, `merc.revivePursePct` 50, `resource.gearDecisions` 1) are unchanged (V). Those knobs are laid on a hero only after its unlock, and the Andariel unlock fires at the boss kill, which ends the measured run (`stopped_on` "boss_killed + 90 s", V: `results.json`); so they cannot act inside the measured window (J).

## Verdict

VERDICT: stays valid. Nothing in the range invalidates the 12-27 Paladin evidence: the Paladin row hash and plan tables hash are identical at the pin and at main, 0 default-on value changes (V), and no file under combat, town, resource, plandata, mem, input, hero or nav changed; the bot has one test-only change (V). The app hash moved only through the automation unlock catalogue and the purchases ledger, which are packaged-app layers that apply after the Andariel kill or not at all in a lab row (J on code paths: lane-hero and lane-bot to confirm; `internal/automation` and `cmd/d2bot/automation.go` need a lane-bot read that no automation knob is active before the kill in `D2BOT_RUN` rows).

## Caveat

The note says the code on the Andariel path did not move, not that the gate is met beyond the 8 of 10 in the source doc. Replacement seeds for the two stopped arms are not part of this reading.

## Confirmation

lane-hero and lane-bot have not yet confirmed the path-level read. Pending.
