# Engine under test (main) versus the 0.1.6 rc, 2026-12-10

Purpose: tonight's Andariel recert and the stand-in Linux soak run on main, while the stable 0.1.7 is the 0.1.6 rc contents (tag didle-v0.1.6, commit 1767faa24). This page says exactly what differs. Docs only; no game was run. Card rcdiff.

Basis (V, git, run in this worktree): `git diff 1767faa24..63b1c3c18` where 63b1c3c18 is origin/main when this page was written. The checkout `main-night` was at 6fb9d04fe when I looked, which is earlier than 63b1c3c18; whatever commit the night run actually uses, re-run the commands at the end and compare the file list with the table.

Excluded as the brief asked: docs, backlog, CHANGELOG, `*_test.go`, tools/. Note that tools/provingground scenarios, runner scripts and the heldout seed files changed too (tooling and selection data, not engine code; see the last table).

Tags: V = read from the diff or run here. U = inference I did not run. Verdicts are for (A) the Andariel kill run (clvl 1 to Andariel kill, Paladin and Sorceress, Normal) and (S) the soaks.

## Config hash and shipped-closure digest

| Measure | rc 1767faa24 | main 63b1c3c18 |
|---|---|---|
| `go run ./cmd/effcfg --app --check` (env clean, `env -i`) | not run (rc tree not rebuilt) | `effcfg: 12 features and 2 off items hold (config bfaf8094fdc6)` (V) |
| `go run ./cmd/effcfg --digest --short` | 96788aa88162 (V, main's tool run with `--repo` on a `git archive` of the rc) | 074b695315be (V) |
| `--digest-diff 1767faa24 origin/main` | | 41 shipped paths differ (V; the earlier figure 534d601f4d0d vs 96788aa88162 with 21 files was an older main) |

So the config hash is bfaf8094fdc6 (matches the expected value), but the shipped closure is NOT identical: 41 paths differ, all listed below. The config hash only covers knobs; it says nothing about code.

## Rows, Go and data under internal/, cmd/, data/, release/, .github/

Verdict key: CANNOT = cannot affect; COULD = could affect; AFFECTS = changes behaviour in that run.

| Path | Card | Behaviour change | A (Andariel run) | S (soaks) |
|---|---|---|---|---|
| internal/boss/act1.go | bossnotes57 | Comments only; Andariel Kite/Hazards/MinLevel values are the same tokens (V diff) | CANNOT | CANNOT |
| internal/boss/encounters.json | bossnotes57 | Two `stage.note` strings reworded (V word diff: Andariel pace 8 x 0.75 = 6 text); no number or field changed | CANNOT (note text, U that nothing parses it) | CANNOT |
| internal/boss/act2.go | radfix, durfix, summfix (decomp60/63/64 notes) | Comments and reformatted struct alignment on Radament, Summoner, Duriel; same values (V) | CANNOT | CANNOT |
| internal/boss/encounter.go, types.go | hcwire | `Hero.Hardcore`, `View.Hardcore`; a hardcore hero reads the row through `ForMode("hardcore")`; no-op when the row has no hardcore block | CANNOT for softcore; also no row carries a hardcore block (grep of internal/boss/*.json and classdata: none, V) | CANNOT, same reason |
| internal/combat/fighter.go | hcwire | `SetHardcore`/`Hardcore`, `safetyRule(profile)` replaces `profile.Safety` in `Safety()`; false returns the old rule unchanged | CANNOT in softcore (the new function returns `p.Safety` when the flag is false, V) | CANNOT softcore; hardcore soak COULD differ only once a row has a block (none today) |
| internal/bot/mode.go, loop.go, death.go, actgate.go (Hero args) | hcwire | `SetHardcore(mode==Hardcore)` on note-mode; `Hardcore` added to `boss.Hero` literals | CANNOT softcore | same |
| cmd/d2bot/adapters.go, boss.go, bossstage.go | hcwire | Adapter forwards `SetHardcore`; `View.Hardcore` filled; `StockFor` gets Hardcore | CANNOT softcore | same |
| internal/bot/actgate.go (AutoInput) | act34auto | `autoInput` now sets `Farming: r.goldFarmOn() \|\| r.boardFarming()` | CANNOT: consumed only by the `firstKill` hop branch (act3 only); the two functions are new calls on a hot path, U that they are cheap and side-effect free | CANNOT |
| internal/bot/questboard.go | act34auto | Board wiring for the hop (V diff small) | CANNOT | COULD only in a Mephisto farm soak (hop now automatic after first kill) |
| internal/questboard/auto.go | act34auto | `autoStart: firstKill` quests start without opt-in unless farming; gap check skipped for a hop (`autoGate(.., hop)`) | CANNOT: only act3.json carries `firstKill` (V grep), non-hop path unchanged | COULD in a soak that reaches Mephisto; affects only the Act 3 to 4 hop |
| internal/questboard/def.go, desk.go | act34auto | Validation accepts `firstKill` (unlock quests only); row Auto flag; `SetAuto` refuses it | CANNOT (board loads; validation widened only) | CANNOT |
| data/questboard/act3.json | act3portal, act34auto | Act 3 hop quest: `autoStart` never -> firstKill, blurb | CANNOT (Act 3 only) | COULD (Act 3 to 4 hop only) |
| internal/quest/act3.go, hops.go | act3portal | Tag/note text on the red portal handler | CANNOT | CANNOT |
| internal/task/act3.go | act3portal, act3town | Act 3 hop: "first kill done" read from quest word (QGuardian Cleared), walk back to Durance 3 when Mephisto is dead and hero in town | CANNOT (Act 3) | COULD (Act 3 to 4 hop only) |
| internal/quest/act2.go, state.go | radfix | Comments only | CANNOT | CANNOT |
| internal/quest/dialog.go | hopwords | Comment only: Go East gate note, no behaviour (the comment itself says talk.go forces it Done) | CANNOT | CANNOT |
| internal/saves/progress.go, cmd/d2bot/milestone.go | hopwords | Comments only about act1_done word 7 | CANNOT | CANNOT |
| internal/nav/pads.go | padfix | Arcane Sanctuary Teleport Pad hop: four pad classes (192, 304-306), twin by class and room, jump detection from the pad, `markLanded` | CANNOT: Arcane Sanctuary (Act 2), never reached by a clvl 1 to Andariel run (the hop code is only called when a walk needs a pad) | COULD in a soak that goes to the Summoner |
| internal/questboard/readiness.go, data/questboard/readiness.json | resistown | Board readiness reads the code resist gate (`leveler.ResistGate`) instead of its own `minResist` table (0 / 10 / 30) | CANNOT for Normal: `ResistGate` "Normal always passes" (V comment); the old Normal floor was 0 too | COULD in Nightmare/Hell soaks: floors now 20/25 post-penalty instead of 10/30 raw (V) |
| data/gates/owners.json | gateown | Registry of gate owners; read only by a pin test (no non-test importer, V grep) | CANNOT | CANNOT |
| cmd/d2bot/automation.go, d2dbackend.go, ladder.go; internal/bot/tuner.go | cfgorder | New `NewTunerAuto`/`AutoPost`: the automation layer runs after the post hooks and skips any key the player set (dashboard edit or saved tuning.json); `ladder.go` is a comment | COULD: knob precedence only. A fresh hero on a fresh account has no earned automation (needs Baal kills), so U that nothing is laid; if the ledger has account-scope points the layering order against the lab runner's saved tuning.json is the place to look | COULD, same place; the three-site merge test (`mergesites_test.go`) covers the equal-input case |
| internal/effcfg/effcfg.go | cfgorder2 | Row/env knobs applied after the config file in `Resolve`; `Warnings` cleared before the hash | CANNOT: only `cmd/effcfg` and `cmd/d2scenario` import it (V grep); not the bot. The hash value is bfaf8094fdc6 as expected | CANNOT |
| internal/effcfg/shipdigest.go, cmd/effcfg/main.go | shipdigest | New `--digest` and `--digest-diff`; report only | CANNOT | CANNOT |
| release/gates.json, .github/workflows/didle-release.yml | shipdigest, gateglobs, gatelaunch, winsoak | Release gate table and a gate step in the release workflow | CANNOT (release tooling) | CANNOT |
| cmd/d2bot/glancewire_reset.go | parkstuck | Stuck "Needs you" row is suppressed while the hero is parked by the play cap | CANNOT (dashboard row only) | COULD only in a play-cap parked soak (a row is no longer raised) |
| cmd/d2bot/playcapwire.go, internal/questboard/parkhint.go | parkhint | Park hint text from the next board quest | CANNOT (text) | CANNOT |
| cmd/d2bot/vaulttidy.go | placerwire | `wireTidy` now sets `Keeper.Placer`/`Footprint` for the player chain (displaced Equip piece, stowed charm land on a tab, not the shelf) | COULD: runs whenever the vault tab config loads, not behind the tidy knob (V); only matters if the run equips over an item or stows a charm via the keeper (U whether a clvl 1 to Andariel run does) | COULD (vault keeper in a long soak) |
| internal/vaultkeep/keep.go | placerwire | Comment only | CANNOT | CANNOT |
| internal/data/statdesc.go | stat35 | New descfunc 17/18 (by time of day stat) lines instead of "Unknown property" | CANNOT in effect: display text only, no non-test caller of `statLine` outside the file (V grep); only items with Sunlight/Dawn stats | CANNOT |
| internal/scenario/pgpage.go | pgnight | One generated-page text string | CANNOT | CANNOT |
| cmd/didlebundle/main.go | trayfix | Comment only | CANNOT | CANNOT |
| cmd/buildlint/main.go, internal/buildlint/* (4 files, allowlist.json) | buildlint, buildlint8 | New lint tool for plan tables; only `cmd/buildlint` imports it (V grep) | CANNOT | CANNOT |
| data/seeds/heldout.d/andyrecert.json, denarm.json | andyrecert, denarm | Registers seeds 6100-6119 and 13000-13007 and judge text; selection data for the runner | CANNOT (tonight's seed list, not engine) | CANNOT |

## Tooling that changed but is outside the engine

tools/provingground (andyrecert.py/.sh, levelfresh.json, questdrill.json, tiers.json, vaultplacer.json scenarios, nightly.sh, setup-banked.tsv), tools/updatedrill.sh, tools/winsoak*, tools/didle-gate-check.sh style gate scripts. They decide which rows run and how they are judged, not what the bot does. The scenario rows in particular are new for tonight; the exact files used are the owner's coordinator record, not this page. U that none of them alters bot behaviour beyond choosing scenarios and knobs.

## The claim the evidence can honestly make

Andariel recert and the stand-in soak on main commit 63b1c3c18 (or the commit the night run is on, after re-running the commands below) run the same effective config as the rc (hash bfaf8094fdc6) but not the same code: 41 shipped paths differ (digest rc 96788aa88162, main 074b695315be). For a Normal-difficulty, softcore Andariel kill run, every difference is a comment, a text string, tooling, Act 2/3 code that the run does not reach (Arcane Sanctuary pads, Act 3 hop), Nightmare/Hell-only resist readiness, or a hardcore overlay with no hardcore row. The evidence may say "differs from the rc only in files that cannot affect an Andariel kill, with the three exceptions listed next". It may not say the engine is byte-identical or that soak coverage after Act 1 is rc-equivalent.

## Could-affect rows the owner may want an extra look at

1. cfgorder (`cmd/d2bot/automation.go`, `internal/bot/tuner.go`): knob precedence between the automation layer, dashboard edits and the lab runner's saved tuning.json. This is the one change on the path of every run. Check the effective tuning of one run on each engine (`tuning.json` and the automation ledger state) rather than reason about it.
2. placerwire (`cmd/d2bot/vaulttidy.go`): the vault keeper now places displaced items on tabs for every run where the tab config loads. Soak-relevant (vault traffic), and possibly also on the Andariel run if it equips over gear.
3. act34auto, act3portal, act3town, padfix, resistown, parkstuck: change behaviour only after the Andariel kill (Act 3 to 4 hop, Arcane Sanctuary, Nightmare/Hell readiness, a parked hero's Needs-you row). For the soaks, say plainly that the soak ran main's code on those paths and the stable 0.1.7 ships the rc's.
4. Hardcore overlay (hcwire): inert today because no encounter or safety row has a hardcore block; recheck if any such row lands before the run.

## Re-run

```
git fetch origin; git diff --stat 1767faa24..<night commit> -- . ':!docs' ':!backlog' ':!CHANGELOG.md' ':!*_test.go' ':!tools'
env -i HOME=$HOME PATH=$PATH go run ./cmd/effcfg --app --check
go run ./cmd/effcfg --digest --short
go run ./cmd/effcfg --digest-diff 1767faa24 <night commit>
```
The rc digest has to be taken with main's tool: `git archive 1767faa24 | tar -x -C <dir>` then `--digest --short --repo <dir>` (the rc itself has no `--digest`).
