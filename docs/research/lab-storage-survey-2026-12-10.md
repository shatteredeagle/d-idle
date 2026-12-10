# the lab host storage survey, 2026-12-10

> status: current survey; read-only except the cleanup logged in lab-storage-cleanup-log-2026-12-10.md. Sizes from `du -xs` with nice and ionice, ages from mtime (V: shell output on the lab host, 2026-12-10). Nothing here is a game fact.

## Summary

- Root disk: 56 GB free at survey start (97 percent). Another actor freed space during the run, so use the per-category figures below, not the df delta (see the log).
- The 14-day rule for ~/d2d-lab scratch hits almost nothing: the lab is about 12 days old, every scratch dir is younger than 14 days except two (0.10 GB, removed). A 7-day cut would free 33.2 GB (72 dirs): needs owner.
- /tmp is **tmpfs** (RAM, 32 GB), was 88 percent full: 22 GB of it is /tmp/claude-1000 (session dirs, left alone by instruction). Deleting /tmp files frees RAM, not root disk.
- Largest evidence/cache areas never touched: ~/.cache/earnedrun (30.9 GB), ~/.cache/d2-pg-nightly (15.4 GB), ~/labrun (9.0 GB), ~/.cache/tick (9.0 GB).

## Reclaimable, by category (GB)

