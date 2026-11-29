# Sandbox image rollout 2: fixed boot shim, 2026-11-28

> status: DONE 2026-11-28 23:09 EST (agent/imgroll2, card imgroll2): all six sandboxes run `d2dbot:devp30t`, each clean after a 30-minute watch, no rollback of an image; one autodeploy deploy to the canary passed its 15-minute watch. Repeats [image-rollout-2026-11-28.md](image-rollout-2026-11-28.md) with the shim fix `01402b785` (TASK-1164: `signalShim` reads the two-column `boot.pid`). Tags: V = verified by a command on the sandbox host (said which), S = read in a doc, U = unverified.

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
| d2play-20261108 (canary) | devp30s | 02:34:44 | `~/d2play-rescue2-canary-20261129T023433Z` | CLEAN at 30 min (V): recreated with `~/play-build-20261108/recreate-current.sh d2dbot:devp30t` (its ten compose files equal the container's compose labels, V `docker inspect`); `boot.pid` `6 21105524`; release `0.0.261128124817` until the autodeploy deploy at 03:01:45 (below), clvl 20, xp 546457 -> 550466, save check valid. No new savebackup from 02:34 to 03:01: the bot played the whole span (about 280 log lines a minute, 333 kills, V `bot.log`), the save cadence is the town visit, not a stall |
| d2play-20261125q (Questy) | devp30s | 03:38:53 | `~/d2play-rescue2-questy-20261129T033844Z` | CLEAN at 30 min (V): `~/play-q-20261125/up.sh d2dbot:devp30t` (nine compose files equal its labels), release `0.0.261128161951` unchanged, clvl 14, xp 172301 -> 174600, save check valid, savebackups 03:38 and 03:50 |

## Autodeploy with the fixed shim (V, `journalctl --user -u d2-autodeploy.service`, `~/.cache/d2-mergeq/deploys.log`)

The timer ran on its own once the canary had the new image, so the deploy the brief asked for came from the 22:01 EST timer run (a manual `systemctl --user start` would have been a second run of the same head):

- 22:01:45 EST `74a9e5b2b4c1` canary: `UPDATED d2play-20261108 0.0.261128124817 -> 0.0.261129030126 in 18s`; 22:16:50 `ok, watch 900s passed`. Before the new shim every canary attempt ended `ERROR boot.pid is not a pid` (18:55, 19:58, 20:49, 21:00).
- Followers of the same run: pal2 and pal19 `ok` (300 s watch); sorc and necro `ROLLED-BACK: status unreachable for 5 polls`; Questy `ERROR boot.pid is not a pid` (still devp30s then). The deploy and both rollbacks were carried out by the new shim (release switch and back in 9 to 18 s), so the shim fix itself works on all five.
- Cause of the two rollbacks (V, read): the bots were playing on the new release the whole time (`minute` lines, `operator control on` 3 s after start). `autodeploy.py status_view` does `json.loads` on the whole output of `d2bot ops status --why`, and on sorc and necro that output is the JSON object followed by a text line `waiting for Start: <quest>/<step> ...` (`Extra data` at the end of the object); canary, pal2 and pal19 print the object alone. So a follower with a quest waiting for its start reads as unreachable and is rolled back. Same cause as pal2's rollback of `1322533c8402` at 21:46 EST. Not an image issue; the fix belongs in `autodeploy.py` (parse the first JSON value, `json.JSONDecoder().raw_decode`) or in the status verb (no text after the JSON). Not changed here.

The one manual run after the rollout (`systemctl --user start d2-autodeploy.service`, 22:48 EST): canary `d213454eb673` `UPDATED 0.0.261129030126 -> 0.0.261129034823 in 18s`, 23:03:46 `ok, watch 900s passed`; then sorc, necro, pal2 and pal19 each `deployed` and `ok` (300 s watch; sorc and necro printed plain JSON this time); Questy `UPDATED 0.0.261128161951 -> 0.0.261129042441 in 15s` at 23:24:56, and then the unit was killed by its own `TimeoutStartSec=2400` (`Failed with result 'timeout'`) 3.5 minutes into Questy's watch: 900 s canary watch plus five 300 s follower watches plus deploys exceed 2400 s. Questy checked by hand at 23:28 EST: healthy, restarts 0, new release, 0 ERROR, save check valid, savebackup at 23:24 (V `check.sh`). The unit timeout (or a shorter follower list per run) is a coordinator item.

## Rollback (per container)

`<dir>/up.sh d2dbot:devp30s` (canary: `~/play-build-20261108/recreate-current.sh d2dbot:devp30s`); `d2dbot:devp30s` and `d2dbot:devp30` stay loaded. The hero is in the named volume; `~/d2play-rescue2-*` on the sandbox host hold the pre-recreate saves.

## Left for the coordinator

- Ops repo branch `agent/imgroll2`: `tools/play-sandbox/new.sh` default image `d2dbot:devp30t` (the first rollout's devp30s line was never applied there).
- `autodeploy.py status_view` reads a status with a trailing `waiting for Start` line as unreachable and rolls followers back (sorc, necro now; pal2 earlier), see above.
- `d2-autodeploy.service` `TimeoutStartSec=2400` is shorter than one run with five followers (about 2600 s); the run ended unrecorded in Questy's watch.
- pal19's release (no savebackups, no `ops save check`) and the NAS image key: unchanged from the first rollout.
- Per-sandbox `up.sh` defaults still say `devp30`; pass the tag.
