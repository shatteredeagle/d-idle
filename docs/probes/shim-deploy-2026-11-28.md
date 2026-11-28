# How the boot-shim fix (boot.pid, TASK-1153) reaches running sandboxes, 2026-11-28

> status: PROBE, read-only. Nothing was restarted, deployed or changed. Tags: V = read in code or by a read-only command on the worker host today; U = unverified, first real run.

## (a) Answer: the shim is baked into the image, NOT carried by the release (V)

- `deploy/d2d-container/Dockerfile.d2d` does `COPY bin/didleboot /opt/didle/boot` and says "It and the baked public keys cannot be changed by an update; changing them needs a new image" (V, read). `docs/dev-update.md` lists the shim under "NOT covered ... needs an image rebuild" (V, read).
- A release bundle holds no shim (V): `/data/didle/releases/<ver>/bin` holds `d2bot d2dping d2dsetup d2dsoak d2dview entrypoint.sh` in every container; `dev-update-host.sh` only calls `/opt/didle/boot check-now` (the old shim in the container).
- Measured, all six containers (V, `docker exec ... sha256sum /opt/didle/boot`): one identical shim, prefix `3c5a4725814893c6`, from image `d2dbot:devp30` (created 2026-11-25). The new build of `cmd/didleboot` (`go build ./cmd/didleboot`, TASK-1153 tree) has prefix `ab6bf3b15aecb95f`: different. Every container's PID 1 is `tini -- /opt/didle/boot --launcher ...`, so they all still run the old shim.
- Caveat on the grep check: `/opt/didle/boot` contains the string `boot.pid` in the OLD build too (count 2, the file name already existed), so `grep boot.pid` does not tell old from new; compare the sha256.
- Consequences: `dev-update` and autodeploy do NOT carry the fix, however many releases pass. Each container needs the image `d2dbot:devpNN` rebuilt once (DEV=1, new tag) and the container RECREATED from it. The volume (hero, `/data/didle` releases, tuning, tokens) and the game bind mount are kept, and the running release in the volume still wins over the base bot baked in the image (V: `image.json` says `running` = the volume release, `base_version 0.0.0`), so the bot code does not change by the recreate.
- Same recreate also resets the container for a new PID 1, so it is a full container restart (hero saved, game quit, 1 to 3 minutes warm-up, like a `docker restart`).

## (b) Rollout plan (nothing run; commands are for the coordinator)

Order (one at a time, at least 10 minutes apart): followers `d2play-20261128-pal19`, `-pal2`, `-necro`, `-sorc`; then the canary `d2play-20261108`; Questy `d2play-20261125q` LAST. (U: I take `d2play-20261108` as the canary; swap if not.)

Every container has a per-sandbox script that recreates it from an image tag (V, read): followers `~/play-20261128-<n>/up.sh [image]` (compose `-p play-d2play-20261128-<n>`), `~/play-q-20261125/up.sh [image]` and `~/play-build-20261108/up.sh [image]` (multi-file compose with the dev, feed and supervise overrides). The default image in each is `d2dbot:devp30`: pass the new tag as the argument, do not edit the files.

### Step 0: build the new image ONCE (no container touched)
1. Be on main with TASK-1153 merged (`git log --oneline -3 -- cmd/didleboot` shows `robust boot.pid guard`), clean tree.
2. Get the d2d binary of the current image onto the builder: `docker cp d2play-20261128-sorc:/opt/d2d/d2d <builder path>` (V: `D2D_BIN=/opt/d2d/d2d`).
3. `tools/dev-update.sh --image d2dbot:devp31 --d2d <builder path>` (see the script header: context on the builder, build on the NAS, then `tools/imgbuild.sh save` moves it to the docker host; U: not run today). Use a NEW tag so `devp30` stays as the rollback image.
4. Verify the image shim before any recreate: `docker run --rm --entrypoint sha256sum d2dbot:devp31 /opt/didle/boot` must equal `sha256sum` of `go build ./cmd/didleboot` from the same commit (Go builds are reproducible with the same flags; if the build flags differ, compare `strings` / `go version -m` or run `docker run --rm --entrypoint /opt/didle/boot d2dbot:devp31 --help`). It must NOT start with `3c5a4725`.

### Step 1..6: per container
Before: pick a quiet moment (hero in town; `curl` the status page), no flip window open (`python3 tools/flip/flip.py status`), copy tuning: `docker exec <c> cp /data/instances/main/state/tuning.json /data/instances/main/state/tuning.json.pre-shim`. Note `docker inspect -f '{{.Id}} {{.RestartCount}}' <c>`.

Recreate (the volume and ports are kept by the compose files):
```
~/play-20261128-pal19/up.sh d2dbot:devp31     # then pal2, necro, sorc (their own up.sh)
~/play-build-20261108/up.sh d2dbot:devp31     # canary
~/play-q-20261125/up.sh d2dbot:devp31         # Questy, last
```
Verify, per container, at 2 and at 10 minutes:
1. `docker ps --filter name=<c> --format '{{.Status}}'` shows `healthy`; `docker inspect -f '{{.Config.Image}}' <c>` is `d2dbot:devp31`.
2. Shim is new: `docker exec <c> sha256sum /opt/didle/boot` equals the image value from step 0.4; the old prefix `3c5a4725` is gone.
3. Release unchanged: `docker exec <c> readlink /data/didle/current` equals the value noted before; `docker exec <c> cat /data/didle/image.json` shows `running` = that version and `rebuild_needed: false`.
4. The fix itself: `docker exec <c> cat /data/didle/boot.pid` holds a pid AND a start time (new format; U exact layout, read `cmd/didleboot/dev.go`), and `docker exec <c> /opt/didle/boot check-now` does not answer "pid N is not the boot shim". A `dev-update.sh --to <c>` of any build then answers `UPDATED`.
5. Knobs: `docker exec <c> /data/didle/current/bin/d2bot ops status --why` shows the same overrides as before; `docker logs --tail 200 <c>` has no `saved tuning` error.
6. Wait for the hero to be back in town before starting the next container.

### If a container loops (the 11:44 canary failure, V from the task text)
Symptom: the container restarts or the shim exits at once with a second-shim or pid message while `/data/didle/boot.pid` holds a stale pid. Fix with a helper container on the volume (the volume name is in `docker inspect -f '{{range .Mounts}}{{.Name}}{{end}}' <c>`; the container may be stopped first with `docker stop <c>`):
```
docker run --rm --entrypoint rm -v <volume>:/data d2dbot:devp31 -f /data/didle/boot.pid
docker start <c>
```
(use the image the container runs; the image has no `sh`-free guarantee, `rm` is in the Debian base, U.) Volumes: followers `d2play-20261128-<n>-data`, canary `d2play-data`, Questy `d2play-q-data`. NEVER remove or prune a data volume.

Full rollback of one container: `~/<dir>/up.sh d2dbot:devp30`. The volume keeps working with the old shim (the old build ignores the new pid file format only if it reads it as a pid, U: after a rollback also run the `rm -f /data/didle/boot.pid` helper above).

## (c) "Release carries it": not applicable
The answer is NOT "the release carries it", so there is no release number that first contains the shim fix, and no sandbox runs it yet: all six run the old shim (V, sha256 above). The current releases in the volumes (e.g. the `0.0.2611281...` series) carry the bot only. Until the image is rebuilt and each container recreated, `dev-update` and autodeploy leave the shim, and the stale `boot.pid` hazard, untouched.

## Not done / U
Image build and `tools/imgbuild.sh save` path not run; which container is the canary; the exact new `boot.pid` layout and old-shim behaviour on it after a rollback; `rm` availability in the image entrypoint override.
