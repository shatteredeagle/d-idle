# dx-toolsweep: every tool that opens the d2d control socket or builds d2d arguments itself

> status: record of card dxtoolsweep (plan item 4, docs/research/devctl-exit-plan-2026-12-19.md section 5.1; owner pin D1: devctl stays for now). Read-only sweep of `cmd/`, `tools/`, `deploy/` at origin/main of 2026-12-19; no behaviour change. Tags: V = verified by grep or file read in this run, S = secondary (a doc or comment said so), U = unverified.

## Method and caveats

- V Searches (all outside `internal/d2dctl`): `net.Dial*("unix"` and `net.Listen("unix"` in Go; `AF_UNIX`, `IO::Socket::UNIX`, `nc -U`, `socat` in Python, Perl, shell; the literals `--devctl`, `--lab-verbs`, `--lockstep`, `--time-scale`, `--headless`, `--no-video`, `--no-save`, `--toggle`, `--d2d-args`, `--d2d-dial`, `--d2d-sock`; imports of `internal/d2d*`.
- "Last commit" is the last commit date touching the path. V 2026-10-30 is the squashed public snapshot, so it reads "unchanged since the snapshot".
- "In use or dead" is a judgement, not a proof: IN USE = a script, the Proving Ground or the container calls it, or it changed since 2026-11-15 with a live consumer; MANUAL = only docs name it (a probe a person runs); DEAD? = nothing but its own file and docs of a closed card names it and it has not changed for a month. No file is called dead by this record (U): a dead flag needs the owner's lane to confirm.
- Verbs in the Go tables come from the typed `d2dctl.Client` methods each tool calls plus literal `Do("...")` strings (V grep, method names are approximate where a method wraps several verbs).

## A. Own socket code (does not go through `internal/d2dctl`)

Each row dials or serves the unix socket with its own code. The reply-end rule is the thing that differs.

| What | Lane | Verbs or role | Reply-end rule | Last commit | Use |
|---|---|---|---|---|---|
| `cmd/d2dview/mux.go` | api | tap proxy: dials upstream, batches lines in ONE write, one reply per line | `ok`, `err`, `ok *`, `err *` | 2026-11-11 | IN USE (container entrypoint, bundle plan, 18 scripts) |
| `cmd/d2bot/d2dbackend.go` `socketListens` | bot | no verb; a connect-and-close probe before `--clean-start` | none | 2026-12-19 | IN USE |
| `cmd/clipstap/main.go` | lab | serves a tap (`net.Listen unix`), client side through `d2dreplay.DialWait`; verbs `monsters`, `state`, `screenshot` | the d2dreplay reader | 2026-12-04 | IN USE (4 scripts) |
| `cmd/d2scenario/smokegame.go` | lab | a fake d2d server (`net.Listen unix`) for the smoke test | n/a (server) | 2026-12-05 | IN USE (test only) |
| `tools/probes/gridwhole.py` (`session()`) | lab | spawns d2d with `--headless --devctl --lab-verbs --start-*`, one connection per verb: `state`, `monsters`, `debug goto/warp/level/grid/blocked/laid/objects/kill` | line is `ok`, `ok *` or `err*` (3 forms) | 2026-11-24 | MANUAL; 26 sibling probes import it (list in B3) |
| `tools/probes/capture.py` and `capture.pl` | commons | read-only level capture through the `.ctl` socket; the Perl twin exists because the container has no Python | own loop | 2026-11-23 | MANUAL (one doc, `docs/probes/tools-trade-2026-11-22.md`); DEAD? after that card |
| `tools/itemverbs/diff_d2d.py` | lab | spawns `--headless --no-save --devctl` (with and without `--lab-verbs`), verbs `caps`, `item equip/unequip/drop/move/identify`, `items`, `cmd body/drop/grid/hand/idwith`, `debug give/clearinv`, `state` | `startswith(("ok","err"))` | 2026-11-12 | MANUAL (differential for the item verbs; docs of the item-verb design name it) |
| `tools/itemverbs/live_compare.py` | lab | spawns d2d with `--lab-verbs --toggle ... --start-*`, verbs `debug give/clearinv/stat`, `items`, `state`, `save`, `quit`; then starts d2bot `--managed` | `startswith(("ok","err"))` | 2026-11-28 | MANUAL (two probe docs) |
| `tools/bounce3/repro_kick.py` and `repro.sh` | lab | repro.sh starts `d2d --headless --no-save --lab-verbs --seed --data --devctl` in a container; the client sends `click`, `debug enter/goto/level/warps` | `startswith(("ok","err"))` | 2026-11-12 | MANUAL; DEAD? (card bounce3 closed; also `tools/bounce3/kickrepro` Go, B2) |
| `tools/emu/det_scenarios_lab.py` | lab | spawns `d2d --headless --devctl --no-video --toggle --lockstep --seed`; verbs `monsters`, `ping` plus many `do()` lines | stops on a blank line too | 2026-11-02 | IN USE by `tools/emu/det_scenarios_run.py` (same dir) |
| `tools/videofeed/record.py`, `record2.py`, `gamma_frames.py` | commons | spawn `d2d --headless --devctl --no-video --lockstep --no-save` (`record2` adds `--lab-verbs`); `step 1 render`, `screenshot`-style loops | `ok`, `ok *`, `err*` | 2026-11-15 to 2026-11-17 | record*.py called by `run.sh`, `run2.sh`, `run3.sh`; gamma_frames MANUAL |
| `tools/d2dslot-test.sh` (embedded Python) | lab | starts a hidden slot d2d (`--headless --devctl $D2D_SOCK --no-video --lockstep ${D2D_LAB_VERBS---lab-verbs} --no-save --toggle ... --seed --start-screen`); raw `AF_UNIX` client | own loop | 2026-11-06 | MANUAL (slot self-test) |

