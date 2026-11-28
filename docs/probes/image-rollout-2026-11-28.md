# Sandbox image rollout: boot-shim fix and atomic-save d2d, 2026-11-28

> status: IN PROGRESS (agent/imgroll). Owner-approved rollout (2026-11-28: followers first, then the rest, one at a time, 30 minutes each, canary next, Questy last, only if nothing regresses). Tags: V = verified by a command on the sandbox host (said which), S = read in a doc, U = unverified.

## What changed against the brief (read first)

1. **The d2d binary.** The brief named `d2d.lab-atomicsave` (fork commit `69e8e62a7`, built on `didle/directequip-20261125`, the devp29 round). The sandboxes do NOT run that round: every container's `/opt/d2d/d2d` has sha256 prefix `fb37a805851746cd` (V, `docker exec <c> sha256sum`), the devp30 binary built from `didle/rebase-20261125` tip `418eb931` (S, [sandbox-devp30.md](../process/sandbox-devp30.md)), which carries 294 upstream commits more. Shipping `d2d.lab-atomicsave` would have rolled the engine back by those commits. So, as [fork-atomic-save-2026-11-28.md](fork-atomic-save-2026-11-28.md) prescribes for this case ("if it is not the devp29 round, cherry-pick onto that round's branch first"), `69e8e62a7` was cherry-picked onto `418eb931`: new private fork branch `didle/atomic-save-devp30-20261128`, commit `568900934`, clean pick, pushed the same day (V: `git ls-remote` printed it).
2. **The tag.** The fork number 31 is already taken (`devp31` = round `didle/rebase-20261128`, tip `df517276`, binary on the worker host; V `git log -1 devp31`), and `fork-rebase-builder.sh image` for that round would write `d2dbot:devp31`. To keep our rollback image from being overwritten the image is tagged **`d2dbot:devp30s`** (devp30 round + shim + save fix). The fork build used the lab-only ref number 9031.
3. **The image build path.** The NAS image key (`nas-img`) answers `Permission denied (publickey)` from the worker host, where this run happened (V, `ssh nas-img list`; the key's `from=` allows only the head box, so this is expected there, and the head box was not tried), so the image was built with docker on the sandbox host by `tools/dev-update-host.sh --image` (the same script and Dockerfile the NAS path runs; legacy builder, nice 19) from a copy of this branch's tree. Someone with the NAS root key should look at the restricted key (U: the `from=` address may have changed).
4. **Autodeploy** fails on every run today with `follower d2play-20261125q is the canary or on the never list` (V, `journalctl --user -u d2-autodeploy.service`), so it deployed nothing during the rollout. Not changed here; the follower list needs Questy removed (coordinator).

## Build (V)

| Item | Value |
|---|---|
| d2d | `fork-rebase-builder.sh build didle/atomic-save-devp30-20261128` with `FORK_DEVP=9031 JOBS=3`: rc 0 in 472 s; `d2d.devp9031-56890093-linuxbuild`, 18182040 bytes, sha256 `4be8fb23864324b0...` |
| Fork tests (builder, `fork-rebase-builder.sh test`) | rc 0: `save_atomic_d2d`, `smoke_d2d`, `devp29_d2d`, `lab_verbs_d2d`, `item_verbs_d2d`, `vault_verbs_d2d`, `merc_verbs_d2d`, `item_colour_d2d`, `labels_d2d`, `cursor_verb_d2d`, `overlay_d2d` |
| Shim | `cmd/didleboot` of main `7caa264d2` (holds `31f23ba6e` robust boot.pid guard); in the image sha256 `e5b85eb500ea743b...`, equal to a rebuild with the context flags (`CGO_ENABLED=0 go build -trimpath ./cmd/didleboot`, V). Old shim `3c5a4725814893c6`. |
| Image | `d2dbot:devp30s`, id `96f28b16943d`, `/opt/d2d/d2d` = `4be8fb23864324b0...` (V `docker run --rm --entrypoint sha256sum`) |
| Throwaway start | container `imgroll-smoke-devp30s`, tmpfs `/data` (no volume), ports 8991/8992 on localhost, seeded `wizard.json` for a fresh hero Smoky: healthy, base bot played, `boot.pid` in the new format `pid starttime`, a second `boot` refused with `another boot shim is already running`, `docker stop` exit 0, no ERROR or SAVE FAILED line; removed. No `.d2s` was written before the stop (U for the save path there). |

## Per container

Steps for each: `prep.sh` (safety copy of the newest valid savebackup, its side files, the live `.d2s` and `tuning.json` to `~/d2play-rescue-<name>-<ts>/` on the sandbox host; record image, id, restarts, release), wait up to 3 minutes for a town area, `<dir>/up.sh d2dbot:devp30s`, checks at about 2, 10, 20 and 30 minutes: health and restarts, shim and d2d sha, `boot.pid` format, release unchanged, clvl and xp rising, `ERROR` lines in `bot.log` and in `docker logs` since the recreate, `SAVE FAILED` lines, `d2bot ops save check` valid, newest savebackup moving, `d2bot ops status --why` answering.

| Container | Old image | Recreated (UTC) | Rescue copy | Result |
|---|---|---|---|---|
| d2play-20261128-sorc | devp30 | 19:00:41 | `~/d2play-rescue-20261128-sorc-20261128T185706Z` | CLEAN at 28 min (V): healthy, restarts 0 (was 2 on the old container), shim `e5b85eb5`, d2d `4be8fb23`, `boot.pid` = `7 18381258` (pid and start time), release `0.0.261128140322` unchanged, xp 37082 -> 39327 (continuous across the recreate, clvl 8), 0 ERROR in `bot.log` and `docker logs`, 0 SAVE FAILED, save check valid, savebackups written at 19:15 and 19:18, status answers. Save path of the new d2d seen: at 19:18 the `.d2s` was replaced and `.d2s.bak` became the previous whole save (before: one `.bak` from 14:15, the old first-save-only rule). |
| d2play-20261128-necro | devp30 | 19:32:10 | `~/d2play-rescue-20261128-necro-20261128T192857Z` | CLEAN at 30 min (V): healthy, restarts 0, shim and d2d new, `boot.pid` `7 18570167`, release `0.0.261128140343` unchanged, clvl 9, xp 47918 -> 50112, 0 ERROR, 0 SAVE FAILED, save check valid, savebackups at 19:37, 19:39, 19:59, status answers. `.d2s` and `.d2s.bak` differ (other inode, 33 ms older, byte 13 differs): the bot saves twice in a row and the `.bak` is the first of the two. |
| d2play-20261128-pal2 | devp30 | 20:05:31 | `~/d2play-rescue-20261128-pal2-20261128T200217Z` | CLEAN at 30 min (V): healthy, restarts 0, shim and d2d new, `boot.pid` `7 18770277`, release `0.0.261128140350` unchanged, clvl 9 -> 10, xp 57097 -> 59590, 0 ERROR, 0 SAVE FAILED, save check valid, savebackups at 20:05 and 20:23, `.bak` rotating (20:33), status answers. |
| d2play-20261128-pal19 | devp30 | 20:42:05 | `~/d2play-rescue-20261128-pal19-20261128T203846Z` (made by hand, see note) | CLEAN at 30 min (V): healthy, restarts 0, shim and d2d new, `boot.pid` `7 18989692`, release `0.0.261128161219` unchanged, clvl 19, xp 510138 -> 514523, 0 ERROR, 0 SAVE FAILED, `.bak` rotating (21:06), status answers. Save check valid, run with a `d2bot` built from this branch on copies of the save and backup folders (see note). |

Note on pal19 (pre-existing, not caused by the image, V): its release `0.0.261128161219` has no `ops save check` verb (the call prints the usage) and writes no save backups at all (no `save backup: written` line in `bot.log`; the only set in `savebackups/` is the clone seed from 15:47, before and after the recreate). The other five write backups every few minutes. Whoever owns pal19 should bring it to the canary's release line.

## Rollback (per container)

`~/<dir>/up.sh d2dbot:devp30`, then if it loops on `another boot shim`: `docker stop <c>`, `docker run --rm --entrypoint rm -v <volume>:/data d2dbot:devp30 -f /data/didle/boot.pid`, `docker start <c>`. The hero is in the volume; the rescue folder holds the last valid save.
