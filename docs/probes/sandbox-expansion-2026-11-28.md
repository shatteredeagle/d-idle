# Sandbox expansion, 2026-11-28 (survey and first new sandboxes)

> status: record (agent sandboxes). Owner request 2026-11-28: as many play sandboxes as run RELIABLY, to speed up dark-ledger proof. Tags: V = read-only command on the worker host today or read in code, S = an older doc, U = unverified. Doofer (`d2play-20261108`) and Questy (`d2play-20261125q`) were only read, never changed.

## 1. What one sandbox costs (V, 2026-11-28 about 14:00Z)

| | Doofer (canary) | Questy (quest sandbox) |
|---|---|---|
| CPU, `docker stats` samples | 0.28 to 0.35 core | 0.28 to 0.95 core (spikes) |
| CPU, cgroup `usage_usec` over the 14 min since its start | about 0.4 core | - |
| Memory | 1.1 GiB of a 3 GiB limit | 0.65 to 0.74 GiB |
| Volume (`docker system df -v`) | 262 MB after 20 days | 218 MB after 3 days |
| of which `didle/` (two bot releases) | 167 MB | 158 MB |
| of which `instances/main/logs` | 65 MB | 46 MB |
| Limits | cpus 3, mem 3 GiB, restart unless-stopped, image healthcheck (`d2dping ping`, 30 s), cap_drop ALL, no-new-privileges | same |
| docker log driver | json-file with NO max-size (the NUL-damaged log of docs/ops/logs.md) | same |

Planning number: one sandbox = 1 core (peaks near 1, mean about 0.4) and 1.5 GiB RAM.

Disk growth per sandbox, steady state (V from the code paths, U for the long run): `bot.log` rotates at 20 MiB x 6 (120 MiB cap, docs/ops/logs.md; Doofer writes about 20 MiB per 4 to 6 h, so it reaches the cap in a day); d2d's `d2d.out` is rotated by the launcher; save backups keep 12 sets plus one per day for 7 days (docs/ops/save-backups.md, a set is tens of KB); two bot releases about 170 MB; incidents and journals a few MB. With a json-file `max-size 10m, max-file 3` the docker copy is capped at 30 MB. Total cap about 0.5 GB per sandbox; budget 1 GB each. No extra rotation job is needed once the docker log option is set.

## 2. Host headroom (V, same time)

- 16 cores; `uptime` load 5.3 / 5.0 / 3.4; `top` 80 percent idle, 11 percent iowait.
- RAM 62 GiB: 3.6 GiB free, 42 GiB available (page cache 40 GiB); swap 15.9 GiB in use (other workloads; watch it).
- Root disk 1.8 T, 138 GB free (92 percent used). Other projects' volumes and old images hold far more than ours (sandbox-deploy-plan-2026-11-27 section 0); not touched.

Maximum sustainable count: the nightly lab window (23:00 to 07:00 EST: Proving Ground, up to 3 hidden instances, nightly race) needs about 8 cores on top of today's load. 16 cores minus about 5 of current load minus 8 of night reserve leaves 3 cores, so **5 sandboxes in total (3 new) is the conservative maximum**; 6 is possible if the night runs stay at 2 instances. RAM (7.5 GiB for 5) and disk (5 GB) are not the limit; CPU and the night window are. Re-check after a night with all five running (`docker stats --no-stream`, `uptime` at 01:00 EST).

## 3. Recipe (V: how Questy was made, ~/play-q-20261125 on the worker host)

- A compose project per sandbox: `compose.yml` (the tester compose of `deploy/d2d-container/compose.tester.yml`) plus override files (`override.yml` container name, hero, class, watch ports; `dev.yml` DEV update channel and key; `feed.yml` frame feed and `shm_size`; `iv/iv3.yml` item and vault verbs; `sup.yml` `D2BOT_SUPERVISE=1`; `op.yml` `D2BOT_OPERATOR=1`; `palfeed.yml` `D2_PALETTE_FEED=1`; `cpu2.yml` cpus 3), started by `up.sh` with the image `d2dbot:devp30`, the lab game folder bind-mounted read-only at `/game`, the named volume at `/data`.
- PORT RULE (play-nec test bed, V): the viewer and answer ports inside must equal the host ports; each sandbox takes its own pair (8891/8892 Doofer, 8911/8912 Questy).
- Hero: `wizard.json` with `"phase": "done"` and `wizard.env` (`D2D_NAME`, `D2D_CLASS` = d2d index from `cmd/d2dsetup/tables.json`, `D2BOT_GOALS=campaign:normal_act1`) are seeded in the volume, so the interactive setup wizard is skipped; the bot creates the level-1 hero itself on the first start. No save or memory write (provenance: fresh, uncheated).
- Bot release: the image carries a base release; `tools/dev-update.sh --commit <sha> --to <container>` brings the same signed DEV release as the canary.
- Tuning: the store `/data/instances/main/state/tuning.json` is read on every bot start (docs/probes/sandbox-deploy-plan-2026-11-27.md section 3).
- Tooling: flip and autoflip find sandboxes by alias in `tools/flip/sandboxes.json`; autodeploy (ops repo `tools/autodeploy.py`) knew exactly one canary (`AD_CANARY`) and one never-list (`AD_NEVER`).

New, ops repo branch `agent/sandboxes`: `tools/play-sandbox/new.sh` does all of the above in one standalone compose file and adds the hardening the old two lack: json-file `max-size 10m, max-file 3`, `pids_limit`, cpus 2 and mem 3 GiB, restart unless-stopped, the image healthcheck, no desktop window (d2d runs headless, `SDL_VIDEODRIVER=dummy`). It refuses an existing name, volume or port and the two protected containers, and never stops or removes anything.

## 4. Roster

Owner priority: Paladin, Sorceress, Necromancer first (existing reliable classes); Amazon, Barbarian, Druid, Assassin later.

| Container | Alias | Hero | Class | Ports | Role |
|---|---|---|---|---|---|
| d2play-20261108 | doofer | Doofer | Paladin | 8891/8892 | canary (unchanged) |
| d2play-20261125q | questy | Questy | Paladin | 8911/8912 | owner's quest sandbox (unchanged) |
| d2play-20261128-sorc | sorc | Sorbox | Sorceress | 8921/8922 | dark-ledger evidence, caster |
| d2play-20261128-necro | necro | Necbox | Necromancer | 8931/8932 | dark-ledger evidence, caster/summoner |
| d2play-20261128-pal2 | pal2 | Palbox | Paladin | 8941/8942 | second Paladin (new game, own RNG) |

Next when a night with five shows headroom: one of the new classes (Amazon first) at 8951/8952.

Tuning of the new ones: the canary's tuning store as of 2026-11-28, except `town.plan`, which had an open flip window on Doofer (value 4) and is set to 3, the value before that window. The trial rows that Doofer runs without a window (bot.diffReadyV2, combat.deliveryUpkeep, items.advisor) come along, so the new sandboxes add evidence for them.

## 5. Build log and status

See section 6 (filled after the build).