V finding: at least seven separate implementations of "read a reply" (`gridwhole`, `diff_d2d`, `live_compare`, `repro_kick`, `det_scenarios_lab`, `record*`, `d2dslot-test`) with three different end rules. `ok` followed by no space but a letter (a verb answering `okay`) ends some and not others (U whether any verb does that).

## B. Go tools that use the typed client `internal/d2dctl`

They open the socket through the shared client, so they follow its framing; the reach is verbs and the flags they put on the d2d they start (column "Starts d2d with").

### B1. `cmd/`

| Tool | Lane | Verbs (typed methods) | Starts d2d with (literal args) | Last commit | Use |
|---|---|---|---|---|---|
| `cmd/d2scenario` | lab | `dump player`, `debug quest/objects` and the scenario setup ops (via `internal/scenario`) | `--lockstep --toggle autoloot=off,autoparty=off` (`run.go:587`); bot-side `--toggle ... --d2d-linkwait 60s --gamedir --data` (`run.go:949`) | 2026-12-16 | IN USE (28 scripts, the Proving Ground) |
| `cmd/d2drill` | lab | `debug states/warps`, `dump items/player/merc/stats`, `step`, `key` | `--toggle autoloot=off,autoparty=off --lockstep --lab-verbs` (`main.go:124`, `d10_lab.go:105`, `hire_lab.go` family); `--d2d-args "--lockstep --lab-verbs"` for the bot (`d10_lab.go:227`) | 2026-12-18 | IN USE |
| `cmd/d2bot` (`d2dbackend.go`, `*wire.go`) | bot | the full bot verb set through `d2dctl`, `d2dcombat`, `d2dinput`, `d2dloot`, `d2dtown` | `--d2d-args` and `--toggle` pass through to `internal/d2dinput` (A flag only the user supplies) | 2026-12-19 | IN USE (the product) |
| `cmd/didlebundle` (`plan.go`) | ship | none itself; it builds the argv of the shipped bundle: `d2dview`, then `d2bot --backend d2d --managed --d2d-dial ... --d2d-sock ... --d2d-nice 0 --toggle <apppreset> --d2d-args "[--lockstep ]<D2DArgs>"`; `--lab-verbs` is deliberately absent | see left | 2026-12-13 | IN USE (shipped) |
| `cmd/d2dsoak` (`lab.go`) | lab | `Clock`, `Step`, `Kill`, `Ping`, `Quit`, `Text` | `nice -n 10 BIN --data --headless --devctl --no-video --lockstep --lab-verbs --no-save --toggle --seed --start-screen ingame` (`lab.go:86`) | 2026-11-06 (lab.go) | IN USE (14 scripts) |
| `cmd/auraprobe` | lab | `CmdSkill`, `RClick`, `Step`, `state`, `monsters`, `dump stats`, `debug states` | `--toggle autoloot=off,autoparty=off --lockstep --lab-verbs` (`main.go:162`) | 2026-11-26 | MANUAL (one doc) |
| `cmd/fiddyn` (`d2d.go`) | lab | `Drink`, `Key`, `Missiles`, `Monsters`, `Players`, `Step`, `dump player` | `--toggle autoloot=off,autoparty=off --lockstep --lab-verbs` (`d2d.go:137`) | 2026-12-05 | IN USE (29 commits since 2026-11-15, `tools/fiddyn/d2d-half.sh`) |
| `cmd/doorsprobe` | lab | `state`, `Kill`, `Text` | `nice -n 19 ENGINE --headless --seed --data --devctl --start-name --start-screen --start-class --lab-verbs` (`main.go:61`) | 2026-12-04 | IN USE (2 scripts) |
| `cmd/navinfer` (`collect.go`) | lab | `Blocked`, `Grid`, `Level`, `LevelMonsters`, `Kill`, `debug rooms`, `state` | same shape as doorsprobe (`collect.go:109`) | 2026-12-07 | IN USE (5 scripts) |
| `cmd/d2dview` | api | `Clock`, `Monsters`, `State`, `Screenshot`, `Prefetch`, `DropPrefetch`, `framefeed off`, `cursor off` (client side of the tap, besides `mux.go` in A) | none | 2026-12-13 | IN USE |
| `cmd/d2dreplay` | lab | record/play: the whole verb set replayed; `-d2d-args` default `--toggle autoloot=off,autoparty=off --lockstep`; launcher `internal/d2dreplay/launch.go` adds `--headless --devctl --no-video --seed --start-*` | see left | 2026-10-30 | IN USE (5 scripts, `tools/d2dfarm.sh`) |
| `cmd/d2fidprobe` | lab | `Text` (read-only) | none (`-sock`, `D2D_SOCK`) | 2026-11-07 | MANUAL |
| `cmd/d2dcasts`, `cmd/d2dcasts2` | lab | `Clock`, `Goto`, `Points`, `SetStat`, `Step` (cast table probes; `lockstep clock not available` check) | none (launched by `docs/probes/run-d2d.sh`, an ops-side script) | 2026-10-30 | `d2dcasts2` IN USE (`tools/prmeasure/runone.sh`); `d2dcasts` DEAD? (no script, five docs) |
| `cmd/d2dfight`, `cmd/d2dshop`, `cmd/d2dsnap`, `cmd/d2dmap`, `cmd/d2dspawn`, `cmd/d2dprobe`, `cmd/d2dwalk`, `cmd/d2dportalfar` | lab | fight/shop/snapshot/map/spawn/prob/walk/portal probes (`Goto`, `SetStat`, `BuyItem`, `SellItem`, `Warp`, `NPCs`, `Ping`, `Do`, `Click`, `EnterPortal`, ...) | none; all take `-sock` and expect `--lockstep` by comment | 2026-10-30 (`d2dwalk` 2026-12-04, `d2dportalfar` 2026-11-24) | `d2dfight`, `d2dshop`: DEAD? (no script, 3 and 4 docs); `d2dsnap`, `d2dmap`, `d2dspawn`, `d2dprobe`, `d2dportalfar`: 1 to 2 scripts each; `d2dwalk`: MANUAL, recently touched |
| `deploy/d2d-container/d2dping` | ship | any one verb (`ping`, `state`; the container healthcheck and `tester-report.sh`) | none | 2026-10-30 | IN USE (image HEALTHCHECK, smoke, tester report) |

