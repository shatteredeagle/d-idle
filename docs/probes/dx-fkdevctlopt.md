# dx-fkdevctlopt: a CMake option that leaves the control channel out

> status: written 2026-12-22 (card fkdevctlopt, TASK-75129; plan item 12 of [../research/devctl-exit-plan-2026-12-19.md](../research/devctl-exit-plan-2026-12-19.md)). Tags: V verified by the command named, S secondary, U unverified. Fork code is not in this repo (GPL, docs/decisions.md); this file is the record. Offering the change upstream is decision D3 and is NOT done here.

## What exists (V: `git ls-remote` of the private remote)

| Branch (private remote only) | Tip | Base | Content |
|---|---|---|---|
| `dx-devctl-option` | `4eb82d5d5d3bbb50af52363d33537567a762e4ed` | fkline tip `d743b4336` | two commits, below |
| `dx-devctl-option-up` | `284941031c49a36ca3ce95aac7ad2ac75cf10d11` | upstream main `564b44792` | the first commit alone, redone on his tree |

- Commit 1, `5795e5cfa` "build: D2D_DEVCTL option leaves the dev control channel out": the option and its guards for what upstream has. No d.idle name, file or switch in it (V: read; it names only `apps/d2d/devctl/debug*.cpp` files that upstream main has, `verbs.hpp`, `register_game_verbs`).
- Commit 2, `4eb82d5d5`: the same guard for fork-only things (verb files `debug_lab`, `debug_combat`, `debug_missiles`, `debug_skills`, `scenario_devctl.cpp`, `devctl_dump.hpp`, the `DebugVerbs` switches, `click_mods_*`, `verb_hold_frame`) and the `--scenario` headless case. This one is d.idle and stays in the fork.
- Identity: the owner's noreply identity as the fork's earlier owner commits, trailer `Agent: Claude Code`, no Claude trailer.

## The option (AC1)

- `option(D2D_DEVCTL "Build the dev control channel (--devctl) and its verbs" ON)` in the root `CMakeLists.txt`, next to `D2D_SENTRY`, with a comment in the style of the neighbours: ON/OFF, one line each. Default ON (V: the ON build below behaves as before).
- `apps/d2d/CMakeLists.txt`: the `devctl/debug*.cpp` files (and in the fork `scenario_devctl.cpp`) move from the main source list into `if(D2D_DEVCTL) target_sources(...)`, which also defines `D2D_WITH_DEVCTL` (the pattern of `D2D_WITH_SENTRY` two blocks below it).
- `apps/d2d/main.cpp`: `#ifdef D2D_WITH_DEVCTL` around the `devctl/verbs.hpp` include and the `register_game_verbs` call (fork: also `devctl_dump.hpp`, the other registrations, the `DebugVerbs` setters, `click_mods_*`, `verb_hold_frame`).
- `tests/CMakeLists.txt`: the tests that drive d2d over the channel (`smoke_d2d` and its family) are registered only with the option (two `if` conditions).
- Not removed: `components/devctl` (the `Channel` class, about 100 lines of socket code) stays built and linked. Frame code and the lockstep clock hold a `Channel&`; taking it out is a larger change than "no verb changes" allows (S: judgement, not tried). With the option OFF nothing calls `listen`, so nothing binds and no thread starts. `--devctl` and `--lab-verbs` etc. stay in the option parser (the flags still parse).

Files touched (V: `git diff --stat d743b4336 4eb82d5d5`): `CMakeLists.txt` (+3), `apps/d2d/CMakeLists.txt` (24), `apps/d2d/main.cpp` (+26), `tests/CMakeLists.txt` (4). Commit 1 alone touches the same four files (29 lines).

## Behaviour with the option OFF (V: ran the OFF build, worker host, `--data` = the lab data dir)

- `d2d --devctl <path>`: `[ERROR] --devctl: not built (this d2d was configured with -DD2D_DEVCTL=OFF)`, exit code 2 (V).
- `d2d --headless --data <dir>` (no channel, no scenario): `[ERROR] --headless: needs --scenario in this build (...)`, exit code 2 (V). Decision: in the fork `--headless` stays supported WITH `--scenario` (the scenario runner needs no channel, V by the guard in the source; U: not run here with a scenario file, the scenario tests are in the family the option unregisters). Without the channel and without a scenario a headless run has nothing to do; the ON build exits 0 with an info line there, the OFF build refuses with exit 2 because "ran, did nothing" would hide that the channel it was meant to use is not in the binary. Upstream's commit 1 has no `--scenario`, so there `--headless` is refused whenever the channel is out.
- ON build (default): `--headless --devctl <sock>` answers `info` with `w=800 h=600 frame=... overlay=off` (V).

## Builds (AC1)

Worker host, `nice -n 19`, `ninja -j4`, one job at a time through `tools/agentrun.sh`; the configure line of [dx-fkline.md](dx-fkline.md) plus `-DD2D_DEVCTL=ON|OFF` and the line's `_deps`. Tip `4eb82d5d5` tree (the built working tree is byte-equal to the commit, V: `cmp`):
- OFF: `ninja d2d d2d_headers`: 152 steps, rc 0 (V; after one fix: `click_mods_event`, `verb_hold_frame`, `click_mods_end_frame` live in `verbs.hpp` and main calls them, now guarded).
- ON: `ninja d2d d2d_headers`: 592 steps, rc 0 (V).
- "In the fork's CI": the fork has no CI of its own that I know of (U). The two configurations are built by hand as above; the full test set was NOT re-run (only the ON binary's `info` verb, above). No verb text changed, so the golden reads/wire files are untouched (V: the diff has no `.cpp` under `devctl/`).

## Offerable commit (AC2, decision D3)

Commit 1 on the fork line does not apply to upstream main with `git apply` (context of fork-only lines around it); so it was redone on his tree: branch `dx-devctl-option-up`, one commit on `564b44792`, same four files, same text. Its build result is in the section below.

V: built with `-DD2D_DEVCTL=OFF` (target `d2d`, 464 steps, rc 0) and `d2d --devctl x` printed the "not built" error, exit 2. Pushed to the private remote (`git ls-remote` printed `284941031c49a36ca3ce95aac7ad2ac75cf10d11`). It contains nothing of d.idle (V: it touches the four files above only, none of the fork-only names). Not built with ON, the default (U: the ON path is the old code under `#ifdef`; the fork line built ON). Not offered upstream: that is D3 and needs the owner.

## Push (AC3, V)

`git push <private remote> dx-devctl-option` (private remote only; no GitHub remote, no force). `git ls-remote <private remote> refs/heads/dx-devctl-option` printed `4eb82d5d5d3bbb50af52363d33537567a762e4ed`.
