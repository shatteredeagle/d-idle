# Night 2026-12-11 command sheet (window 23:00 to 07:00 EST, night of 12-11 to 12-12)

> status: prepared from dry runs on 2026-12-11 about 10:00 EST, nothing was started. Runbook: `docs/process/night-runbook-2026-12-10.md`; plan: `docs/process/next-night-plan-2026-12-11.md`. Tags: V = seen in a dry run or file today, U = unverified.

Owner decisions (2026-12-11): merge w-brcount first; 3 drain slots plus the Linux stand-in soak on the worker host plus one Mac soak; a PARTIAL G1 (3 Sorceress rows) is accepted; both nightly timers stop at about 21:00.

Run everything from the night worktree `~/code/d2lod-wt/nightrun` (V: detached, 57 commits behind origin/main on 12-11 morning; `pin` advances it). `night.sh` defaults `NIGHT_WT` to `main-night`, so export it once per shell:

    cd ~/code/d2lod-wt/nightrun && export NIGHT_WT=$PWD

## Before 21:00: gates

    git -C ~/code/d2lod-bot fetch origin -q; git -C ~/code/d2lod-bot merge-base --is-ancestor eaecc7f01 origin/main && echo merged   # must print merged (V: not merged at 10:00)
    tools/mergeq.sh list            # #2914 (w-brcount) done; no preflight running at 23:00
    labrun hosts                    # worker host load (V: 36 at 10:00 with daytime agents; pin refuses above 32)

## 21:00 stop the nightly timers

    systemctl --user stop d2-pg-nightly.timer d2-nightly-race.timer
    systemctl --user is-active d2-pg-nightly.timer d2-nightly-race.timer      # both: inactive (V: both active now)
    systemctl --user list-units --state=running 'd2-*'                        # a service already running is not stopped by the timer stop; wait or ask
    tools/agentreap.sh --list | grep alive                                    # report others' jobs, do not reap them

