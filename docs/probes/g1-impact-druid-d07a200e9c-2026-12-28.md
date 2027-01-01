# G1 impact note: Druid carry-forward from pin d07a200e9c, 2026-12-28

> status: verdict: stays valid; confirmation by lane-hero and lane-bot pending (J on code paths). Modelled on [g1-impact-assassin-d07a200e9c-2026-12-28.md](g1-impact-assassin-d07a200e9c-2026-12-28.md).

Card g1dru (TASK-76064). The owner's principle: earlier evidence carries forward unless there are signs it may be cleared. Tags: V = measured (git, `go run ./cmd/effcfg`), J = reasoned. Read-only work; nothing was run on the game.

Evidence: 9 GREEN Earned Druid Andariel kills of the 10 judged arms, 1 RED (129402, invariant potion-not-drunk, Andariel was killed but the run is not counted), seeds 129398 to 129407, row `level.fresh-andariel-dru-b`, pin `d07a200e9caccd29d2bb523a622718a85327d305`, row effective-config hash `15d340ec0a39`; arm dumps carry `c0a6a666a0b5` (the row plus the arm knob `bot.deathPauseResumeMin=30`), writes after start 0 on every arm (V: [g1-druid-2026-12-28.md](g1-druid-2026-12-28.md)).

## Touched paths since the pin

Range `d07a200e9c..origin/main` (main at `ac468f8024` at drafting). Counts are V (`git log --no-merges`, `git diff --numstat`).

- 314 non-merge commits, 410 files, +16076/-1366 lines.
- Files per area (tests and docs included): backlog 144, docs 78, ui 76, tools 41, `internal/watch` 13, `data` 13, `cmd/d2bot` 10, `cmd/didlebundle` 8, `internal/automation` 6, release 3, `internal/unlock` 3, `.github` 3, `cmd/d2scenario` 3, `internal/savingspot` 2, `internal/quest` 2, `internal/playcap` 2, `internal/bot` 1, GLOSSARY and CHANGELOG 1 each.
- Zero changed files under `internal/combat`, `internal/town`, `internal/resource`, `internal/mem`, `internal/input`, plandata, `internal/nav`, `internal/hero`, `internal/scenario`, `internal/combat/classdata` (V: numstat has no such path; checked per path). The one `internal/bot` change is `questauto_test.go` (test only); the three `cmd/d2scenario` files are tests (`race_on`, `race_off`, `stall`).
- Non-test Go files changed (V: numstat): `internal/automation/{automation,gate,spend}.go` (spend.go new, a purchases ledger), `internal/savingspot/savingspot.go` (new, the savings pot of ADR 0046), `internal/playcap/playcap.go`, `internal/unlock/{engine,ladder}.go`, `internal/watch/{unlock,funwire}.go`, `internal/quest/baaldone.go` (three more boss kill-word names), `cmd/d2bot/{automation,automationpay,playcapwire,d2dbackend,funwire}.go` (buy payer wiring, `newPlayCap` gets the gate), `cmd/didlebundle/{uiapp,version,settings,update}.go` (launcher), `data/savingspot/data.go`. Data files: `data/unlocks/{automations,ladder}.json`, `data/playcap/playcap.json` (minutes 60 to 30, packaged app only), `data/savingspot/savingspot.json`, `data/seeds/{check.py,test_check.py,heldout.json}` (seed checker), `release/{gates,features,release}.json`, `internal/watch/testdata/senses-ladder-step*.json`.
- Compared with the Assassin note, the range holds new commits from the cards ammoextend, amapace, amasupply (Amazon notes and a dark-row review date) and `data/darklaunch/{combat.buffByLevel,combat.darkMarks,combat.noPotionHomePct,town.ammoFirst,town.classSupply}.json`. Those five rows change only bookkeeping: `review_by` 2026-12-28 becomes `review_after` 2027-01-11 plus a note (V: `git diff` of `town.ammoFirst.json`; the other four are 3 added and 2 removed lines each, same shape, not read one by one, U). The knobs stay dark (default 0), and the Druid row dump is byte-identical (below), so no Druid behaviour moves (V for the dump).