### B2. `tools/` Go

| Tool | Lane | Verbs | Starts d2d with | Last commit | Use |
|---|---|---|---|---|---|
| `tools/ab/prep` | lab | the A/B hero library setup (setup verbs, then save and quit) | `--lockstep --lab-verbs --toggle autoloot=off,autoparty=off` (`main.go:171`), second arm WITHOUT `--lab-verbs` by design | 2026-11-27 | IN USE (17 scripts) |
| `tools/bounce3/kickrepro` | lab | kick reproduction | via `d2dinput` | 2026-11-12 | DEAD? (closed card; one doc) |
| `tools/uishots` | ui | `PayGold` fixtures (a fake `d2dctl` result type, no live socket) | none | 2026-12-16 | IN USE; type-only reach, V (no `Dial`) |

### B3. Python probes that import `gridwhole.session` (V: `grep -l gridwhole tools/probes/*.py`, 26 files, all `lab`)

`clear, comp, crossmove, crossprobe, edgeprobe, exitsread, giveground, gate, linkprobe, nearobj, npcs, objectlist, pads, pocket, portalfar, presets, smith, spawnids, stepdrop, stepdrop_real, stepon, strip, strips, warptrig, window, charsi`. Verbs across them: `state`, `monsters`, `ground`, `items`, `npcs`, `menu`, `click`, `key`, `cmd interact`, `cmd move`, `step`, `dump`, `lockstep on/off`, and the `debug` family (`goto`, `warp`, `warps`, `level`, `layout`, `nearby`, `objects`, `objectlist`, `rooms`, `give`, `itemat`, `kill`, `quest set`, `position`, `portals`, `presets`, `blocked`, `verbs`). Dates 2026-11-21 to 2026-11-25. Use: MANUAL (each one a doc); the ones with no reference outside their own file are `crossmove`, `crossprobe`, `pads`, `nearobj`, `stepon` (DEAD? U).