Housekeeping (V: last night's folders are still there; 8 GB, 81 GB free): move them so tonight's seeds 6110..6112 start clean and morning.sh only sees tonight.

    mkdir -p ~/.cache/andyrecert/sum-1211-killed && mv ~/.cache/andyrecert/sum/level.* ~/.cache/andyrecert/sum-1211-killed/
    mv ~/.cache/linuxsoak5/run-E ~/.cache/linuxsoak5/run-E-1211   # launch.sh rebuilds run-E; the old out/ must not be reused (V: run-E/out holds last night's samples.log)

## 22:30 pin (engine and config)

    tools/night.sh status
    tools/night.sh pin --dry         # V today: fetch ok; would check config hash bfaf8094fdc6; would record origin/main (a16d7dab0 at 10:00; changes by then)
    tools/night.sh pin               # refuses above 2 load per core; writes ~/.cache/tick/night-engine-commit.txt
    cat ~/.cache/tick/night-engine-commit.txt; git -C "$NIGHT_WT" log --oneline -3; git -C "$NIGHT_WT" merge-base --is-ancestor eaecc7f01 HEAD && echo has-w-brcount

Expect: config hash `bfaf8094fdc6` ok (else STOP, do not start), engine `d2d.line20261209-e882f88b-linuxbuild` already `d2d.current` (V: `night.sh status`), HEAD contains w-brcount. The old note value (`f2da05a42`) is stale until `pin` rewrites it (the soak step refuses on a mismatch).

## 22:45 engine flip (expected no-op)

    tools/night.sh flip --dry        # V: "already on the shipped build" when d2d.current is e882f88b
    # rollback if a run does not start: cd ~/d2d-lab/fork/bin && ln -sfn d2d.rebase-20261208-e1c33aac-linuxbuild d2d.current

## 22:50 Linux stand-in soak (arm early; it waits for START_AT)

    tools/night.sh soak --dry
    START_AT=23:00 tools/night.sh soak --go    # agent linuxsoak5w ttl 86400; launch.sh waits for 23:00 EST, then macsoak 8 h, agent linuxsoak5e ttl 29400 (ends about 07:00..07:10)

U: `START_AT` reaches `launch.sh` through the environment (agentrun inherits it); the default 00:00 would start it an hour late. Note the soak is still the 0.1.6 rc bundle (tag 1767faa24, `launch.sh`), not a new bundle: confirm that is wanted.

## 22:55 Mac soak (one run)

On the Mac through its labrun host (name in `MAC_LABRUN_HOST`, not in the repo): start the 8 h bundle soak with `tools/macsoak.sh` at 23:00 (U: exact bundle path and run name are the macdeploy owner's; the old run-F/run-G folders are finished). Check its h1 sample at about 00:10.

## 23:00 drain, 3 slots

Do NOT rely on `night.sh drain` alone: `andyrecert.sh` default window is 00:00 to 08:30 and cannot cross midnight (`window_epochs` takes `today 23:00` and `today 07:00`, so end < start; V: read from the script). Give it the end epoch directly:

    export ANDY_SLOTS=3 ANDY_END_EPOCH=$(TZ=EST5 date -d 'tomorrow 07:00' +%s) ANDY_NEED_SORC=470
    tools/night.sh drain --dry       # V today with ANDY_SLOTS=3: engine e882f88b, seeds 6110, 6111 and a repeat of 6110 (dry race, no claim kept); at 23:00 expect 6110, 6111, 6112 and "480 min left"
    tools/night.sh drain --go        # agent andyrecert, ttl 31000 s (516 min); each slot is `nice 19` and killed at the end epoch

Why `ANDY_NEED_SORC=470`: a Sorceress slot needs 490 min by default and 23:00 to 07:00 is 480 min, so without the override no slot starts (V: `andyrecert.sh` `need` check). Even so a slot cut at 07:00 gets `ttl window end, not a try` (last night's six slots ran 507 min of wall and none finished). DECISION FOR THE OWNER: end the drain at 07:30 (`date -d 'tomorrow 07:30'`) or accept that a seed cut at 07:00 is no G1 row.

Run 3 slots only (plan section 2: load 16 to 22 with the soak; stay under 32; a 4th slot only if load1 stays under 24 after an hour, and not after 23:20).

## During the night

    tools/night.sh status            # 23:30, 01:00, 04:00: load (limit 32), registered agents, soak dirs
    # soak gate table checks at h1, h4, h6, h8 (docs/process/soak-gates.md); do not agentreap andyrecert, linuxsoak5w or linuxsoak5e

## 06:30 morning check

    cd ~/code/d2lod-wt/nightrun && tools/morning.sh

U: `morning.sh` was written for the 0.1.7 morning: its Mac line expects `~/macsoak-0.1.6/run-G` and `MAC_LABRUN_HOST`, its next-step text names run G, and the timer line only reads `is-active`. Override for tonight: `MAC_LABRUN_HOST=<mac> MORNING_MAC_CMD='<same command with tonight's run folder>' tools/morning.sh`. The soak line reads `~/.cache/linuxsoak5/run-E/out/samples.log` (right again after the rename above, 48 samples expected).

Look for: slots alive 0 or the drain still running to 07:00; per seed RUN.txt `rc` (a finished try) or `ttl window end, not a try`; `boss_killed` KILL or MISS per seed; the soak verdict line (8 criteria; last night 8-tripwires failed at h6); Mac samples N of 48; `mergeq failed` empty. Then, once the drain is over:

    systemctl --user start d2-pg-nightly.timer d2-nightly-race.timer
    python3 -I tools/provingground/andyrecert.py report --ledger <ledger.jsonl> --write docs/probes/andariel-table-e882f88b-2026-12-12.md   # G1 PARTIAL (3 Sorceress rows)

Nothing in this sheet kills a run. To stop one by hand: `tools/agentreap.sh andyrecert` or `tools/agentreap.sh linuxsoak5w`.
