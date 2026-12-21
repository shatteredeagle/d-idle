# codegraph deployment test, 2026-12-21

> status: result of card codegraphdeploy (follows docs/research/codegraph-pilot-2026-12-21.md). How to use it: docs/agents/codegraph.md. Tags: V = measured in this run, S = read in code or docs, U = not tested.

## Install (V)

- Version 1.6.7, npm package `@colbymchenry/codegraph` with the platform bundle `@colbymchenry/codegraph-linux-x64` as optional dependency, installed with `npm i --prefix <prefix> --ignore-scripts` (nice 19) into `~/.local/share/codegraph/1.6.7`, symlink `~/.local/bin/codegraph-d2` to its `node_modules/.bin/codegraph`. The release `install.sh` is not used (no checksum, pilot read it).
- Integrity: GitHub publishes no asset digest for the npm route; npm checks the registry's sha512 on install and the lock file records them. The sha512 of both tarballs (main package and the linux-x64 bundle) match `npm view` dist.integrity and are pinned in the install's `package-lock.json`; sha256 of the bundled `node` binary computed locally `e32e2d16081cf644f88392934288086e7662529d0d43277c34f7aad2207cfafb`.
- Telemetry off: `codegraph-d2 telemetry off`, then `codegraph-d2 telemetry status` printed "disabled (your saved choice)" and `~/.codegraph/telemetry.json` holds `"enabled": false` (V). The `.mcp.json` entry also sets `CODEGRAPH_TELEMETRY=0` (S: the `--no-telemetry` help says the same).

## Test (V, one scratch worktree at origin/main, 16-core host, nice 19)

| item | result |
|---|---|
| index build (`init -y --local-only`) | 42.6 s (43.5 s wall), 5,857 files, 98,827 nodes, 317,866 edges; `.codegraph/` 322 MB |
| stdio MCP handshake | initialize 0.16 s, `tools/list`, `codegraph_explore` 0.09 s (first call), `codegraph_callers` for `advanceTrip` 12 callers |
| default tool surface | `codegraph_explore` ALONE; the server instructions tell agents not to grep. `CODEGRAPH_MCP_TOOLS=explore,callers,callees,search,impact,status` (set in `.mcp.json`) exposes six |
| processes | one `serve --mcp` per session = a launcher node (54 MB RSS), the server node (76 to 78 MB) and a watchdog node (46 MB), about 180 MB; the index, watcher and query pool live in ONE background daemon per index (`.codegraph/daemon.sock`, started by the first session, not by agentrun) |
| daemon RSS | 235 MB right after start, 0.96 to 1.39 GB after a few explore calls, 0.82 GB when idle 2 min later |
| two sessions on one index | both attach to the same daemon; two concurrent explores each answered in about 1.1 s with full output; no lock error |
| sync after one edit | Go file visible to search 2.2 s after the write; Dart file 9.0 s; the daemon log says "Auto-synced 1 to 2 file(s) in 8.8 to 10.2 s" (the cost is mostly fixed per batch) |
| shared across worktrees | not shared: the index belongs to the checkout root. It holds relative paths (no checkout path inside the db, V by `strings`), so `cp -a .codegraph` into a second worktree 40 commits behind and `sync` took 15.9 s for 25 changed files (against 43 s for a fresh build) and answered `callers` correctly. Disk: 322 to 345 MB per worktree |
| `.mcp.json` entry | starts clean from the repo entry (`nice -n 19 codegraph-d2 serve --mcp`, no `--path`, cwd = the worktree) and answers callers (V) |

Idle exit of the daemon: the daemon shut itself down 300 s after the last client closed (daemon.log: "Shutting down (idle timeout; clients=0)", V), so it does not accumulate.

## Dart (V, ui/lib, answers against grep at the same commit)

| question | tool | grep | match |
|---|---|---|---|
| who constructs `FullVideoView` | `codegraph_callers`: `_openFull` in `video_panel.dart:241` and `h264_panel.dart:234` | the same 2 sites (plus the declaration at 407) | exact |
| who constructs `AwayPanel` | `build` in `app.dart:400`, and `main` in `ui/test/uipanels_test.dart:171,220` | `app.dart:400` in ui/lib, same 2 test lines in ui/test, one doc comment | exact |
| who constructs `_HeroSkills` | `build` `builds.dart:87` and `createState` `builds.dart:151` | the same 2 lines (plus the declaration at 148) | exact (reference edge for `createState` included) |

`codegraph_explore` on a Dart class name also drags in unrelated Go symbols (`Video`, `away`, `Hero`): for Dart use `callers` with the exact class name, not the free-text explore (V).

## Blockers and risks

- The daemon starts outside the session's process group and outlives it by up to 5 minutes; agentreap does not see it (V: pid file in `.codegraph/daemon.pid`).
- A session's first explore can push the daemon to about 1.4 GB: worker host only, never the small box; many sessions on many worktrees mean one daemon each.
- `codegraph-d2` is absent on other hosts, so the `.mcp.json` entry shows a failed server there (harmless).
- Server instructions say "trust results, do not grep": the how-to tells sessions to check counts with grep anyway.
