# Sandbox roll to the line didle-line-20261209 (plan, 2026-12-10)

> status: PLAN, nothing rolled (card sandboxroll, 2026-12-10). Docs only: no container, image, compose file or pointer was touched while writing this; every read of the worker host below was read-only (`docker ps`, `docker inspect`, `docker images`, `ls`, `cat`, `sha256sum`). Cadence rule: [fork-sync-cadence.md](fork-sync-cadence.md) rule 6 (sandboxes rolled one at a time in the night window, previous image kept for rollback). Procedure template: [../probes/image-rollout4-2026-11-29.md](../probes/image-rollout4-2026-11-29.md) and [../probes/image-rollout3-2026-11-29.md](../probes/image-rollout3-2026-11-29.md). Tags: V = verified by a command on 2026-12-10 (said which), S = read in a doc, U = unverified. Steps marked OWNER need the owner's own go or hands.

> Superseded in part 2027-01-01 (owner): open all day (fork-sync-cadence.md rule 6); the window, 'one container per night' and the O1 go are history. This plan was never executed (the line `didle-line-20261209` is three rebases old; UNVERIFIED that no roll happened on the host). Still the owner's: O3, O4, O6.

## 1. Goal and why it matters

Roll the d2d of the sandbox containers from the line `didle/rebase-20261130` (image `d2dbot:devp30w`, d2d sha256 prefix `6a0e3d85`) to the shipped line `didle-line-20261209`, commit `e882f88bd` (S: `release/fork-pins.json` names tag `didle-line-20261209` and commit `e882f88bd1ee578dd1b92091306db8591ea0c9a7`). Two payoffs:

- The sandboxes run the same engine the friends pack pins (S, fork-pins), so a sandbox result stops being evidence about an older engine.
- `cain.scroll.sandbox` (a Proving Ground row with `build: sandbox`, `needs: sandbox-d2d-binary`, S `tools/provingground/scenarios/cain.json`) is BLOCKED while `D2D_BIN_SANDBOX` is unset (V: `cmd/d2scenario/run.go` reads it and refuses without it). The nightly quarantines the row for exactly that reason and says the build "lives in the friend sandbox container, which the nightly never touches" (S: the comment in the ops repo `tools/pg-nightly.sh`, key `sandbox_untouched` in `nightly.json`).

## 2. How the sandbox containers are built and run today (V, 2026-12-10, worker host, read-only)

| Fact | Value |
|---|---|
| Running (docker ps) | `d2play-20261108` (Doofer, Paladin, the canary, alias `doofer`), `d2play-20261125q` (Questy, quest sandbox, `questy`), `d2play-20261128-sorc` (Sorbox, Sorceress, `sorc`). All `Up`, healthy |
| Stopped (labctl) | `d2play-20261128-necro`, `-pal2`, `-pal19` (exited 2 days before this note; not part of the roll, see 5.7) |
| Image of every running one | `d2dbot:devp30w`, id `375574e1cc1f` (V `docker inspect`) |
| Where the d2d is | baked INTO the image at `/opt/d2d/d2d`; in the image it has sha256 `6a0e3d85afb07227...` (V `docker run --rm --entrypoint sha256sum d2dbot:devp30w /opt/d2d/d2d`). The container never reads the host's `d2d.current`; so a sandbox changes its d2d only by a new image tag (S `docs/audits/lab-binary-pins-2026-12-08.md` in the ops repo; V by the sha above) |
| Process tree | `tini -> /opt/didle/boot --launcher /opt/d2lod/entrypoint.sh tester`, `DIDLE_DEV=1` (V image config) |
| Bot version | NOT the image's: each container self-updates its bot from the dev feed (`D2BOT_UPDATE_URL`, check `manual`, `dev-update.sh`), so a d2d roll changes the engine only (S [../dev-update.md](../dev-update.md); the 2026-12-07 audit saw dev releases `0.0.2612...` in all six) |
| Data | named volume `/data` per container (saves, goals, ledger, savebackups) plus the lab game data read-only at `/game`. Never delete a volume |
| Compose | one directory per sandbox on the worker host: `play-20261128-sorc` (V: `compose.yml`, `up.sh`, `README.md`), `play-q-20261125` (V: `compose.yml` plus overrides `override dev feed iv/iv3 sup op palfeed cpu2`, `up.sh`). Both `up.sh` take the image as `$1` and default to `d2dbot:devp30` (NOT `devp30w`: always pass the tag) |
| Canary's compose | docker labels name `play-build-20261108/{compose,override,dev,feed,iv/iv3,sup,op,palfeed,cpu2,pprof2}.yml` but `ls ~/play-build-20261108` fails on the worker host (V, 2026-12-10). `play-backup-20261108` and `play-archive-20261108` exist. U: where the canary is recreated from today; step 5.2 resolves it before the canary is touched |
| Image build | `tools/dev-update-host.sh --url http://127.0.0.1:18899 --image d2dbot:<tag> --d2d <binary> --src <bot tree> --stamp <short>` (legacy builder, nice 19, about 30 s); `--d2d` is the prebuilt d2d baked in with the shim and the bot (S rollout 4, S the ops repo `docs/audits/lab-binary-pins-2026-12-08.md`) |
| Registry | the lab registry lists each `d2play-*` container as a docker service on the worker host |