Named cards, all present in the range (V: `git log --grep`, all dated 2026-12-27):
- ladderkinds: 4 commits (row kinds, prices, tree layout keys, vault tidy as a buy row, ADR 0046); in range, first among the four (`0813ce42bc`), later than the pin.
- ladderspend: 3 commits (`Gate.Buy` with gold and Ether payers, purchases ledger, ADR 0046); in range, after ladderkinds (`fe71ed2966`).
- andyquest: 2 commits (`auto_quests` unlocks at the Andariel kill on Normal, ADR 0040, gates.json config_hash pin; `592411401d`); in range.
- playcap30: 6 commits (play cap default 60 to 30 minutes, data file); in range (`e5b9e78042`).

Subject families on non-doc paths (V, non-merge counts): uiplaycap 7, playcap30 6, playcapunlock 5, ladderpayer 5, ladderpartb 4, ladderkinds 4, savingspot 4, ladderspend 3, ladderprices 3, ladderplaycap 3, killwords 3, andyquest 2 (unlock, cap, savings and buy-payer logic of the packaged app); g1consist 5, g1stale 5, g1sorc 4, g1ass 4, g1pal2 3, g1ass2 3 (seed checker and probe docs); questautoflake 3, stallreplayrace 3 (test waits and clocks); winsign, rel0111fold, rel0111cut, uistamp, uipubver, uigoldmac2, uigoldfix (launcher, release, UI); cifast, ciscope, citestsplit, ciwrap, leakimpl, leakinc (CI and tooling); barbsafety 3, amapace, amasupply (cards and docs). None of the subject names is combat, town, resource, plan or a Druid change; the ladder, savings and payer cards sit in the packaged-app unlock and spend layer (J).

## Effective-config diff of the Druid row

Method (V): `go run ./cmd/effcfg --scenario level.fresh-andariel-dru-b --class Druid` in a detached worktree at the pin and one at `origin/main`, one at a time, timeout 100 s; then `go run ./cmd/effcfg --app` in both. Both worktrees removed afterwards.

| section | pin `d07a200e9c` | main `ac468f8024` |
|---|---|---|
| Druid row hash | `15d340ec0a39` | `15d340ec0a39` |
| plan `tables_hash` | `8cefe080d1c6` | `8cefe080d1c6` |
| app hash | `54e671621ef6` | `c2b1ba0fd83f` |

The two scenario dumps are byte-identical (V: `cmp` clean). Default-on value changes on the Druid row: 0. New knobs: 0. Removed knobs: 0. Both dumps hold 561 knobs. The arm hash `c0a6a666a0b5` differs from the row hash only by `bot.deathPauseResumeMin` 30 (V: key-by-key compare, see the probe doc).

The app section differs, and only there (V: `diff` of the app dumps): the automation catalogue reorders (`auto_equip` moves behind `auto_merc`), `auto_quests` unlock text becomes "Kill Andariel to unlock quest auto-start" (was Baal on Normal) and vault tidy becomes "Kill Andariel to open vault tidy for purchase" (a buy row). The knob values inside those entries (`quests.autoAll` 1, `quests.autoDayCap` 24, `quests.autoGapMin` 10, `merc.auto` 1, `merc.revivePursePct` 50, `resource.gearDecisions` 1) are unchanged (V, as in the Assassin note; the same app dumps). Those knobs are laid on a hero only after its unlock, and the Andariel unlock fires at the boss kill, which ends the measured run (`stopped_on` "boss_killed + 90 s", V: `results.json`); so they cannot act inside the measured window (J).

## Verdict

VERDICT: stays valid. Nothing in the range invalidates the Druid evidence: the Druid row hash and plan tables hash are identical at the pin and at main, 0 default-on value changes (V), and no file under combat, town, resource, plandata, mem, input, hero or nav changed; the bot has one test-only change (V). The app hash moved only through the automation unlock catalogue and the purchases ledger, which are packaged-app layers that apply after the Andariel kill or not at all in a lab row (J on code paths: lane-hero and lane-bot to confirm; `internal/automation`, `internal/playcap`, `internal/unlock`, `internal/savingspot` and `cmd/d2bot/{automationpay,playcapwire,d2dbackend}.go` need a lane-bot read that no automation, cap or buy knob acts before the kill in `D2BOT_RUN` rows).

## Caveat

The note says the code on the Andariel path did not move, not that the gate is met beyond the reading in the source doc. The one RED arm (129402) is a potion-drink invariant on the bot side at the pin; nothing in this range touches potion logic (V: no `internal/bot`, `internal/resource` or `internal/combat` file changed besides the one test), so that finding is neither fixed nor worsened by the range.

## Confirmation

lane-hero and lane-bot have not yet confirmed the path-level read. Pending.
