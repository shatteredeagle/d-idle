# Clone sandbox pal19, 2026-11-28 (a copy of the canary's played Paladin)

> status: record (owner approval 2026-11-28). Tags: V = checked on the worker host today, S = an older doc, U = unverified. The canary `d2play-20261108` was only read (`docker exec ... cat/ls`, `d2bot ops save check`, `docker cp` out of it); nothing in it was changed.

Why: mid-game situations (clvl 19, Act 1 quests done up to Tools of the Trade, Andariel next) can be tested without a playthrough. The hero is a byte copy of a genuinely played save with zero setup writes, so the provenance rule allows behaviour evidence from it (docs/probes/test-characters.md row "Doofer (CLONE ...)").

| | |
|---|---|
| Container | `d2play-20261128-pal19`, alias `pal19` (tools/flip/sandboxes.json), role "clone of the canary Paladin" |
| Volume, dir | `d2play-20261128-pal19-data`; compose dir `~/play-20261128-pal19` on the worker host (compose.yml, up.sh, README.md) |
| Ports | viewer 8961, answer 8962 (same inside and outside) |
| Hero | Doofer, Paladin, clvl 19 (name stays: a d2s embeds it; container isolation makes two "Doofer"s harmless) |
| Release | the canary's commit `dbebd7d1f` (`tools/dev-update.sh --commit dbebd7d1f --to d2play-20261128-pal19`) |
| Tuning | the canary's store as of 16:10Z with `town.plan=3` (the canary's value 4 is an open flip window, as for sorc/necro/pal2) |
| Limits | cpus 2, mem 3 GiB, pids 1024, json-file log 10m x 3, restart unless-stopped, headless |

## What was copied and why (V)

Source: the newest VALID backup set in the canary's `state/savebackups/`, `Doofer.1795880860.*` (2026-11-28T15:47:40Z, 23 min old at copy time, so not mid-write; `d2bot ops save check` said `valid`; signature 0xaa55aa55, size field 1530 = length, checksum recomputed: ok; clvl byte 19, class Paladin). It was equal to the live save at that time.

| Copied | Reason |
|---|---|
| `Doofer.d2s .key .ma0 .ma1 .map` into `instances/main/d2d/config/d2d/save/`, plus the same set into `state/savebackups/` | the hero; the backup gives the startup repair a fallback |
| `instances/main/goals.json` | the goal manager's saved queue and hourly totals; without it the campaign goal and stats start over |
| `ledger.json` (survival), `deaths.json`, `deaths.jsonl`, `deaths.counters.json` | per-zone hardness and death history drive zone choice and the death gates |
| `state/quests/Doofer.quests.json`, `.audit.jsonl`, `.points.json`, `.points.audit.jsonl` | the quest board's runs, latches, auto flags (docs/questboard.md: per-hero file, not derived from the save) |
| `state/ladder/onboarding.json`, `unlocks-human.json`, `questhints-human.json` | so the page does not replay the first-run cards and hints of a level-1 hero |

Not copied: the vault (`/data/vaults`), the currency ledger and Hall (`state/currency`), proposals, decide, codex, bestiary, voice, away spool, incidents, logs, the archive. A fresh empty vault is fine (no doc says a hero needs its vault); the currency ledger belongs to that vault, so it starts empty too. Stash gold (268k) is in the save and came along.

Copy rule for JSON state: each file read twice 2 s apart by `docker cp`, kept only when both reads were equal, then parsed. The state is about 22 minutes newer than the save (goals totals include play after 15:47Z); harmless, the next hourly row corrects itself.

## Steps (exact)