"The friend sandbox container" in the nightly comment is U as to which of the three: no doc names one container as "the friend's". This plan treats all three `d2play-*` containers as the friend sandbox set (the owner's), and the shipped build the cain row needs as "the d2d the sandboxes run". If the owner means one container, say so before step 5.

## 3. The artifact to roll to (V, 2026-12-10)

- Binary: `~/d2d-lab/fork/bin/d2d.line20261209-e882f88b-linuxbuild` on the worker host, 19980752 bytes, sha256 `a176430d25274ac4c25e217487b42dc084632654c10d268bfd80c5e6947d294a` (V `sha256sum` equals the `.txt` note beside it and the ops audit).
- Built from `didle/line-20261209` tag `didle-line-20261209`, commit `e882f88b`, in the linux build container with `build-fork.sh` (ref `line20261209`, Release, tests off); the note says "Not switched in anywhere" (V `.txt` beside the binary).
- Verify record (ops repo `docs/audits/line20261209-build-verify-2026-12-10.md`, S, read today): sha recomputed, oracle `remade` 5000/5000, `items` 9994/9995 and `rareask` 4993/5000 (both the known floors), 44 further cells all rc 0, headless `smoke_d2d` OK. NOT done there (its own words): unit tests, the other python verb tests, any live smoke on a hidden instance, the remaining ~177 oracle cells. Its verdict: "switch OK", the live smoke is the open step.
- The binary prints `0.0.0-unknown`, so identity is the sha and the ref, never `--version`.

## 4. Gates before the first container (the coordinator or a worker agent; no owner needed)

All offline or hidden-slot, nice 19. A failed gate stops the roll and goes in the round doc.

1. Runbook section 4 items 4 to 6 of the ops fork rebase runbook, on THIS binary (the verify audit did not run them): upstream ctest against a pure-upstream baseline (known baseline failures: `test_mpq`, `test_outdoor`, `item_create_identified_d2d`, `coop_d2d`, `touch_controls_d2d`, `paygold_d2d` flake; S rollout 3), the bot's real-d2d suite in a headless slot (`D2D_AGENT=<agent> tools/d2dslot.sh run -- realtest.sh`), one fight row and one vendor row of the Proving Ground with `PG_D2D_BIN=<binary>`. Mechanics only; the fight row was a fragile gate in rollout 4 (waived by the coordinator then).
2. Build the image under `tools/agentrun.sh`: `tools/dev-update-host.sh --url http://127.0.0.1:18899 --image d2dbot:devp31 --d2d ~/d2d-lab/fork/bin/d2d.line20261209-e882f88b-linuxbuild --src <tree of main> --stamp <short>`. The tag `devp31` is taken: use the next free `d2dbot:devpN` (check the repo docs and `docker images d2dbot`; image-rollout-2026-11-28.md:8, fork-rebase-20261128.md:26, fork-flip-2026-12-09.md:72). Never reuse a tag.
3. Step-0 checks inside the image (rollout 3 and 4): `docker run --rm --entrypoint sha256sum d2dbot:devp31 /opt/d2d/d2d` prints `a176430d...`; `--entrypoint /opt/d2d/d2d ... --version` rc 0; `ldd /opt/d2d/d2d` shows 0 `not found` (the image has glibc 2.43; a host-built binary needs `GLIBC_2.44` and fails, so only the `-linuxbuild` file is allowed); a throwaway 60 s headless run (`--network none --cpus 1 --memory 2g`, lab data read-only, tmp HOME, `--headless --no-video --no-save --start-screen ingame --item-verbs --vault-verbs --vault-pay`, `timeout 60`) with no glibc, `not found`, fatal or segfault line (a single `MAIN STUCK ... render` line under load is a known startup stall, S rollout 4).
4. `docker images d2dbot` still holds `devp30w` (the rollback) and `devp30v` (the one before). Do not prune either.
5. A live smoke on a hidden instance (the one step the verify audit left open) is optional by user decision 2026-12-05 ("scripted or headless proof is enough"); if a hidden slot is free, run `tests/smoke_d2d.py` headlessly against the binary again instead.

## 5. The roll (one container at a time, night window)

Window: any hour (owner 2027-01-01; the 23:00 to 07:00 window is superseded). One container at a time, with a clean 30-minute watch between them. Each step runs under `flock ~/.cache/d2-mergeq/autodeploy.lock` (S rollout 3), so autodeploy cannot recreate a container at the same moment.

OWNER: approves the roll as a whole before 5.1 (the sandboxes are the owner's; cadence rule 6 says the rebase and switch are standing, but the ops runbook section 5 still asks for "the owner's go" at the rollout, so ask once, as a popup, and record the answer in the round doc). The owner also decides 5.2 (the canary) and 5.8 (the friend pack).

Order and why:

1. `d2play-20261128-sorc` first: highest-risk-tolerance (a second-string Sorceress, clvl 17, noisy per the 2026-12-07 audit) and the same first container rollouts 3 and 4 used (S).
2. `d2play-20261125q` second (Questy, quest-flow tester). OWNER decides its timing: it is mid `sisters_burial`, which has been a stall candidate; a d2d change here also changes how that stall is read.
3. `d2play-20261108` last (Doofer, the canary: 3-week history, `cheats.jsonl` ledger, the only one the flip tooling treats as canary). OWNER go for this one specifically, and first resolve where its compose lives (section 2: `play-build-20261108` is missing, V). Do not recreate it from `play-backup-20261108` or `play-archive-20261108` without reading them (U what they hold).

Per container (the same four moves as rollouts 3 and 4, S):

a. `prep.sh`-style safety copy: copy the live volume's `savebackups` and the character files to `~/d2play-rescue-<name>-<timestamp>/` on the worker host (V that a rescue dir pattern exists in rollout 3, U the script's current location); also copy the compose directory to `bak-<tag>` (as devp27 and devp30 did). Never print tokens or the update key.
b. Baseline before: `check.sh` (health, restart count, shim and d2d sha, clvl and xp from the `.d2s`, ERROR lines since start, `SAVE FAILED` total, `d2bot ops status --why`). Do not start while the hero is mid-fight or in a quest step that is hard to resume; prefer the hero in town.
c. Recreate with the new tag only: `sh up.sh d2dbot:devp31` in that sandbox's compose directory (the canary: its real recreate path from 5.2). The volume, the game mount, the tuning and the dev-feed overlays stay. Record the new container id.
d. Watch 30 minutes with `check.sh` at about 2, 10, 20 and 30 minutes: healthy, restarts 0, no new ERROR, hero progressing, `SAVE FAILED` unchanged, `docker exec <name> sha256sum /opt/d2d/d2d` equals `a176430d...` (V this check form: the 2026-12-07 audit used `docker exec` reads), bot release unchanged by the roll.

Stop and roll back on the first breach (section 7); do not continue to the next container that night.

## 6. Verification, including `cain.scroll.sandbox`

1. Per container, after 5d: `docker inspect <name> --format '{{.Config.Image}}'` is `d2dbot:devp31`; the in-container sha equals `a176430d...`; `labctl status` row healthy.
2. After the first container is clean, stage the build the scenario needs. This needs no container: the scenario reads a binary PATH. Copy the same file to a stable name on the worker host (for example `~/d2d-lab/sandbox/d2d.sandbox`, U path choice) and compare its sha to `a176430d...`. Do not point `D2D_BIN_SANDBOX` into a container.
3. Run the row (a heavy lab run: any hour, hidden slot, nice 19): `D2D_BIN_SANDBOX=<that path> tools/provingground/run.sh -id cain.scroll.sandbox -class Paladin -seed 11 -parallel 1` (command shape from the other rows in `docs/process/proving-ground.md`; U that it runs as written: the row has been BLOCKED every night since 2026-12-04 and never produced a verdict). The result is GREEN, RED or BLOCKED, with `writes after start: 0`; the row's setup class is `cheated` in the ledger until the lane-lab tag card lands (read it as generated or impossible per the realism check; CHEATED split, decisions.md 2027-01-01). A RED here is a finding about the shipped engine on the Search for Cain tree stall (the row's note), not a rollback reason by itself.
4. Only then let the nightly run it: export `PG_NIGHTLY_QUARANTINED=""` and the staged `D2D_BIN_SANDBOX` for the nightly unit (the ops repo `tools/pg-nightly.sh`, a one-line change owned by the ops repo; OWNER or the coordinator decides).
5. After ALL containers run clean for a day: in ONE ops commit set `tools/fork/current-line` to the line branch (`didle/line-20261209`), regenerate `carried.txt` (`queue.py gen`) and add the rollout note (S runbook section 5). Until then the drift check keeps measuring the old line, as the file's own comment says.

