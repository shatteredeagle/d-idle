# the lab host cleanup, pass 2 (cold-disk moves), 2026-12-10

> status: current. Second pass of the owner's standing order to move whatever needs no SSD speed to the cold disk. Pass 1 is in lab-storage-cleanup-log-2026-12-10.md. Sizes from the move script's own byte counts (V: stat of every copied file equals the source before the source was removed).

Method (same as pass 1): `rsync -rt --no-perms --no-owner --no-group` of every regular file except executables over 100 KB, symlinks, files changed in the last 24 h, git checkouts (any directory holding a `.git`), and the small files other tools read in place (`results.json`, `ledger.jsonl`, `RUN.txt`, `verdict*`; for the earned-run summaries also `*.bot.log`, which compare.py reads). Every copied file's size was compared, only then the source files were removed and a MOVED_TO_ stub file written. Units whose newest file is under 1 day old (3 days for `pr`) were skipped. Destination: `$D2_COLD_DIR/<area>/<path under the home dir>` (areas: `d2d-lab`, `slots-pg`, `earnedrun`, `tick`).

| area | files | GB moved |
|---|---|---|
| ~/d2d-lab top-level scratch (all non-hot entries: pv, pv3, pv4, bundledrill, featuresoak, stagedtier, sorcheld, sweepnight, arenagates, regress1, navsweep*, palholy, bossdrink, readyarb, bossbehaviour, necro, scratch*, earnedsorc/pal, cainfix, seedtwin, clips, ...) | 86456 | 39.3 |
| ~/d2d-lab/phase2/runs (7 of 10 run dirs; 3 were active) | 70 | 5.5 |
| ~/d2d-lab/pr (103 units; git clones kept) | 3225 | 0.46 |
| ~/d2d-lab/slots pg-pg run dirs older than 7 d (384; ledger.jsonl kept) | 190519 | 4.55 |
| ~/.cache/earnedrun/sum (42 of 49; bulky .jnl, board, json, taps) | 258 | 21.55 |
| ~/.cache/tick (16 run dirs: journals and bot logs) | 211 | 9.00 |
| total | | about 80.4 |

Check after the earned-run move: `python3 ~/.cache/earnedrun/compare.py` output is byte-identical to the output before (V: diff). Skipped on purpose: sorcopener (a shell still names it), data, slots in use, procs, hero-corpus, nightly, emu, fork, and everything modified in the last 24 h (rebase1209, scratch*, monfid1, provingground, 7 earned-run dirs, 3 phase2 run dirs). featuresoak was moved except what tools/provingground/featuresoak.py needs is its outputs: re-run it with FS_DIR pointing at the cold copy if needed (U). The `tick` ready queue, notes and `o*.txt` files stayed in place.

## ~/.cache/tick (9.0 GB before, 20 MB after)

Per-run output dirs of the tick/earned runs (`e*`, `f-*`, `sorc27*`): d2dctl journals (`.jnl`, up to 2.4 GB each), bot logs and board dumps. The ready queue (`ready-queue.md`), `drafts.md`, `cleanup.sh`, the `o*.txt` command outputs stayed. Nothing under it is read by a tool in tools/ (V: grep).

## ~/labrun (9.0 GB, NOT touched)

8.5 GB is `<small-box>/`, the labrun mirror of the small box worktrees: `code` 6.5 GB (83 worktree copies, rsynced again on the next `labrun <worker> --` from each worktree, so regenerable, U) and old fidelity scratch dirs from 2026-11-07 (`scratch-fid*` 1.3 GB, `d2d-lab` 0.25 GB), which labrun does not regenerate. The rest: `the Mac mirror dir` 54 MB, `vg-st-e2e` 17 MB. Owner decision needed.

## ~/d2d-lab/fork: owner lists (NOT executed)

The safety check refused the removal script, so nothing under fork was removed. Candidates were computed with: clean `git status --porcelain`, HEAD contained in a remote-tracking branch of the private remote of fork/src (not re-fetched), no file newer than 14 days, not named in tools/ or the earned-run scripts (wt-b2r3 wt-lab2s wt-missilediff wt-monsterpace wt-navtruth wt-smiteblock wt-smiteblock-base build-fr2 build-navtruth build-pristine kept), not the running rebase tree.