1. Capacity (V 16:09Z): load1 4.95 (under 10), RAM available 37 GiB (strict free 10 GiB; the rest is page cache, same reading as docs/probes/sandbox-expansion-2026-11-28.md), root disk 134 GB free, five sandboxes at 0.2 to 0.45 core each.
2. Stage: `~/d2lod-clone/pal19-seed-1795880860/` on the worker host in the `/data` layout (files above), by `docker cp d2play-20261108:<path> ...`.
3. Create (ops repo, new `--seed DIR` option of `tools/play-sandbox/new.sh`, branch `agent/pal19`): `D2_WATCH_HOSTS=<watch hosts> tools/play-sandbox/new.sh --name d2play-20261128-pal19 --hero Doofer --class paladin --port 8961 --tuning-from d2play-20261108 --drop town.plan=3 --seed ~/d2lod-clone/pal19-seed-1795880860`. `--seed` refuses a dir without `<hero>.d2s` and untars the tree into the volume before `up`.
4. Release: `tools/dev-update.sh --serve start --ttl 900` (the release directory was down: `connection refused`), then `tools/dev-update.sh --commit dbebd7d1f --to d2play-20261128-pal19` -> `UPDATED ... 0.0.0 -> 0.0.261128161219 in 7s`. The base release ran for about 40 s with the copied tuning refused (as on sorc/necro/pal2) and did not play.
5. Check: the entrypoint loads an existing `<hero>.d2s` from the select screen instead of creating one (deploy/d2d-container/entrypoint.sh); the save folder kept the copied 1530-byte file; the first `zone entry` line said `clvl 19, life 195/275, merc alive`; `ops quest status` showed the canary's board (Den, Blood Raven, Cain, Countess done; Tools of the Trade in progress at `return_charsi`; Andariel available).

## Run (V)

21 minutes, 16:12Z to 16:33Z, release dbebd7d1f, no operator action:

| | start (16:12:30Z) | end (16:33:40Z) |
|---|---|---|
| container | healthy, restarts 0 | healthy, restarts 0 |
| clvl | 19 | 19 |
| kills / xp (tick totals carried from the canary's goals) | 25 330 / 472 535 | 25 632 / 477 619 (+302 kills, +5 084 xp) |
| deaths, chickens, ERROR lines, `creat*char` lines | - | 0, 0, 0, 0 |
| area | town (Rogue Encampment) | Tamoe Highland; 24 zone entries (Blood Moor through Outer Cloister and back) |
| CPU / RAM / volume | - | 0.58 core sample / 1.25 GiB of 3 / 87 MB |
| host | load1 4.95 | load1 5.46 |

Quest board: coherent with the canary. The clone retried Tools of the Trade (`to-barracks`) and parked it `gave_up` after 3 tries (`nav: no exit to that level: level 28 from 27`); the canary shows the same quest `blocked ... gave_up` (V read of its `ops quest status`). So the clone reproduces the canary's open Barracks problem, which makes it a test bed for that fix; it is not a fault of the cloning. U: the first save backup of the clone (written at a town arrival when the file changed) was not checked.

## Undo

The canary is untouched, so undo only concerns the clone: `docker rm -f d2play-20261128-pal19 && docker volume rm d2play-20261128-pal19-data` (owner's call: it deletes the clone hero), `rm -r ~/play-20261128-pal19 ~/d2lod-clone/pal19-seed-1795880860`, and drop the `pal19` row from tools/flip/sandboxes.json. Pause instead: `docker stop d2play-20261128-pal19`; start again with `sh ~/play-20261128-pal19/up.sh`.

Re-clone from a newer canary state: repeat steps 2 to 4 with a new name (new.sh refuses an existing container or volume by design).

## Open

- Autodeploy: to keep the clone on the canary's code, add it to the followers of the user unit `d2-autodeploy.service`: `Environment="AD_FOLLOWERS=d2play-20261128-sorc,d2play-20261128-necro,d2play-20261128-pal2,d2play-20261128-pal19"`, then `systemctl --user daemon-reload` (coordinator; not changed here). Until then it stays on `dbebd7d1f`.
- The release directory (`--serve`) has a TTL; any later `dev-update` needs `--serve start` first.