## C. Scripts that put d2d flags on a command line

| Script | Flags it writes | Last commit | Use |
|---|---|---|---|
| `deploy/d2d-container/entrypoint.sh` | `--data --headless --devctl $D2D_SOCK --no-video $mflag $seed $nosave $screen ${D2D_ARGS}`; `mflag` is `--lockstep` or `--time-scale N` or empty (realtime); bot mode: `--d2d-dial $ctl --d2d-sock --d2d-nice 0 --toggle autoloot=off,autoparty=off`; tap `-upstream $D2D_SOCK -bot-sock $ctl` | 2026-12-10 | IN USE (the container) |
| `tools/d2dslot.sh` | exports `D2D_SOCK=$dir/d2d.sock` per slot; the flags come from the caller | 2026-12-04 | IN USE (the slot manager of the Proving Ground) |
| `tools/prmeasure/runone.sh` | `nice -n 10 BIN --data --headless --devctl --no-video --lockstep --no-save --toggle --seed --start-screen ingame` | 2026-10-30 | IN USE via slot |
| `tools/soakfull/run.sh`, `tools/smoke-worker.sh`, `tools/d2dloop/m.sh`, `tools/d2dloop/pm.sh`, `tools/xpgap/run.sh`, `tools/runab/one.sh`, `tools/ab/mercrun.sh`, `tools/survival/abrun.sh`, `tools/d2ddet/pair.sh`, `tools/provingground/featuresoak-row.sh`, `tools/d2dview-demo.sh` | d2bot `--toggle autoloot=off,autoparty=off --d2d-args "--lockstep" --d2d-linkwait 60s`; `featuresoak-row.sh` makes it `${FS_D2D_ARGS:---lockstep}`; `d2dview-demo.sh` adds `${D2D_LAB_VERBS---lab-verbs}`; `survival/abrun.sh` and `ab/mercrun.sh` run the arm WITHOUT `--lab-verbs` | 2026-10-30 to 2026-12-19 (`d2ddet/pair.sh` today) | soakfull, xpgap, d2dloop, runab: older, DEAD? U (no live consumer shown); `d2ddet/pair.sh`, `abrun.sh`, `featuresoak-row.sh`: IN USE |
| `tools/d2dfarm.sh` | builds a `d2dreplay record -launch ... -d2d-args '--toggle ... --lockstep --no-save'` remote command | 2026-10-30 | IN USE (replay farm) |
| `tools/provingground/run.sh` | calls `d2scenario` with `-slot tools/d2dslot.sh`; sets `D2D_BIN`, `D2D_DATA`; no flags itself | 2026-12-04 | IN USE |
| `deploy/d2d-container/smoke.sh`, `tester-report.sh` | `d2dping -sock /run/d2d/d2d.sock.ctl` (smoke: `D2D_MODE=lockstep`, `state`); tester report runs `d2dping state` | 2026-11-06, 2026-12-11 | IN USE |