Worktrees (74, 2.76 GB), run from ~/d2d-lab/fork (branch and commit recorded for recovery):

```
git -C src worktree remove wt-b2bundle-r2   # local/batch2-bundle-r2 6f036a405a7a
git -C src worktree remove wt-b2r3   # local/batch2-bundle-r3 824da8841e7f
git -C src worktree remove wt-b2r3-A   # local/batch2-mana-teleport dc6618aeb284
git -C src worktree remove wt-b2r3-B   # local/batch2-monsterdmg-pr bbd339addc63
git -C src worktree remove wt-batch2-minmana   # local/batch2-minmana 82f8d3e4630c
git -C src worktree remove wt-batch2-monsterdmg   # local/batch2-monsterdmg 6f9ded7cf4f7
git -C src worktree remove wt-batch2-teleport   # local/batch2-teleport d2572d6c2f99
git -C src worktree remove wt-batchc-r6   # claim/box/curse-attract-block 1f4773f3c513
git -C src worktree remove wt-bundlefinal   # claim/box/curse-attract-block 48faf360c0e8
git -C src worktree remove wt-bundlefinal-base   # claim/box/curse-attract-block bdc1eb02b51c
git -C src worktree remove wt-cheats   # lab-armorhit 6320d674f8b9
git -C src worktree remove wt-cheats2   # lab-armorhit f35516bf28d2
git -C src worktree remove wt-cheats3   # lab-armorhit 2266a5efebb9
git -C src worktree remove wt-click   # lab-click-modifier dc1bcf48b38e
git -C src worktree remove wt-crfix3   # local/bundle-3 f68c3e0d069e
git -C src worktree remove wt-crfix3-stage   # stage/bundle-3 053a050783d4
git -C src worktree remove wt-crfix4   # local/bundle-4 9ea8af57ea0a
git -C src worktree remove wt-crfix4-stage   # stage/bundle-4 d5eda66d936e
git -C src worktree remove wt-debugskills   # lab-armorhit d9b96c2ba67b
git -C src worktree remove wt-devp17   # didle/devp17-20261121 eba3306cde49
git -C src worktree remove wt-devp8   # sandbox-devp8 dbaf61fa7a9e
git -C src worktree remove wt-devp9   # didle/labels-verb fabae9359a78
git -C src worktree remove wt-framefeed   # d2d.lab3-framefeed 80cc7adc129c
git -C src worktree remove wt-gb   # local/ground-burst-v1 73ca62cf53ec
git -C src worktree remove wt-gb-base   # local/ground-burst-v1 b04d6d0f8134
git -C src worktree remove wt-gb-up   # claim/box/curse-attract-block cb716f1021cf
git -C src worktree remove wt-iconorig   # fork-only/art-clean a392bcbd6798
git -C src worktree remove wt-lab   # lab 07453d1502cd
git -C src worktree remove wt-lab2   # lab2 3cbf2743a234
git -C src worktree remove wt-lab2stats   # lab2-stats d68ff0389df0
git -C src worktree remove wt-lab3   # lab3 8b649b5e6bb6
git -C src worktree remove wt-lab4   # lab4 4a90173ac4ef
git -C src worktree remove wt-lab5   # lab5 217dd20f56c2
git -C src worktree remove wt-lab6   # lab-click-modifier e417d2b855e0
git -C src worktree remove wt-labverbs23   # didle/atomic-save-20261128 b3c6b775bd4b
git -C src worktree remove wt-missilediff-up   # claim/box/curse-attract-block 28400999ec7a
git -C src worktree remove wt-missilepoison   # claim/box/curse-attract-block 11bc2c4d9b7b
git -C src worktree remove wt-monsterpace-base   # claim/box/curse-attract-block 6935cf649ec8
git -C src worktree remove wt-mpa   # local/monsterpace-a 260eb34f498b
git -C src worktree remove wt-mpb   # local/monsterpace-b-velocity 8a77a4abab3d
git -C src worktree remove wt-mpb2   # local/monsterpace-b-v2 25ed5cf15ed4
git -C src worktree remove wt-mpb2-base   # claim/box/curse-attract-block 5df543722614
git -C src worktree remove wt-mpb2-final   # claim/box/curse-attract-block f8447aff2853
git -C src worktree remove wt-mpbase   # claim/box/curse-attract-block 3be426d3845b
git -C src worktree remove wt-mp-clean   # local/monsterpace-clean eeebb4b6a579
git -C src worktree remove wt-mpla   # local/monsterpace-lab-a b7d9feb3defc
git -C src worktree remove wt-mplb   # local/monsterpace-lab-a 0e613753eb72
git -C src worktree remove wt-mplv   # local/monsterpace-lab-b 4e64f2270e92
git -C src worktree remove wt-nexthit   # lab-armorhit 2c6c4a1a651c
git -C src worktree remove wt-nmlevel   # local/nmlevel 9672fc6c0e2d
git -C src worktree remove wt-nmlv2   # local/nmlevel-v2 461afdcfe6ed
git -C src worktree remove wt-nmlv3   # fix/nightmare-hell-monster-level 945628694c8f
git -C src worktree remove wt-nmlv3-lab   # local/nmlevel-v3-labhead 68d80ddacb8d
git -C src worktree remove wt-nocursor   # d2d.lab3-nocursor c418e235d7bc
git -C src worktree remove wt-oracleport-A   # local/batch2-on181-r2 ac3193f2c2dc
git -C src worktree remove wt-oracleport-B   # local/batch2-on181-r2 b6d1be244ed1
git -C src worktree remove wt-palD2D3   # local/pal-d2d3 fc2f7c486761
git -C src worktree remove wt-playerroll-lab   # local/playerroll-lab 51e4eb1e1ffb
git -C src worktree remove wt-pristine   # claim/box/curse-attract-block 03f4225447bd
git -C src worktree remove wt-proenplayerroll   # claim/box/curse-attract-block 7d4f6f0e816a
git -C src worktree remove wt-rebase1113   # didle/rebase-20261114b 758916504578
git -C src worktree remove wt-recallsorc   # didle/atomic-save-20261128 09cfe8eb6113
git -C src worktree remove wt-repairgate   # local/vendor-repair-gate-v3 f03604878654
git -C src worktree remove wt-skmelee3   # local/skmelee3-v1 81b7a0a0d5af
git -C src worktree remove wt-sm3b-d1   # local/skmelee3-d1-final 46ced89a964d
git -C src worktree remove wt-smiteblock   # local/smite-block-v1-final 887b502a4445
git -C src worktree remove wt-smiteblock-base   # claim/box/curse-attract-block 82ea6db4b5a4
git -C src worktree remove wt-sorc-lseq   # local/sorc-lightning-seq e4cf2253a5a2
git -C src worktree remove wt-stepverbs   # didle/atomic-save-20261128 bd448c4d01b9
git -C src worktree remove wt-up1113   # claim/box/curse-attract-block 73bf565b0e05
git -C src worktree remove wt-vnl-base   # claim/box/curse-attract-block 3be426d3845b
git -C src worktree remove wt-vnl-head   # fix/nightmare-hell-monster-level 945628694c8f
git -C src worktree remove wt-vnl-labbase   # local/nmlevel-v3-labbase abbc4efff662
git -C src worktree remove wt-vnl-labhead   # local/nmlevel-v3-labhead 68d80ddacb8d
```

Build trees (207, 9.84 GB, rebuildable by cmake, U): in ~/d2d-lab/fork, `rm -rf -- <name>` for each name in this list (regenerate the list with `find . -maxdepth 1 -name 'build-*' -mtime +14`, minus build-fr2 build-navtruth build-pristine and build-didle-rebase-20261208, and minus trees with a file newer than 14 days). Then `git -C src worktree prune`.

Other owner candidates in ~/d2d-lab that need an executable-capable disk: pv3 5.8 GB and pv 5.5 GB (build-L1, build-L2, build-F1 ... trees), pv4 1.6 GB: rebuildable CMake trees, not moved because the cold disk has no exec bit.

## Disk

Root disk after: 292 GB free (83 percent used, was 172 GB at the start of this pass). Cold disk after: 68 percent used, 1.5 TB free. du ~/d2d-lab: 88 GB (was about 140).