| Category | Done in this run | Needs owner (candidate, not removed) |
|---|---|---|
| /tmp (tmpfs) | 4.05 (RAM) | /tmp/claude-1000 22.0 (excluded by rule) |
| ~/d2d-lab scratch >14d | 0.10 | 33.1 more if the cut is 7 days (72 dirs) |
| fork/bin engine builds >14d | 1.03 | 0.11 (10 builds referenced by tools/ scripts, kept) |
| fork/build-* trees >14d | 0 | 10.23 (209 dirs, regenerable, U) |
| fork/wt-* worktrees >14d | 0 | 2.81 clean and on a remote branch (75); 2.05 dirty or unpushed (34), owner must triage |
| slots/*/pg-pg-* run dirs | 0 | 6.25 older than 7 d (0.13 older than 14 d); 15.7 older than 3 d |
| d.idle worktrees (bot) | 0.35 (2) | 0.35 (grill-main, linuxsoak3-tag, clean+merged, maybe in use); 1.5 untracked provingground-out in 5 merged worktrees; etdata 1.9 (unregistered dir) |
| ops worktrees | 0 | 0.16 (37 clean+merged) |
| Go build cache | 14.3 | go module cache 3.4 (keep) |
| Trash | 0.0005 | 0.08 left (dirs unreadable, needs chmod) |
| ~/.cache evidence and run dirs | 0 | earnedrun 30.9, d2-pg-nightly tree 15.4, tick 9.0, linuxsoak3 4.6 and linuxsoak2 2.7 (not on the keep list), act*refresh 2.3, earned-snapshots 1.0, updatedrill 0.9, earneddeath 0.9 |
| ~/labrun, ~/.claude/projects | 0 | labrun 8.95 (not approved); transcripts 5.27 (size only) |

## 1. ~/d2d-lab top level (151 entries, 148.9 GB)

Keep list: data fork slots nightly hero-corpus splits-cold procs clips pr emu. In use by a running process (V: /proc cwd, cmdline, exe): data, procs, fork/wt-didle-rebase-20261208, fork/build-didle-rebase-20261208.

| path | GB | age d (dir / newest child) | status | decision |
|---|---|---|---|---|
| fork | 33.25 | 0 / 0 | keep | keep |
| slots | 18.88 | 4 / 0 | keep | keep |
| pr | 10.17 | 1 / 1 | keep | keep |
| phase2 | 8.61 | 1 / 0 | recent(<14d) | keep (recent) |
| pv3 | 7.51 | 10 / 10 | recent(<14d) | candidate if >=7d (owner) |
| pv | 6.06 | 10 / 10 | recent(<14d) | candidate if >=7d (owner) |
| stagedtier | 4.91 | 5 / 5 | recent(<14d) | keep (recent) |
| sorcheld | 4.43 | 6 / 6 | recent(<14d) | keep (recent) |
| sorcstr | 2.62 | 7 / 7 | recent(<14d) | candidate if >=7d (owner) |
| pv4 | 2.27 | 9 / 9 | recent(<14d) | candidate if >=7d (owner) |
| sweepnight | 2.26 | 5 / 5 | recent(<14d) | keep (recent) |
| arenagates | 1.97 | 5 / 5 | recent(<14d) | keep (recent) |
| regress1 | 1.97 | 4 / 4 | recent(<14d) | keep (recent) |
| clips | 1.85 | 5 / 5 | keep | keep |
| bundledrill | 1.83 | 9 / 9 | recent(<14d) | candidate if >=7d (owner) |
| navsweep | 1.70 | 6 / 6 | recent(<14d) | keep (recent) |
| navsweep2 | 1.59 | 6 / 6 | recent(<14d) | keep (recent) |
| palholy | 1.55 | 4 / 4 | recent(<14d) | keep (recent) |
| rebase1209 | 1.42 | 0 / 0 | recent(<14d) | keep (recent) |
| andy2 | 1.40 | 7 / 7 | recent(<14d) | candidate if >=7d (owner) |
| bossdrink | 1.38 | 4 / 4 | recent(<14d) | keep (recent) |
| data | 1.37 | 41 / 41 | keep | keep |
| readyarb | 1.26 | 6 / 6 | recent(<14d) | keep (recent) |
| featuresoak | 1.24 | 12 / 12 | recent(<14d) | candidate if >=7d (owner) |
| bossbehaviour | 1.22 | 5 / 5 | recent(<14d) | keep (recent) |
| necro | 1.13 | 4 / 4 | recent(<14d) | keep (recent) |
| scratch-dp52 | 0.99 | 0 / 0 | recent(<14d) | keep (recent) |
| arenarun | 0.96 | 7 / 7 | recent(<14d) | candidate if >=7d (owner) |
| earnedsorc | 0.95 | 6 / 5 | recent(<14d) | keep (recent) |
| scratch | 0.87 | 0 / 0 | recent(<14d) | keep (recent) |
| seedtwin | 0.83 | 5 / 5 | recent(<14d) | keep (recent) |
| earnedpal | 0.78 | 6 / 5 | recent(<14d) | keep (recent) |
| cainfix | 0.68 | 6 / 6 | recent(<14d) | keep (recent) |
| priorart | 0.68 | 4 / 4 | recent(<14d) | keep (recent) |
| scratch-dp54 | 0.64 | 0 / 0 | recent(<14d) | keep (recent) |
| emu | 0.61 | 1 / 1 | keep | keep |
| sorcopener | 0.57 | 4 / 4 | recent(<14d) | keep (recent) |
| earnedandy | 0.56 | 6 / 6 | recent(<14d) | keep (recent) |
| sorcproof2 | 0.56 | 11 / 10 | recent(<14d) | candidate if >=7d (owner) |
| splitrestore | 0.54 | 6 / 6 | recent(<14d) | keep (recent) |
| dangerscore | 0.53 | 4 / 4 | recent(<14d) | keep (recent) |
| readycombat | 0.47 | 6 / 6 | recent(<14d) | keep (recent) |
| andysetup | 0.46 | 6 / 6 | recent(<14d) | keep (recent) |
| palproof5 | 0.45 | 7 / 7 | recent(<14d) | candidate if >=7d (owner) |
| smithfix | 0.44 | 6 / 6 | recent(<14d) | keep (recent) |
| monfid1 | 0.44 | 4 / 4 | recent(<14d) | keep (recent) |
| sorcproof3 | 0.43 | 10 / 10 | recent(<14d) | candidate if >=7d (owner) |
| sorcproof4 | 0.42 | 9 / 9 | recent(<14d) | candidate if >=7d (owner) |
| pv2 | 0.40 | 10 / 10 | recent(<14d) | candidate if >=7d (owner) |
| imgroll3 | 0.38 | 11 / 11 | recent(<14d) | candidate if >=7d (owner) |
| sq4 | 0.38 | 7 / 7 | recent(<14d) | candidate if >=7d (owner) |
| farmmana | 0.36 | 4 / 4 | recent(<14d) | keep (recent) |
| sorcseed13 | 0.34 | 8 / 8 | recent(<14d) | candidate if >=7d (owner) |
| respecdriver | 0.34 | 5 / 5 | recent(<14d) | keep (recent) |
| imgroll4 | 0.34 | 10 / 10 | recent(<14d) | candidate if >=7d (owner) |
| paladinproof | 0.33 | 11 / 11 | recent(<14d) | candidate if >=7d (owner) |
| palproof3 | 0.31 | 7 / 7 | recent(<14d) | candidate if >=7d (owner) |
| palproof2 | 0.30 | 7 / 7 | recent(<14d) | candidate if >=7d (owner) |
| palproof1 | 0.30 | 8 / 8 | recent(<14d) | candidate if >=7d (owner) |
| nightly | 0.20 | 7 / 0 | keep | keep |
| splits-cold | 0.00 | 0 / 0 | keep | keep |
| procs | 0.00 | 0 / 0 | keep | keep |
| hero-corpus | 0.00 | 1 / 1 | keep | keep |

Plus 88 entries under 0.3 GB each, 7.21 GB together.

Keep-list insides (V: du): fork 33.3 GB (see 2 and 3), slots 18.9 GB (see 4), pr 10.2 GB (cast 0.97, gaps 0.71, belt 0.66, lut 0.63 ...), data 1.4 GB (MPQs), clips 1.85 (frames 1.62), emu 0.61 (mpq 1.37 incl. copies), nightly 0.20.

Owner decision, 7-day cut (not 14): the 72 scratch dirs 7 days or older total 33.2 GB. Many are fork worktrees (pv, pv2, pv3, pv4, verify*): remove with `git -C ~/d2d-lab/fork/src worktree remove --force <dir>` or rm, then `git -C ~/d2d-lab/fork/src worktree prune`. Their logs should be summarised first. Command text, owner to approve:

```
cd ~/d2d-lab && for d in $(awk -F'\t' '$5!="keep" && $3>=7 && $4>=7 {print $1}' <rows>); do rm -rf -- "$d"; done; git -C fork/src worktree prune
```

Names: pv3, pv, sorcstr, pv4, bundledrill, andy2, featuresoak, arenarun, sorcproof2, palproof5, sorcproof3, sorcproof4, pv2, imgroll3, sq4, sorcseed13, imgroll4, paladinproof, palproof3, palproof2, palproof1, paladinlate, palandy, labops3-zm, paladintomefix, fightrowdiag, sorcnew2, sorcnew, imgroll3c, sorcenergy, paladinhammer2, sorcproof, paladinhammer3, palact2rows, paladinhammer, paladinrerun, skpround2, skp1292, labops2-fs, lab hostwave, skpround3, teleportproof, paladinhammer4, skpassa, paladinproof-p0, teleportnav, skprerun1, skpdruid, skpbarb, setupequip, castnoeffect, necrosummons, autoalloc2-pg, labops3b-out, labops3a-out, labops3c-out, labops2c-out, labops2b-out, labops2a-out, night3-out, night2-out, night1-out, pg-act2temple, pg-necro1, wt-line-ci6, wt-devp26, bundles, g6, gemini-home, night-logs-20261128, castnoeffect.run.log, autoalloc-pg

## 2. ~/d2d-lab/fork (33.2 GB, keep)

| group | count | total GB | older than 14 d | note |
|---|---|---|---|---|
| build-* trees | 289 | 22.97 | 10.23 GB (209) | regenerable by cmake (U); only build-didle-rebase-20261208 is in use |
| wt-* worktrees | 148 | 7.43 | 4.87 GB (114) | 109 clean and contained in a remote branch (5.38 GB, 75 older than 14 d = 2.81 GB), 34 dirty or not on a remote (2.05 GB): fork rule says push before delete |
| other (out, bin, work dirs) | 205 | 0.98 | 0.79 GB | |
| src | 1 | 0.63 | | the fork checkout, keep. 224 registered worktrees, 53 prunable (missing dirs): `git -C ~/d2d-lab/fork/src worktree prune` (metadata only) |

Commands (text only, owner to approve): `cd ~/d2d-lab/fork && find . -maxdepth 1 -name 'build-*' -mtime +14 ! -name build-didle-rebase-20261208 -exec rm -rf {} +`. For wt-*, list with the clean and on-remote test `git -C wt-X status --porcelain` empty and `git -C src branch -r --contains $(git -C wt-X rev-parse HEAD)` non-empty, then `git -C src worktree remove wt-X`.

## 3. ~/d2d-lab/fork/bin engine builds (1.37 GB before)

Never candidates: d2d.current (target d2d.rebase-20261208-e1c33aac-linuxbuild), d2d.line20261209-e882f88b-linuxbuild, d2d.rebase-20261208-e1c33aac-linuxbuild, d2d.rebase-20261130-d7e6d776-linuxbuild. release/fork-pins.json pins a commit, not a bin name (V: read). Ten older builds are still named as defaults in tools/ scripts (d2d.lab, d2d.lab2, d2d.lab3, d2d.lab5, d2d.lab6, d2dwalk, d2dmap, d2dfight, d2d.lab3-labverbs-f75816c6-linuxbuild, d2d.devp29-b057d7dd-linuxbuild) and were kept (about 0.11 GB). 63 older files (1.03 GB) were removed, see the log.

## 4. ~/d2d-lab/slots (18.9 GB, keep; no open files, V: lsof +D)

| slot | GB | age d |
|---|---|---|
| 0 | 5.53 | 0 |
| 1 | 5.15 | 0 |
| 2 | 2.73 | 0 |
| 3 | 1.91 | 1 |
| 4 | 1.7 | 1 |
| 5 | 1.1 | 3 |
| 6 | 0.55 | 5 |
| 7-11 | 0.2 | 12 |

Inside: 2104 proving-ground run dirs pg-pg-*: age under 3 d 3.18 GB (396), 3 to 7 d 9.41 (1290), 7 to 14 d 6.12 (380), 14 d or older 0.13 (38). Candidate if the owner agrees they are not evidence: older than 7 d, 6.25 GB: `find ~/d2d-lab/slots/*/ -maxdepth 1 -name 'pg-pg-*' -mtime +7 -exec rm -rf {} +`.

## 5. ~/code/d2lod-wt (66 registered bot worktrees, 11.6 GB; plus 36 other dirs)

Test used: clean = `git status --porcelain` empty; merged = tip is an ancestor of origin/main; plus not in the merge queue or ready-queue. Removed: clfix, stsync. Each registered worktree is about 0.17 GB; none is large, so the total win is small. All rows (GB, dirty files, merged, last commit age, branch):

| worktree | GB | dirty | merged | age d | branch | decision |
|---|---|---|---|---|---|---|
| labops2 | 0.75 | 1 | merged | 12 | agent/labops2 | keep (dirty: untracked provingground-out or staged edits) |
| labops3 | 0.73 | 1 | merged | 12 | agent/labops3 | keep (dirty: untracked provingground-out or staged edits) |
| navproof | 0.42 | 1 | merged | 11 | agent/navproof | keep (dirty: untracked provingground-out or staged edits) |
| andyarms | 0.17 | 0 | notmerged | 0 | agent/andyarms | keep (unmerged) |
| nightv2 | 0.17 | 2 | notmerged | 0 | agent/nightv2 | keep (unmerged) |
| notes017 | 0.17 | 0 | notmerged | 0 | agent/notes017 | keep (unmerged) |
| decisions1210 | 0.17 | 0 | notmerged | 0 | agent/decisions1210 | keep (unmerged) |
| cut017 | 0.17 | 0 | notmerged | 0 | agent/cut017 | keep (unmerged) |
| opener1 | 0.17 | 0 | notmerged | 0 | agent/opener1 | keep (unmerged) |
| winsoft | 0.17 | 0 | notmerged | 0 | agent/winsoft | keep (unmerged) |
| labdriver2 | 0.17 | 0 | notmerged | 0 | agent/labdriver2 | keep (unmerged) |
| decomp57 | 0.17 | 0 | notmerged | 0 | agent/decomp57 | keep (unmerged) |
| andyfix | 0.17 | 0 | notmerged | 0 | agent/andyfix | keep (unmerged) |
| parkhint | 0.17 | 0 | notmerged | 0 | agent/parkhint | keep (unmerged) |
| andyrecert | 0.17 | 0 | notmerged | 0 | agent/andyrecert | keep (unmerged) |
| gatelines | 0.17 | 0 | notmerged | 0 | agent/gatelines | keep (unmerged) |
| phase2res | 0.17 | 0 | notmerged | 0 | agent/phase2res | keep (unmerged) |
| grill-0006 | 0.17 | 0 | notmerged | 0 | grill/0006-idle-vs-play-balance | keep (unmerged) |
| clfix | 0.17 | 0 | merged | 1 | agent/clfix | removed |
| stsync | 0.17 | 0 | merged | 1 | DETACHED | removed |
| storagesurvey | 0.17 | 0 | merged | 0 | agent/storagesurvey | candidate, in use or detached: needs owner |
| macsoak016 | 0.17 | 0 | merged | 0 | agent/macsoak016 | candidate, in use or detached: needs owner |
| grill-main | 0.17 | 0 | merged | 0 | DETACHED | candidate, in use or detached: needs owner |
| navexec | 0.17 | 8 | notmerged | 2 | agent/navexec | keep (unmerged) |
| linuxsoak3-tag | 0.17 | 0 | merged | 0 | DETACHED | candidate, in use or detached: needs owner |
| navbridge | 0.16 | 5 | merged | 2 | agent/navbridge | keep (dirty: untracked provingground-out or staged edits) |
| skpdruid | 0.16 | 1 | merged | 8 | agent/skpdruid | keep (dirty: untracked provingground-out or staged edits) |
| amazonsupply | 0.16 | 0 | notmerged | 4 | agent/amazonsupply | keep (unmerged) |
| amazonsupply-base | 0.15 | 1 | merged | 4 | DETACHED | keep (dirty: untracked provingground-out or staged edits) |
| andynew | 0.15 | 1 | merged | 4 | DETACHED | keep (dirty: untracked provingground-out or staged edits) |
| andyold | 0.15 | 1 | merged | 4 | DETACHED | keep (dirty: untracked provingground-out or staged edits) |
| d2lod-wt-macbuild4 | 0.15 | 0 | notmerged | 4 | agent/macbuild4 | keep (unmerged) |
| upstreamaudit | 0.15 | 0 | notmerged | 4 | agent/upstreamaudit | keep (unmerged) |
| et-after | 0.15 | 0 | notmerged | 5 | scratch/et-after | keep (unmerged) |
| et-s30 | 0.15 | 0 | notmerged | 5 | scratch/et-s30 | keep (unmerged) |
| et-c1 | 0.15 | 0 | notmerged | 5 | scratch/et-c1 | keep (unmerged) |
| et-kfr11 | 0.15 | 0 | notmerged | 5 | scratch/et-kfr11 | keep (unmerged) |
| et-kfr15 | 0.15 | 0 | notmerged | 5 | scratch/et-kfr15 | keep (unmerged) |
| et-kfr20 | 0.15 | 0 | notmerged | 5 | scratch/et-kfr20 | keep (unmerged) |
| et-kfr8 | 0.15 | 0 | notmerged | 5 | scratch/et-kfr8 | keep (unmerged) |
| et-adj8 | 0.15 | 0 | notmerged | 5 | scratch/et-adj8 | keep (unmerged) |
| et-kfr25 | 0.15 | 0 | notmerged | 5 | scratch/et-kfr25 | keep (unmerged) |
| et-m300 | 0.15 | 0 | notmerged | 5 | scratch/et-m300 | keep (unmerged) |
| et-nod | 0.15 | 0 | notmerged | 5 | scratch/et-nod | keep (unmerged) |
| et-c2 | 0.15 | 0 | notmerged | 5 | scratch/et-c2 | keep (unmerged) |
| et-kfr17 | 0.15 | 0 | notmerged | 5 | scratch/et-kfr17 | keep (unmerged) |
| et-s10 | 0.15 | 0 | notmerged | 5 | scratch/et-s10 | keep (unmerged) |
| et-before | 0.15 | 0 | notmerged | 5 | scratch/et-before | keep (unmerged) |
| dlrun | 0.15 | 0 | notmerged | 5 | DETACHED | keep (unmerged) |
| arenagates-off | 0.15 | 0 | notmerged | 5 | agent/arenagates-off | keep (unmerged) |
| thrashlog | 0.14 | 0 | notmerged | 6 | agent/thrashlog | keep (unmerged) |
| andysetup | 0.14 | 0 | notmerged | 6 | agent/andysetup | keep (unmerged) |
| forksave | 0.14 | 0 | notmerged | 6 | agent/forksave | keep (unmerged) |
| paldiffs | 0.14 | 0 | notmerged | 8 | agent/paldiffs | keep (unmerged) |
| fablerev2 | 0.14 | 0 | notmerged | 7 | agent/fablerev2 | keep (unmerged) |
| fix14b | 0.14 | 0 | notmerged | 10 | agent/fix14b | keep (unmerged) |
| upstreamprs | 0.14 | 0 | notmerged | 10 | agent/upstreamprs | keep (unmerged) |
| pgfix | 0.13 | 1 | merged | 12 | agent/pgfix | keep (dirty: untracked provingground-out or staged edits) |
| proofreview | 0.13 | 0 | notmerged | 11 | agent/proofreview | keep (unmerged) |
| ledger-bot-diffReadyV2-items-advisor-20261128-054137 | 0.13 | 0 | notmerged | 12 | agent/ledger-bot-diffReadyV2-items-advisor-20261128-054137 | keep (unmerged) |
| ledger-bot-diffReadyV2-items-advisor-20261128-054138 | 0.13 | 0 | notmerged | 12 | agent/ledger-bot-diffReadyV2-items-advisor-20261128-054138 | keep (unmerged) |
| ledger-bot-diffReadyV2-items-advisor-20261128-034122 | 0.13 | 0 | notmerged | 12 | agent/ledger-bot-diffReadyV2-items-advisor-20261128-034122 | keep (unmerged) |
| ledger-quests-(long name) | 0.13 | 0 | notmerged | 12 | agent/ledger-quests-(long name) | keep (unmerged) |
| darkstale | 0.13 | 0 | notmerged | 12 | agent/darkstale | keep (unmerged) |
| ledger-quests-(long name) | 0.13 | 0 | notmerged | 12 | agent/ledger-quests-(long name) | keep (unmerged) |
| cardfix | 0.13 | 0 | notmerged | 12 | agent/cardfix | keep (unmerged) |

Other dirs in ~/code/d2lod-wt (not registered with the bot repo): etdata 1.89 GB (experiment data, 6 d, owner call), d2lod-wt 0.14, about 33 ops worktrees of 4 to 5 MB each, adfix2 and adtests 4 MB, two stray log files.

Untracked provingground-out in merged worktrees: labops2 0.62 GB, labops3 0.60, navproof 0.28, skpdruid 0.02 (1.5 GB). Text only: `rm -rf ~/code/d2lod-wt/{labops2,labops3,navproof,skpdruid}/provingground-out` then the worktrees are clean and merged: `git worktree remove ~/code/d2lod-wt/<n> && git branch -d agent/<n>`.

## 6. ~/code/d2lod-ops worktrees (40 registered, 0.17 GB; target origin/master)

37 are clean and merged, about 4.5 MB each, 0.16 GB in total: not worth the churn; remove with `git -C ~/code/d2lod-ops worktree remove <path>` and `git branch -d <branch>` if the owner wants them gone. Not removed.

## 7. ~/.cache

| path | GB | age d | status | decision |
|---|---|---|---|---|
| ~/.cache/earnedrun (sum) | 30.92 | 0 | earned-run evidence | keep (owner; protected) |
| ~/.cache/d2-pg-nightly/tree | 15.44 | 0 | nightly proving-ground trees | needs owner |
| ~/.cache/go-build | 13.21 | 0 | build cache | cleared (idle check passed) |
| ~/.cache/tick | 9.02 | 0 | tick runs (e9-pal 2.8, sorc2722 1.2, e5-act2 1.0, f-a2605 0.95 ...) | needs owner |
| ~/.cache/linuxsoak4 | 4.63 | 0 | evidence | keep (protected) |
| ~/.cache/linuxsoak3 | 4.63 | 0 | not named as protected | needs owner |
| ~/.cache/linuxsoak2 | 2.69 | 0 | not named as protected | needs owner |
| ~/.cache/linuxsoak5 | 2.33 | 0 | evidence | keep (protected) |
| ~/.cache/act1refresh | 1.26 | 2 |  | needs owner |
| ~/.cache/act345refresh | 1.03 | 2 |  | needs owner |
| ~/.cache/earned-snapshots-2026-12-08 | 1.02 | 1 | earned snapshots | keep |
| ~/.cache/updatedrill | 0.93 | 0 |  | needs owner |
| ~/.cache/act5fid | 0.87 | 3 |  | needs owner |
| ~/.cache/earneddeath | 0.86 | 3 |  | needs owner |
| ~/.cache/updatedrill3 | 0.36 | 0 | evidence | keep (protected) |
| ~/.cache/didle-dev, d2-nightly, d2-gatemeasure, act*, d2-* small | about 1.0 | 0 |  | keep |
| ~/.cache/macsoak* | 0.14 | 0 | evidence | keep (protected) |

~/.cache-d2d 0.26 GB, ~/d2lod-status small: keep. Not examined by instruction: Steam, Faugus, comfy, user folders.

## 8. Other

- ~/labrun 8.95 GB (mirror dirs: the small-box mirror, laptop mirror, vg-st-e2e, ep-run.log): owner has not approved, untouched.
- ~/.claude/projects 5.27 GB (transcripts): size only.
- ~/go/pkg/mod 3.36 GB: keep (re-download cost).
- Go build cache 14.3 GB: cleared, it refills as builds run.
- /tmp is tmpfs (RAM): 28.7 GB used at start, 24.6 GB after cleanup, of which /tmp/claude-1000 22 GB (em 2.8, bp 1.8, slotest-gen 1.3, wf 1.0, and 5.4 GB under the d2lod-bot session dirs). 63 318 old entries removed (see the log); a tmpfs at 88 percent is a RAM risk for the lab: owner may want the session dirs cleaned.