## D. Indirect reach (not a socket, but breaks when a flag or verb moves)

- V Process markers: `tools/labwin.sh`, `tools/winlab/pg-winlab.sh`, `tools/mac/capacity-mac.sh`, `tools/mac/navcorpus-mac.sh` count running slots with `grep '[d]2d.* --lockstep'`. Renaming the flag or moving to another transport silently makes the capacity checks read 0.
- V Scenario data: 13 files under `tools/provingground/scenarios/*.json` carry the need tag `lab-verbs-attach` (generator `cmd/stepcat/gen.go:166`), and `internal/scenario/d2dargs.go` turns needs into `--lockstep --lab-verbs --toggle ... [--vault-verbs] [--vault-pay]`.
- V Tests that pin flags: `cmd/didlebundle/drift_test.go` (bundle engine flags, `--d2d-args` as one word), `deploy/d2d-container/tester_image_test.go` (`D2D_MODE`, `--d2d-args '--lockstep'`), `cmd/d2dsoak/main_test.go`, `cmd/d2dspawn/main_test.go`.
- V Release data: `tools/release/app-assets.sh` writes `-d2d-ctl` (a number) into the manifest: the contract number the app checks against the engine.
- V Docs-only mentions (no code reach): `tools/fork-rebase.sh` (log of `apps/d2d/devctl`), `tools/friendpack/checklist.sh` (greps compose files for `--lab-verbs`: a leak check, keep), `tools/shims/check.py`, `tools/arch/gen.py`, `tools/ci/pointercount.py`.

## E. Looked at and not part of the d2d socket

- V `cmd/d2bot/opsvaultclear.go:54` dials the bot's OPERATOR socket (`ops.SockName`), not d2d.
- V `deploy/container/entrypoint/main.go` uses `memfd.Server/Client` and the X socket, no devctl.
- V `cmd/d2snap/live.go`, `cmd/d2mapdump/move.go` dial TCP `127.0.0.1:47012` (the game-side bridge), not the unix socket.
- V `cmd/doorsprobe`, `cmd/navinfer` and `tools/probes/gridwhole.py` use a `d.sock` in a throwaway home: same socket kind, listed above.

## F. Argument builders that live in `internal/` (outside the sweep's scope, needed for follow-up 1)

V Five places each turn "a run" into d2d argv: `internal/scenario/d2dargs.go` (needs to flags; the model), `internal/d2dinput/lifecycle.go:93` (`--headless --devctl --no-video` plus seed, no-save, class), `internal/d2dreplay/launch.go:47` (`--headless --devctl --no-video --seed --start-*`), `cmd/didlebundle/plan.go:205` (bundle), `internal/d2denv`. Plus the ten literal slices in section B and the eleven shell lines in section C.

## G. D7 observation: does `--time-scale` stay in the container entrypoint? (no change made)

- V In this repo `--time-scale` appears in exactly one executable place: `deploy/d2d-container/entrypoint.sh:94` (`timescale:*) mflag="--time-scale ${D2D_MODE#timescale:}"`). No Go caller, no script, no compose file, no test sets `D2D_MODE=timescale:*` (grep of `cmd`, `internal`, `tools`, `deploy`, all `*.yml`).
- V Every real setting of `D2D_MODE` is `realtime` (tester compose, friendpack compose, Dockerfile comment, tester default at `entrypoint.sh:64`) or `lockstep` (`deploy/d2d-container/smoke.sh:54`, tests). The tests (`tester_image_test.go`) pin `realtime` and `lockstep` only.
- V The ops checkout (read-only grep, 2026-12-19): the sandbox compose script sets `D2D_MODE: realtime`; the baseline runner's "timescale" is the bot-side clock hook and `D2BOT_TIMESCALE`, not d2d's `--time-scale`.
- S Docs that describe the option (`docs/d2d-container/README.md`, `design.md`, `docs/d2d-container-bot.md`, `docs/standalone-container.md`) list it as available; `docs/standalone-container.md:53` says lab modes stay in the script. S `docs/d2d-fork.md` measured it (10x, 20x) in the fork, so the fork patch itself has a history; that is the fork's concern (plan row 3).
- U Whether a user's own compose or a host template sets `timescale:N`: the host-template draft lists realtime and lockstep only (S `docs/d2d-container/my-d2dbot.xml.draft:31`).
- Observation: removing the `timescale:*` arm is a three-line edit of `entrypoint.sh` (the case arm, the usage line 9 and the error text 95) plus the docs that list it, and no test would fail (V no test names it). Card dxshipcheck (15) owns `entrypoint.sh`, so the edit belongs there or after it. The plan's D7 recommendation (remove unless a tester uses it) holds on this evidence.

