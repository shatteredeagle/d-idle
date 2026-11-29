# Sandbox image rollout 2: fixed boot shim, 2026-11-28

> status: IN PROGRESS (agent/imgroll2, card imgroll2). Repeats [image-rollout-2026-11-28.md](image-rollout-2026-11-28.md) with the shim fix `01402b785` (TASK-1164: `signalShim` reads the two-column `boot.pid`). Tags: V = verified by a command on the sandbox host (said which), S = read in a doc, U = unverified.

## Why

`d2dbot:devp30s` writes `boot.pid` as `pid starttime` but its `check-now` path parsed the whole file as one number, so every dev deploy ended with `ERROR boot.pid is not a pid` (V, `~/.cache/d2-mergeq/deploys.log`: canary at 18:55 and 19:58 EST, pal2, pal19 and Questy at 19:35 and 19:47 EST). Each failed deploy was rolled back by the shim to the running release and the new version marked bad (V, `/data/didle/state.json` of each container), so the recreates below boot the release that was running.

## Build (V)

| Item | Value |
|---|---|
| Source | `origin/main` `09e249cdb` (contains `01402b785`, V `git merge-base --is-ancestor`), tree from `git archive` |
| d2d | taken out of `d2dbot:devp30s` (`docker cp`), sha256 `4be8fb23864324b0...`, the `didle/atomic-save-devp30-20261128` build of the first rollout; equal to the canary's running `/opt/d2d/d2d` |
| Command | `tools/dev-update-host.sh --url http://127.0.0.1:18899 --image d2dbot:devp30t --d2d <that d2d> --src <tree>` (nice 19, legacy builder, 49 s) |
| Image | `d2dbot:devp30t`, id `e76cd3d24e2a`; `/opt/didle/boot` sha256 `07553152fd99b914...` = a local `CGO_ENABLED=0 go build -trimpath ./cmd/didleboot` of the same tree; `/opt/d2d/d2d` `4be8fb23...` (V `docker run --rm --entrypoint sha256sum`) |
| Kept | `d2dbot:devp30s` and `d2dbot:devp30` untouched (rollback images) |

No throwaway smoke container this time (the first rollout did one with the same d2d and an older shim); the first follower served as the smoke.

## Method

Per container: `check.sh` before (health, restarts, shim and d2d sha, `boot.pid`, release, clvl and xp read from the live `.d2s`, `ERROR` lines in `bot.log` since the recreate, `SAVE FAILED` total, `docker logs` ERROR/panic since the recreate, `d2bot ops save check` of the live file, newest savebackup and `.d2s.bak` times, `d2bot ops status --why` answering); a safety copy to `~/d2play-rescue2-<name>-<ts>/` on the sandbox host (live `.d2s`, newest savebackup set, `tuning.json`, `didle/state.json`, image and release, save check); the recreate run under `flock ~/.cache/d2-mergeq/autodeploy.lock` so no autodeploy run overlaps it; checks at about 2, 10, 20 and 30 minutes.

## Per container

All recreates kept the named volume; nothing was removed or pruned. Every row: shim `07553152`, d2d `4be8fb23`, `boot.pid` in the `7 <starttime>` form, release unchanged across the recreate, restarts 0, 0 ERROR lines in `bot.log` and in `docker logs`, 0 SAVE FAILED, status answering at every check (V, `check.sh`).

| Container | Old image | Recreated (UTC) | Rescue copy | Result |
|---|---|---|---|---|
| d2play-20261128-sorc | devp30s | 00:32:49 | `~/d2play-rescue2-sorc-20261129T003241Z` | CLEAN at 30 min (V): release `0.0.261128140322`, clvl 10, xp 63504 -> 64652, save check valid, savebackups 00:32, 00:46, 00:53, `.bak` rotating |
| d2play-20261128-necro | devp30s | 01:03:15 | `~/d2play-rescue2-necro-20261129T010306Z` | CLEAN at 30 min (V): release `0.0.261128140343`, clvl 10, xp 69056 -> 70836, save check valid, savebackups 01:03, 01:22, 01:29 |
| d2play-20261128-pal2 | devp30s | 01:33:37 | `~/d2play-rescue2-pal2-20261129T013330Z` | CLEAN at 30 min (V): release `0.0.261128140350`, clvl 11, xp 87595 -> 89803, save check valid, savebackups 01:33 to 02:00 |
| d2play-20261128-pal19 | devp30s | 02:03:59 | `~/d2play-rescue2-pal19-20261129T020349Z` | CLEAN at 30 min (V): release `0.0.261128161219`, clvl 20, xp 549570 -> 552010 (flat from 02:05 to 02:24 because no save was written in that span; the `.bak` rotated at 02:27 and xp rose), `.bak` rotating. Its release still has no `ops save check` verb and writes no savebackups (pre-existing, first rollout's note); the live save checked valid with a `d2bot` built from `09e249cdb` on a copy of the save and backup folders |