## 7. Rollback

- Per container, at any point before the next one starts: `sh up.sh d2dbot:devp30w` in that sandbox's compose directory (the canary: its real path). `devp30w` stays loaded; `devp30v` is the second fallback. The volume was never touched by the roll, so no restore is needed; if a save looks damaged, restore from the 5a rescue copy (stop the container first) and tell the owner before doing it.
- Triggers: unhealthy or a restart in the 30-minute watch, a new ERROR class in `bot.log`, `SAVE FAILED` rising, the hero stuck where the old line progressed, or a d2d crash line. After a rollback record the sha, the log lines and which container, and stop the roll until the cause is read.
- A stray after-effect: the dev-feed bot release is independent of the roll and is not rolled back by `up.sh`; if the bot was also updated during the watch, say so in the record so a bot change is not blamed on the engine.
- Keep `d2dbot:devp31` and `devp30w` both until the new one has run clean for a day on all three; delete neither.

## 8. Owner steps (collected)

| # | Step | Why the owner |
|---|---|---|
| O1 | (waived 2027-01-01: rebase and switch are a standing rule, no per-roll go) | history |
| O2 | Confirm which containers count as "the friend sandbox" (all three, or one) | no doc names it (section 2, U) |
| O3 | Timing for Questy (mid quest step) and the canary (3-week history) | their loss cost is the highest |
| O4 | Where the canary's compose lives now | `play-build-20261108` is gone from the host (V) |
| O5 | Whether the stopped three (`necro`, `pal2`, `pal19`) stay stopped | they are not rolled; starting one with `up.sh` and no tag would give it `devp30` (the default), not the new image |
| O6 | The friend PACK (what real friends install) is not changed by this plan; its release goes through the signed update path and its own GitHub and tag steps, which stay the owner's (AGENTS.md: tags and releases) | out of scope here, named so nobody assumes the sandbox roll ships it |

## 9. Open questions and unknowns

- Outcome: not executed as far as this repo shows (UNVERIFIED on the host); the plan is three weeks old and the line it names is three rebases old.

- U: no live smoke of the line on a hidden instance; the verify audit left it open and the gates in section 4 do not close it fully.
- U: `devp31` is a proposed tag; `up.sh` defaults (`devp30`) in the three compose directories are stale and are not edited by this plan (they are host files, not repo files).
- U: `cain.scroll.sandbox` has never produced a verdict; expect a first run to need a scenario fix (the row's note says it was written for devp12).
- Not done here by design: no image built, no container recreated, no `current-line` or `pg-nightly.sh` change, no `D2D_BIN_SANDBOX` export.