## H. Proposed follow-ups (patch sketches, U: not applied, not compiled)

### H1. One argument builder

Move the launch half of `internal/scenario/d2dargs.go` and the four other builders in section F onto one function, so a flag change is one edit and the sweep's section B and C literals disappear:

```go
// package d2dargs (new, internal/d2dargs)
type Run struct {
    Data, Sock    string
    Seed          int64
    Class         int      // -1 = saved character
    Name, Screen  string
    NoSave, Lockstep, LabVerbs bool
    TimeScale     float64  // 0 = off; only the container sets it
    Toggles       string   // apppreset.Toggles for the bundle
    Extra         []string // vault-verbs, vault-pay, item verbs from needs
}
func (r Run) Args() []string // the only place that writes "--headless", "--devctl", "--no-video", "--lockstep", "--lab-verbs"
```

Steps (each its own card, lane lab then ship): (1) `internal/scenario/d2dargs.go` becomes a thin caller (golden test: the current outputs of `SetupD2DArgs`/`BotD2DArgs` for the 13 tag-bearing scenarios); (2) `internal/d2dinput/lifecycle.go` and `internal/d2dreplay/launch.go` call `Args()`; (3) the ten `ExtraArgs` literals in section B1 and `tools/ab/prep` become `Run{...}`; (4) `cmd/didlebundle/plan.go` keeps its single `--d2d-args` word but builds it from `Run{Lockstep: !Realtime}`, and the drift test asserts `LabVerbs` is false there; (5) shell stays: `entrypoint.sh` and the d2bot passthrough scripts call `d2bot --d2d-profile NAME` once d2bot exposes named profiles (lockstep, realtime, lab), so shell never spells a d2d flag (U, needs a d2bot flag; a card for the bot lane).

### H2. One Python client module

`tools/lib/d2dclient.py` (stdlib only), replacing the seven loops in section A:

```python
class Ctl:
    def __init__(self, sock, timeout=40): ...
    def cmd(self, line) -> str            # one connection per verb, as gridwhole does today
    def ok(self, line) -> bool
def spawn(d2d, data, sock, *, seed, lockstep=True, lab_verbs=False, no_save=True, start=None) -> subprocess.Popen
    # the only Python place that writes "--headless" / "--devctl"
def reply_done(buf: bytes) -> bool        # the ONE end rule: last line is "ok", "ok ..." or "err..."
```

Migration order by risk: `gridwhole.py` first (26 importers keep `from gridwhole import session`, which becomes a three-line shim over the module), then `diff_d2d.py`, `live_compare.py`, `repro_kick.py`, `det_scenarios_lab.py`, `record*.py`, `d2dslot-test.sh`. `capture.pl` stays Perl (the container has no Python, S its header) and gets a comment pointing at the one end rule. A Python unit test with a fake unix server pins the end rule against the verbs' real reply shapes (`ok`, `ok key=val`, `err reason`, multi-line body ending `ok`).

### H3. Smaller items found on the way

- V Four capacity scripts match the text `--lockstep` in `ps`; give the slot manager one marker (`D2D_SLOT` in the environment or a `--slot-id` no-op argument) and read it instead.
- V DEAD? list for the owners to confirm or archive (no script, closed card or docs only): `cmd/d2dfight`, `cmd/d2dshop`, `cmd/d2dcasts`, `tools/bounce3/*`, `tools/probes/{crossmove,crossprobe,pads,nearobj,stepon}.py`, `tools/soakfull/run.sh`, `tools/xpgap/run.sh`, `tools/d2dloop/{m,pm}.sh`, `tools/runab/one.sh`, `tools/probes/capture.{py,pl}`. Moving them to an archive removes about a third of section A and B3 before any client work.
