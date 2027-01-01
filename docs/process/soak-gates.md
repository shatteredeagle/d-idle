# Soak gates: what must be green before an 8 h soak starts

> status: current (card soaktrip, 2026-12-09). Source: `docs/research/setup-failures-fable-review-2026-12-09.md` (root causes C2 "the expensive run is the first test of its own setup" and C3 "verdicts fail open", recommendation 2). Tags: V = read in a named file or log today, S = from another doc, U = unverified.

> Note 2027-01-02 (owner, Orrery pilot, docs/decisions.md): until the Orrery cutover `labrun` is the fallback; the destination is `lab submit`. The `labrun` and `tools/labmac.sh` commands below are the labrun-era form.

An 8 h soak is an endurance test. It must never be the first test of the configuration it runs: the three bundle soaks of 12-08/09 (16 soak-hours) and the three of 12-03 ran a hero that could not progress (no plan locked, gear and quests player-gated) and the harness could not say so. The order below puts a check of minutes before a check of hours before the soak.

## The order

1. **effcfg first.** The resolved-config dump (`didle --dry-run --json`, `d2bot --effective-config`, card effcfg) asserts the release preset, engine flags and plan source against `release/features.json` in seconds. Until it lands, the soak harness carries its own short table of required engine flags (`TRIP_FLAGS` in `tools/macsoak.sh`, S: a flag implies its capability in the fork build: `--vault-pay` is `vault.paygold`, `--read-combat` is `read.combat-events`, `--item-verbs` the item verbs; keep it equal to `D2DArgs` in `cmd/didlebundle/plan.go`). When effcfg merges, replace that table with its list.
2. **The accelerated app-preset row.** Scenario `app.preset-fresh-andariel` (`tools/provingground/scenarios/apppreset.json`, seeds 5300 to 5303 in `data/seeds/heldout.d/soaktrip.json`): a fresh Paladin and a fresh Sorceress on the app's own knob preset, default plan, no board taps, no setup write (label Earned), lockstep, expected to kill Andariel. V (review, driver.log of ten runs): a fresh Paladin reaches Andariel in 19 to 41 wall minutes on the lab host; the row's wall budget is 75 minutes. Its `trigger.knobs` equal `dIdleTuning` in `cmd/d2bot/ladder.go`; `TestAppPresetRowKnobsEqualDIdleTuning` fails when they drift. Run it on the lab host (the coordinator starts it):
   ```
   tools/labmac.sh run --host m4 --ttl 5400 run -id app.preset-fresh-andariel -class Paladin -seed 5300 -parallel 1
   tools/labmac.sh run --host m4 --ttl 5400 run -id app.preset-fresh-andariel -class Sorceress -seed 5301 -parallel 1
   ```
   (the same `labmac.sh run ... run -id ROW -class C -seed S` shape as `tools/provingground/levelfresh.sh`; add seeds 5302, 5303 for a 4-seed read.) GREEN = `boss_killed Andariel`, `writes after start: 0`. What the row does NOT prove: the vault knobs; the vault knobs are inert in the lab (measured runs force the vault knobs off, `--vault-pay` is refused under lockstep). `items.ladderRunewords` defaults to 1 and `cmd/d2bot/d2dbackend.go:197` passes `--ladder-runewords` from it, so the row runs with ladder runewords ON unless its knobs say 0 (check the row; the older grep of `tools/provingground` found no flag there; owner 2027-01-01: ladder runewords are ON everywhere, so this is a gap to close, not a policy), and U: whether the quest board starts chunks by itself in a scenario run without `--ladder`; if no quest has started by game minute 30 of the first run the row needs the board harness first.
3. **The soak, with tripwires.** `tools/macsoak.sh` (the Mac and the Linux soak; the Windows script in the ops repo should copy the table) evaluates progression checkpoints in the sampler and aborts the soak at the first miss: `didle stop`, logs copied, `verdict.txt` written with an `ABORTED by tripwire` line, exit 3. A missing input is a FAIL, never UNKNOWN. `--verdict-only DIR` re-judges a folder with the same checkpoints (criterion `8-tripwires`).

| Checkpoint | Elapsed | Must hold (all read from `samples.log`) |
|---|---|---|
| m10 | 10 min | plan source `default` or `chosen`; at least 1 `auto-alloc` line (a point was spent); `D2BOT_RUN` not set in the harness env; hero level above 1 and kills at least 30; every flag of `TRIP_FLAGS` on the engine command line |
| h1 | 1 h | clvl at least 4; defence above 6 (the starter value, so something was equipped) |
| merc | any sample | owed only after Blood Raven: once the sampler has seen the kill (`br=`: bot log `blood raven: attempt N/M end(killed)` or `merc: claiming the free rogue`), a merc field still `none` or missing `TRIP_MERC_GRACE_S` (1800 s) later fails. Before Blood Raven a merc of `none` is healthy |
| h4 | 4 h | clvl at least 10 (record-only on the stand-in soak); Cold Plains (area 3) or beyond reached |
| h6 | 6 h | Blood Raven dead (`br=` set; `TRIP_BR_S` 21600), else the run made no progress |
| h8 | 8 h | clvl at least 14 (the 12-08 soak stalled at 13) |

Thresholds are one table at the top of `tools/macsoak.sh` (`TRIP_*`, environment overrides). Derivation (V: `docs/probes/linux-soak-0.1.6-2026-12-09.md` minute lines and the 12-09 soak `samples.log`): the stalled run was clvl 5 at minute 46, 6 at 77, 10 at 235 and 13 at 414; the 12-09 default-plan run was clvl 4 at 25, 5 at 50, 6 at 80; kills at minute 10 were 77 to 85. The floors sit one level or more below both runs, so a healthy default-plan Sorceress passes and the 12-08 symptom (no gear, no merc, plateau at 13) fails at hour 1, 6 or 8 (merc: V, the 12-09 soak was clvl 7 on Den of Evil at 2 h 14 with merc none and Blood Raven not yet attempted, so an hour-2 merc check would have aborted a healthy run; the free rogue is a Blood Raven reward claimed from Kashya, d2dwire.go:101 and leveling.go rogueClaimStep wire that claim; only the PAID hire has no window reader, internal/d2dmerc/d2dmerc.go:23) instead of after 8 hours. Paladin uses the same numbers (U: no 1x Paladin soak exists; tune after the first one).

## Verdict rules (canonical: docs/contracts/soak-gates.md) (2026-12-10)

- Shipped-config clean park and the record-only stand-in h4 floor: see `docs/contracts/soak-gates.md` (canonical; the process copy was removed 2027-01-01 to stop drift; the h4 floor is record-only there).

## Not done here
- Tests: `bash tools/macsoak_test.sh` (synthetic samples, one pass and the fail cases per checkpoint, plus a live-loop abort against a fake bundle).
- Windows 8 h soak: see `docs/contracts/soak-gates.md` (owner 2026-12-10).
- The Windows and ops-repo soak scripts are not changed (not in this repo); copy the `TRIP_*` table and `tripeval` from `tools/macsoak.sh`.
- Tripwires ran live 2026-12-10 (linux-soak-0.1.6-rc-bound-2026-12-10.md); not run: the app-preset row (needs the lab host) and the tripwires against a real bundle (the field names `auto-alloc: clvl`, `"msg":"zone entry"` with `merc` and `def`, and the engine argv are V on the 12-09 soak's bot.log; the argv grep is U on macOS).

- Baseline note (2026-12-16): see docs/process/run-labels.md section 6 (canonical). Owner 2027-01-01: ladder runewords are ON everywhere, second look at the 2026-12-17 pins open.
