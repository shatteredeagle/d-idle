# the lab host cleanup log, 2026-12-10

> status: current. Executed after the owner approved the cleanup (2026-12-10); survey in lab-storage-survey-2026-12-10.md. Sizes are du -xsk at removal time (V).

| category | freed GB |
|---|---|
| 1 /tmp (tmpfs, RAM only) | 4.05 |
| 2 ~/d2d-lab scratch | 0.10 |
| 3 fork/bin engine builds | 1.03 |
| 4 worktrees (clfix, stsync) | 0.34 |
| 5 Go build cache | 14.28 |
| 6 Trash | 0.0005 |
| root disk total (2 to 6) | 15.75 |

df / at start of the cleanup: 57.15 GB free. Just before the Go cache clean it showed 140.5 GB free and after it 156.3 GB: space was also freed by something else during the run (not by this agent), so the df delta is not reported as ours.

## 2. ~/d2d-lab scratch (older than 14 d, not in the keep list, no process, not in phase2 or queue files)

- ~/d2d-lab/lab hostwave 0.064 GB (rm -rf)
- ~/d2d-lab/wt-devp26 0.037 GB (git -C fork/src worktree remove, clean)

## 3. fork/bin (63 entries; kept: the four protected, ten referenced by tools/ scripts and their notes)

| path | KB |
|---|---|
| ~/d2d-lab/fork/bin/d2bot.level | 19860 |
| ~/d2d-lab/fork/bin/d2bot.loot | 19820 |
| ~/d2d-lab/fork/bin/d2bot.pace | 19396 |
| ~/d2d-lab/fork/bin/d2bot.roam | 19460 |
| ~/d2d-lab/fork/bin/d2bot.speed0 | 19440 |
| ~/d2d-lab/fork/bin/d2bot.speed1 | 19464 |
| ~/d2d-lab/fork/bin/d2bot.speed2 | 19488 |
| ~/d2d-lab/fork/bin/d2bot.speed3 | 19488 |
| ~/d2d-lab/fork/bin/d2bot.speed4 | 19488 |
| ~/d2d-lab/fork/bin/d2bot.speed5 | 19544 |
| ~/d2d-lab/fork/bin/d2bot.wire | 19352 |
| ~/d2d-lab/fork/bin/d2bot.wire2 | 19356 |
| ~/d2d-lab/fork/bin/d2bot.wire3 | 19352 |
| ~/d2d-lab/fork/bin/d2d.devp12-caea2368-linuxbuild | 17444 |
| ~/d2d-lab/fork/bin/d2d.devp13-89ea1d19-linuxbuild | 18228 |
| ~/d2d-lab/fork/bin/d2d.devp13-f32837d8-linuxbuild | 18228 |
| ~/d2d-lab/fork/bin/d2d.devp14-cef4abfd-linuxbuild | 18232 |
| ~/d2d-lab/fork/bin/d2d.devp15-5dacc604-linuxbuild-20261120 | 18236 |
| ~/d2d-lab/fork/bin/d2d.devp16-54051ca0-linuxbuild-20261121 | 18268 |
| ~/d2d-lab/fork/bin/d2d.devp17-ee5d2881-linuxbuild | 18376 |
| ~/d2d-lab/fork/bin/d2d.devp18-0efbf3be-linuxbuild | 18412 |
| ~/d2d-lab/fork/bin/d2d.devp19-611fc53b-linuxbuild | 17716 |
| ~/d2d-lab/fork/bin/d2d.devp19-b0b6d2c2-linuxbuild | 17716 |
| ~/d2d-lab/fork/bin/d2d.devp20-63b1cecd-linuxbuild | 17720 |
| ~/d2d-lab/fork/bin/d2d.devp20-de0aef2b-linuxbuild | 17724 |
| ~/d2d-lab/fork/bin/d2d.devp21-35ee5eaf-linuxbuild | 17720 |
| ~/d2d-lab/fork/bin/d2d.devp22-4f8031fc-linuxbuild | 17796 |
| ~/d2d-lab/fork/bin/d2d.devp23-8b5f4a42-linuxbuild | 17804 |
| ~/d2d-lab/fork/bin/d2d.devp23-b3c6b775-linuxbuild | 17804 |
| ~/d2d-lab/fork/bin/d2d.devp25-bd448c4d-linuxbuild | 17816 |
| ~/d2d-lab/fork/bin/d2d.devp27-0fcd512a-linuxbuild | 17976 |
| ~/d2d-lab/fork/bin/d2d.devp9017-5664e0c4-linuxbuild | 18344 |
| ~/d2d-lab/fork/bin/d2d.devp9017-e79588ec-linuxbuild | 18340 |
| ~/d2d-lab/fork/bin/d2d.lab-armorhit | 15408 |
| ~/d2d-lab/fork/bin/d2d.lab-cheats | 15212 |
| ~/d2d-lab/fork/bin/d2d.lab-cheats2 | 15252 |
| ~/d2d-lab/fork/bin/d2d.lab-cheats3 | 15320 |
| ~/d2d-lab/fork/bin/d2d.lab-click | 13468 |
| ~/d2d-lab/fork/bin/d2d.lab-debug-skills | 15396 |
| ~/d2d-lab/fork/bin/d2d.lab-freezeresume | 15408 |
| ~/d2d-lab/fork/bin/d2d.lab-nexthit | 15404 |
| ~/d2d-lab/fork/bin/d2d.lab-nexthit2 | 15408 |
| ~/d2d-lab/fork/bin/d2d.lab-port148 | 15180 |
| ~/d2d-lab/fork/bin/d2d.lab2-freezeresume | 15432 |
| ~/d2d-lab/fork/bin/d2d.lab2-freezeresume-ee5e06d8-linuxbuild | 14768 |
| ~/d2d-lab/fork/bin/d2d.lab2-freezeresume-ee5e06d8-linuxbuild.20261101-143205 | 14768 |
| ~/d2d-lab/fork/bin/d2d.lab2-stats-d68ff038-linuxbuild | 14768 |
| ~/d2d-lab/fork/bin/d2d.lab4 | 13388 |
| ~/d2d-lab/fork/bin/d2d.lab4.1 | 13388 |
| ~/d2d-lab/fork/bin/d2d.lab4.1.txt | 4 |
| ~/d2d-lab/fork/bin/d2d.lab4.2 | 13388 |
| ~/d2d-lab/fork/bin/d2d.lab4.2.txt | 4 |
| ~/d2d-lab/fork/bin/d2d.lab4.txt | 4 |
| ~/d2d-lab/fork/bin/d2d.pre-vendor | 13300 |
| ~/d2d-lab/fork/bin/d2d.probe-armorhit | 15412 |
| ~/d2d-lab/fork/bin/d2d.probe-nexthit2 | 15408 |
| ~/d2d-lab/fork/bin/d2d.survtune-base-fabae935-linuxbuild | 17264 |
| ~/d2d-lab/fork/bin/d2dloot.test | 10396 |
| ~/d2d-lab/fork/bin/d2dping-rb | 4416 |
| ~/d2d-lab/fork/bin/devp8 | 37904 |
| ~/d2d-lab/fork/bin/lbtests-didle | 55008 |
| ~/d2d-lab/fork/bin/lbtests-lab2-freezeresume-ee5e06d8 | 22736 |
| ~/d2d-lab/fork/bin/lbtests-lab2-stats-d68ff038 | 22720 |

## 4. Worktrees (clean, merged into origin/main, not queued)

- ~/code/d2lod-wt/clfix 0.17 GB: git worktree remove, git branch -d agent/clfix (was 5dc45a7e2)
- ~/code/d2lod-wt/stsync 0.17 GB: git worktree remove (detached, no branch)
- git worktree prune in the bot repo (metadata of missing dirs only).

Skipped as clean and merged but possibly in use or not named: macsoak016 (live process), storagesurvey (this agent), grill-main, linuxsoak3-tag.

## 5. Go build cache

- ~/.cache/go-build 14.97 GB before, 16 KB after `go clean -cache` (no go build, test or vet process of the user was running at that moment; checked just before).

## 6. Trash

- ~/.local/share/Trash: removed the files and info entries that were readable; 0.08 GB of intiface-central dirs with mode 000 remain (needs chmod -R u+rwx then rm, owner).

## 1. /tmp (tmpfs) rules and removals

Rule: owned by the user, not hidden, not claude-1000, nothing in the tree modified within 24 h, not referenced by a running process (cwd, cmdline, open fd). Also skipped by name: android-the user, BrowserWorksUpdateLock*, the small box*, systemd*, uv-*, tmux, ssh-*, dbus, d2agent-* (agent scratch), and *.lock (flock targets). 63 318 entries, 4.05 GB, tmpfs went 28.74 to 24.60 GB used. No /tmp/mainchk or /tmp/pr921chk existed. Almost all of the count is 61 446 tiny cap* entries (about 1.0 GB in total) and screenshot dirs; the entries of 1 MB or more (322) follow, then group counts.

| path | KB |
|---|---|
| /tmp/uxw | 190980 |
| /tmp/mf-out | 176872 |
| /tmp/mq-preflight.twksebww | 176216 |
| /tmp/mq-preflight._sm_dseg | 175636 |
| /tmp/mq-preflight.kh_iada3 | 175328 |
| /tmp/mq-preflight.udbfkiq9 | 175244 |
| /tmp/mq-preflight.uieqibgp | 175168 |
| /tmp/mq-preflight.ja9b9hlb | 154592 |
| /tmp/mq-preflight.k_9v3xp7 | 151280 |
| /tmp/mq-preflight.4o3dapo2 | 146848 |
| /tmp/TestPackFileListAndChecksums1896846425 | 91672 |
| /tmp/wc | 80460 |
| /tmp/kit5out | 75252 |
| /tmp/mb4out | 75152 |
| /tmp/d2live-fiddyn | 53108 |
| /tmp/TestChecklistPassesOnBuiltPackAndFailsOnBadOne2046798706 | 45672 |
| /tmp/TestChecklistPassesOnBuiltPackAndFailsOnBadOne1047037428 | 45084 |
| /tmp/fid | 45060 |
| /tmp/hl1 | 33080 |
| /tmp/vf2 | 28700 |
| /tmp/fidst | 28048 |
| /tmp/townnpc-res | 27396 |
| /tmp/brv | 26564 |
| /tmp/townnpc-res2 | 26292 |
| /tmp/tmp.KUUVcYKyKw | 25420 |
| /tmp/tmp.KGzHLbz32i | 25420 |
| /tmp/tmp.HsFuHneaiW | 25420 |
| /tmp/tmp.jksjxpLzbH | 25396 |
| /tmp/tmp.GRX13NxFTd | 25384 |
| /tmp/uis_pf | 25372 |
| /tmp/tmp.LT8jeTu0lQ | 25364 |
| /tmp/tmp.HqghdNoftU | 25360 |
| /tmp/uishots-pc | 25352 |
| /tmp/uishots-pp | 25328 |
| /tmp/ui-dbg | 25324 |
| /tmp/rel050 | 23268 |
| /tmp/zzh | 21808 |
| /tmp/townnpc-d2drill | 19548 |
| /tmp/al | 18044 |
| /tmp/pgdry | 16496 |
| /tmp/mf-labsrc.tgz | 14356 |
| /tmp/tmp.XCMfOrqz8J | 13496 |
| /tmp/tmp.A42Gw4pD3k | 13016 |
| /tmp/vlib | 11900 |
| /tmp/sv45_20261208 | 10972 |
| /tmp/ws4out | 10168 |
| /tmp/mf | 9560 |
| /tmp/planrespecgo-shots | 8928 |
| /tmp/d2game-build | 7744 |
| /tmp/d2why-r1 | 7628 |
| /tmp/d2why | 7628 |
| /tmp/tmp-vhy.xpi | 6812 |
| /tmp/tmp-t1t.xpi | 6812 |
| /tmp/tmp-m80.xpi | 6812 |
| /tmp/tmp-kkh.xpi | 6812 |
| /tmp/tmp-i0j.xpi | 6812 |
| /tmp/tmp-6ur.xpi | 6812 |
| /tmp/node-compile-cache | 4748 |
| /tmp/tmp-yh5.xpi | 4632 |
| /tmp/tmp-tyh.xpi | 4632 |
| /tmp/tmp-e1v.xpi | 4632 |
| /tmp/tmp-dyx.xpi | 4632 |
| /tmp/tmp-tyd.xpi | 3664 |
| /tmp/tmp-r37.xpi | 3328 |
| /tmp/tmp-mqw.xpi | 3328 |
| /tmp/tmp-gs6.xpi | 3328 |
| /tmp/tmp-bzl.xpi | 3328 |
| /tmp/TestVaultPagingPerformance1773102966 | 2860 |
| /tmp/uishots-vault-930539051 | 2224 |
| /tmp/uishots-vault-919191540 | 2224 |
| /tmp/uishots-vault-917858628 | 2224 |
| /tmp/uishots-vault-911284583 | 2224 |
| /tmp/uishots-vault-903826215 | 2224 |
| /tmp/uishots-vault-903795610 | 2224 |
| /tmp/uishots-vault-903411439 | 2224 |
| /tmp/uishots-vault-900235697 | 2224 |
| /tmp/uishots-vault-897680870 | 2224 |
| /tmp/uishots-vault-891639218 | 2224 |
| /tmp/uishots-vault-887766449 | 2224 |
| /tmp/uishots-vault-876256616 | 2224 |
| /tmp/uishots-vault-843140964 | 2224 |
| /tmp/uishots-vault-827790735 | 2224 |
| /tmp/uishots-vault-827304410 | 2224 |
| /tmp/uishots-vault-818634497 | 2224 |
| /tmp/uishots-vault-80706247 | 2224 |
| /tmp/uishots-vault-787059345 | 2224 |
| /tmp/uishots-vault-771586288 | 2224 |
| /tmp/uishots-vault-770837061 | 2224 |
| /tmp/uishots-vault-739069975 | 2224 |
| /tmp/uishots-vault-708116944 | 2224 |
| /tmp/uishots-vault-678834680 | 2224 |
| /tmp/uishots-vault-67245675 | 2224 |
| /tmp/uishots-vault-667277964 | 2224 |
| /tmp/uishots-vault-641823162 | 2224 |
| /tmp/uishots-vault-627916516 | 2224 |
| /tmp/uishots-vault-627283898 | 2224 |
| /tmp/uishots-vault-602596719 | 2224 |
| /tmp/uishots-vault-579608939 | 2224 |
| /tmp/uishots-vault-576381390 | 2224 |
| /tmp/uishots-vault-575762413 | 2224 |
| /tmp/uishots-vault-573891509 | 2224 |
| /tmp/uishots-vault-560026340 | 2224 |
| /tmp/uishots-vault-554994220 | 2224 |
| /tmp/uishots-vault-552163567 | 2224 |
| /tmp/uishots-vault-551470433 | 2224 |
| /tmp/uishots-vault-483995200 | 2224 |
| /tmp/uishots-vault-467018146 | 2224 |
| /tmp/uishots-vault-464972410 | 2224 |
| /tmp/uishots-vault-4283989499 | 2224 |
| /tmp/uishots-vault-4246296215 | 2224 |
| /tmp/uishots-vault-4189250417 | 2224 |
| /tmp/uishots-vault-4185716737 | 2224 |
| /tmp/uishots-vault-4184279902 | 2224 |
| /tmp/uishots-vault-4134969891 | 2224 |
| /tmp/uishots-vault-407780432 | 2224 |
| /tmp/uishots-vault-4069016511 | 2224 |
| /tmp/uishots-vault-4010797182 | 2224 |
| /tmp/uishots-vault-399957028 | 2224 |
| /tmp/uishots-vault-3993759958 | 2224 |
| /tmp/uishots-vault-3988612008 | 2224 |
| /tmp/uishots-vault-3987790745 | 2224 |
| /tmp/uishots-vault-3982626752 | 2224 |
| /tmp/uishots-vault-3969159207 | 2224 |
| /tmp/uishots-vault-3966748716 | 2224 |
| /tmp/uishots-vault-396218430 | 2224 |
| /tmp/uishots-vault-3953690723 | 2224 |
| /tmp/uishots-vault-3952865065 | 2224 |
| /tmp/uishots-vault-3948086830 | 2224 |
| /tmp/uishots-vault-3929650240 | 2224 |
| /tmp/uishots-vault-3913689936 | 2224 |
| /tmp/uishots-vault-3894533955 | 2224 |
| /tmp/uishots-vault-3879769744 | 2224 |
| /tmp/uishots-vault-3867576110 | 2224 |
| /tmp/uishots-vault-3856392348 | 2224 |
| /tmp/uishots-vault-3851467381 | 2224 |
| /tmp/uishots-vault-3840379261 | 2224 |
| /tmp/uishots-vault-3833647410 | 2224 |
| /tmp/uishots-vault-3826085154 | 2224 |
| /tmp/uishots-vault-3805218776 | 2224 |
| /tmp/uishots-vault-3783711352 | 2224 |
| /tmp/uishots-vault-3664829147 | 2224 |
| /tmp/uishots-vault-3631385447 | 2224 |
| /tmp/uishots-vault-3613424825 | 2224 |
| /tmp/uishots-vault-3604589339 | 2224 |
| /tmp/uishots-vault-3602413907 | 2224 |
| /tmp/uishots-vault-3600543365 | 2224 |
| /tmp/uishots-vault-3596317233 | 2224 |
| /tmp/uishots-vault-3587087097 | 2224 |
| /tmp/uishots-vault-3584492226 | 2224 |
| /tmp/uishots-vault-3583014859 | 2224 |
| /tmp/uishots-vault-3572012352 | 2224 |
| /tmp/uishots-vault-3565608779 | 2224 |
| /tmp/uishots-vault-3537641582 | 2224 |
| /tmp/uishots-vault-3527500699 | 2224 |
| /tmp/uishots-vault-3512160027 | 2224 |
| /tmp/uishots-vault-346339683 | 2224 |
| /tmp/uishots-vault-3452282466 | 2224 |
| /tmp/uishots-vault-3446241779 | 2224 |
| /tmp/uishots-vault-3357769364 | 2224 |
| /tmp/uishots-vault-3340036722 | 2224 |
| /tmp/uishots-vault-3327906830 | 2224 |
| /tmp/uishots-vault-3294506284 | 2224 |
| /tmp/uishots-vault-3279506389 | 2224 |
| /tmp/uishots-vault-3252340950 | 2224 |
| /tmp/uishots-vault-3233185684 | 2224 |
| /tmp/uishots-vault-3225423879 | 2224 |
| /tmp/uishots-vault-3206823673 | 2224 |
| /tmp/uishots-vault-3180685313 | 2224 |
| /tmp/uishots-vault-316609539 | 2224 |
| /tmp/uishots-vault-3159192861 | 2224 |
| /tmp/uishots-vault-3049314138 | 2224 |
| /tmp/uishots-vault-3030877253 | 2224 |
| /tmp/uishots-vault-3029487756 | 2224 |
| /tmp/uishots-vault-2983609975 | 2224 |
| /tmp/uishots-vault-2976604735 | 2224 |
| /tmp/uishots-vault-2961201165 | 2224 |
| /tmp/uishots-vault-2958341365 | 2224 |
| /tmp/uishots-vault-2957082656 | 2224 |
| /tmp/uishots-vault-2922803939 | 2224 |
| /tmp/uishots-vault-2888817996 | 2224 |
| /tmp/uishots-vault-2862530572 | 2224 |
| /tmp/uishots-vault-2843685805 | 2224 |
| /tmp/uishots-vault-2807314473 | 2224 |
| /tmp/uishots-vault-2795383303 | 2224 |
| /tmp/uishots-vault-2788729729 | 2224 |
| /tmp/uishots-vault-2762806335 | 2224 |
| /tmp/uishots-vault-2728350824 | 2224 |
| /tmp/uishots-vault-2723964003 | 2224 |
| /tmp/uishots-vault-2716545440 | 2224 |
| /tmp/uishots-vault-2688675887 | 2224 |
| /tmp/uishots-vault-268575579 | 2224 |
| /tmp/uishots-vault-2685480150 | 2224 |
| /tmp/uishots-vault-2676041868 | 2224 |
| /tmp/uishots-vault-2650366693 | 2224 |
| /tmp/uishots-vault-2649321424 | 2224 |
| /tmp/uishots-vault-2636172581 | 2224 |
| /tmp/uishots-vault-2633727743 | 2224 |
| /tmp/uishots-vault-2619244223 | 2224 |
| /tmp/uishots-vault-2614912942 | 2224 |
| /tmp/uishots-vault-2600486725 | 2224 |
| /tmp/uishots-vault-2599098140 | 2224 |
| /tmp/uishots-vault-2576171979 | 2224 |
| /tmp/uishots-vault-2567980042 | 2224 |
| /tmp/uishots-vault-2535291373 | 2224 |
| /tmp/uishots-vault-253127496 | 2224 |
| /tmp/uishots-vault-2521594160 | 2224 |
| /tmp/uishots-vault-2512895155 | 2224 |
| /tmp/uishots-vault-2496903718 | 2224 |
| /tmp/uishots-vault-2467971077 | 2224 |
| /tmp/uishots-vault-2420575254 | 2224 |
| /tmp/uishots-vault-2413788732 | 2224 |
| /tmp/uishots-vault-2374060439 | 2224 |
| /tmp/uishots-vault-2283132414 | 2224 |
| /tmp/uishots-vault-2269602853 | 2224 |
| /tmp/uishots-vault-2248943858 | 2224 |
| /tmp/uishots-vault-2241081696 | 2224 |
| /tmp/uishots-vault-2218292720 | 2224 |
| /tmp/uishots-vault-2217445629 | 2224 |
| /tmp/uishots-vault-2196843334 | 2224 |
| /tmp/uishots-vault-214915534 | 2224 |
| /tmp/uishots-vault-2117255775 | 2224 |
| /tmp/uishots-vault-2106871701 | 2224 |
| /tmp/uishots-vault-2091945071 | 2224 |
| /tmp/uishots-vault-2084266655 | 2224 |
| /tmp/uishots-vault-2076658063 | 2224 |
| /tmp/uishots-vault-2075405542 | 2224 |
| /tmp/uishots-vault-2065717935 | 2224 |
| /tmp/uishots-vault-20280203 | 2224 |
| /tmp/uishots-vault-2023302635 | 2224 |
| /tmp/uishots-vault-2011100651 | 2224 |
| /tmp/uishots-vault-1965713109 | 2224 |
| /tmp/uishots-vault-1960011115 | 2224 |
| /tmp/uishots-vault-1958387346 | 2224 |
| /tmp/uishots-vault-1927034244 | 2224 |
| /tmp/uishots-vault-1925421525 | 2224 |
| /tmp/uishots-vault-1837553752 | 2224 |
| /tmp/uishots-vault-1835966550 | 2224 |
| /tmp/uishots-vault-1828009035 | 2224 |
| /tmp/uishots-vault-1816092125 | 2224 |
| /tmp/uishots-vault-1813204413 | 2224 |
| /tmp/uishots-vault-1807079150 | 2224 |
| /tmp/uishots-vault-1793639539 | 2224 |
| /tmp/uishots-vault-1734225470 | 2224 |
| /tmp/uishots-vault-1708862640 | 2224 |
| /tmp/uishots-vault-1706045698 | 2224 |
| /tmp/uishots-vault-1651665512 | 2224 |
| /tmp/uishots-vault-165066240 | 2224 |
| /tmp/uishots-vault-1578967744 | 2224 |
| /tmp/uishots-vault-1550443014 | 2224 |
| /tmp/uishots-vault-1544188665 | 2224 |
| /tmp/uishots-vault-1522194342 | 2224 |
| /tmp/uishots-vault-1515490589 | 2224 |
| /tmp/uishots-vault-1514088627 | 2224 |
| /tmp/uishots-vault-1500845229 | 2224 |
| /tmp/uishots-vault-1442543009 | 2224 |
| /tmp/uishots-vault-1420320556 | 2224 |
| /tmp/uishots-vault-1385748735 | 2224 |
| /tmp/uishots-vault-1320950923 | 2224 |
| /tmp/uishots-vault-1310635135 | 2224 |
| /tmp/uishots-vault-1309244828 | 2224 |
| /tmp/uishots-vault-1300897999 | 2224 |
| /tmp/uishots-vault-1239628628 | 2224 |
| /tmp/uishots-vault-1225279702 | 2224 |
| /tmp/uishots-vault-1214310080 | 2224 |
| /tmp/uishots-vault-1196664952 | 2224 |
| /tmp/uishots-vault-1187646972 | 2224 |
| /tmp/uishots-vault-1176316891 | 2224 |
| /tmp/uishots-vault-1167025058 | 2224 |
| /tmp/uishots-vault-1134929994 | 2224 |
| /tmp/uishots-vault-1125823982 | 2224 |
| /tmp/uishots-vault-1105268063 | 2224 |
| /tmp/uishots-vault-1089671917 | 2224 |
| /tmp/uishots-vault-1083981084 | 2224 |
| /tmp/uishots-vault-103012829 | 2224 |
| /tmp/uishots-vault-102121245 | 2224 |
| /tmp/uishots-vault-1005904962 | 2224 |
| /tmp/uishots-vault-784474788 | 2220 |
| /tmp/uishots-vault-709876243 | 2220 |
| /tmp/uishots-vault-530983365 | 2220 |
| /tmp/uishots-vault-4229457504 | 2220 |
| /tmp/uishots-vault-4123757574 | 2220 |
| /tmp/uishots-vault-4116201916 | 2220 |
| /tmp/uishots-vault-3865719330 | 2220 |
| /tmp/uishots-vault-316091692 | 2220 |
| /tmp/uishots-vault-3120810351 | 2220 |
| /tmp/uishots-vault-3091649696 | 2220 |
| /tmp/uishots-vault-2936343030 | 2220 |
| /tmp/uishots-vault-2860815205 | 2220 |
| /tmp/uishots-vault-2771137144 | 2220 |
| /tmp/uishots-vault-2305450170 | 2220 |
| /tmp/uishots-vault-2119278531 | 2220 |
| /tmp/uishots-vault-2025305333 | 2220 |
| /tmp/uishots-vault-1477818982 | 2220 |
| /tmp/uishots-vault-1473270226 | 2220 |
| /tmp/uishots-vault-144696754 | 2220 |
| /tmp/uishots-vault-1429700011 | 2220 |
| /tmp/uishots-vault-1367813415 | 2220 |
| /tmp/uishots-vault-1022935929 | 2220 |
| /tmp/d2d_cursor_i9ofp9ti | 1624 |
| /tmp/d2lod-town-cache | 1392 |
| /tmp/d2lod-navlive-cache | 1392 |
| /tmp/d2lod-fiddyn-cache | 1392 |
| /tmp/fw | 1340 |
| /tmp/sv45-out | 1328 |
| /tmp/scoped_dirzjKb7z | 1324 |
| /tmp/scoped_dirvj1JLq | 1324 |
| /tmp/scoped_dirQoIOx2 | 1324 |
| /tmp/scoped_dirMiRwuq | 1324 |
| /tmp/scoped_dirf0Ax8t | 1324 |
| /tmp/scoped_dircvemsS | 1324 |
| /tmp/scoped_dirWRXAek | 1320 |
| /tmp/scoped_dirtJ8LWU | 1320 |
| /tmp/scoped_dirSeApV8 | 1320 |
| /tmp/scoped_dirrGBOra | 1320 |
| /tmp/scoped_dirD8UHI5 | 1320 |
| /tmp/scoped_dirlssccH | 1224 |
| /tmp/scoped_dirQUgxkv | 1220 |
| /tmp/scoped_direKC8aQ | 1208 |
| /tmp/scoped_dirEFzHCF | 1060 |
| /tmp/scoped_direOJRbD | 1048 |
| /tmp/townnpc-sc | 1036 |
| /tmp/scoped_diraGvM8Z | 1036 |

Everything under 1 MB: 62 996 entries (cap*, kotlin-daemon files, uishots-recipes and points, hist and cat json, Chrome temp dirs, journal json), about 0.9 GB.

## 7. Moves to the cold disk (second approval, 2026-12-10)

The cold disk (mounted ntfs3, no exec bit) takes data that needs no SSD speed. Method: rsync -rt --no-perms --no-owner --no-group of every file except executables over 100 KB (those stay on the SSD) and kept files, then the size of every copied file was compared to the source, only then the source copy was deleted and a MOVED stub file (name starts MOVED_TO_) written at the old path. Run directories under the proving-ground mirror keep their ledger.jsonl in place (pg-ledger-pull reads it). Skipped: git worktrees, dirs referenced by tools or the earned-run files (pv, pv3, featuresoak), anything with a running process. Nothing was deleted without a verified copy. Destination root: $D2_COLD_DIR/<area>/<path relative to the home dir>.

| area | GB moved | files |
|---|---|---|
| d2d-lab scratch | 10.95 | 86434 |
| pg-nightly provingground-out | 9.45 | 2711 |
| linuxsoak2/3 | 6.74 | 1861 |
| worktree provingground-out | 1.62 | 2466 |
| etdata | 0.66 | 703 |
| total | 29.41 | 94175 |

Cold disk after: 66 percent used, 1.6 TB free. Root disk after the moves: 173 GB free (90 percent).

| source | destination | files | GB |
|---|---|---|---|
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261203-234025 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261203-234025 | 218 | 0.727 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-013225 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-013225 | 102 | 0.274 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-020857 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-020857 | 182 | 1.112 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-025809 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-025809 | 10 | 0.012 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-025855 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-025855 | 10 | 0.011 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-025943 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-025943 | 9 | 0.054 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-030127 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-030127 | 9 | 0.007 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-030228 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-030228 | 9 | 0.006 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-030311 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-030311 | 6 | 0.006 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-030400 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-030400 | 6 | 0.006 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-030432 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-030432 | 6 | 0.864 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261204-234015 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261204-234015 | 218 | 0.464 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-000838 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-000838 | 95 | 0.378 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-002354 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-002354 | 10 | 0.014 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-002447 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-002447 | 10 | 0.012 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-002540 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-002540 | 15 | 0.060 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-002733 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-002733 | 9 | 0.007 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-002810 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-002810 | 9 | 0.007 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-002852 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-002852 | 6 | 0.006 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-002944 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-002944 | 6 | 0.007 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-003025 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-003025 | 74 | 0.157 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-004158 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-004158 | 8 | 0.012 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-004255 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-004255 | 26 | 0.025 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-004445 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-004445 | 29 | 0.033 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-004644 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-004644 | 8 | 1.222 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-033109 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-033109 | 15 | 0.013 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-033237 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-033237 | 15 | 0.012 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-033407 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-033407 | 15 | 0.010 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261205-234016 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261205-234016 | 377 | 0.744 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-010037 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-010037 | 15 | 0.063 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-010830 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-010830 | 11 | 0.041 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-011126 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-011126 | 264 | 0.490 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-021732 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-021732 | 5 | 0.565 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-061737 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-061737 | 15 | 0.011 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-061907 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-061907 | 15 | 0.018 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-062112 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-062112 | 15 | 0.026 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261206-234015 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261206-234015 | 228 | 0.409 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261207-003543 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261207-003543 | 204 | 0.366 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261207-020539 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261207-020539 | 189 | 0.267 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261207-032401 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261207-032401 | 185 | 0.268 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261207-043425 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261207-043425 | 8 | 0.600 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261207-060246 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261207-060246 | 15 | 0.018 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261207-060500 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261207-060500 | 15 | 0.025 |
| ~/.cache/d2-pg-nightly/tree/provingground-out/20261207-060751 | $D2_COLD_DIR/pg-nightly/.cache/d2-pg-nightly/tree/provingground-out/20261207-060751 | 15 | 0.020 |
| ~/.cache/linuxsoak3 | $D2_COLD_DIR/soak/.cache/linuxsoak3 | 1224 | 4.405 |
| ~/.cache/linuxsoak2 | $D2_COLD_DIR/soak/.cache/linuxsoak2 | 637 | 2.332 |
| ~/d2d-lab/sorcstr | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcstr | 32 | 2.752 |
| ~/d2d-lab/andy2 | $D2_COLD_DIR/d2d-lab/d2d-lab/andy2 | 410 | 1.442 |
| ~/d2d-lab/arenarun | $D2_COLD_DIR/d2d-lab/d2d-lab/arenarun | 1073 | 0.962 |
| ~/d2d-lab/sorcproof2 | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcproof2 | 26 | 0.480 |
| ~/d2d-lab/palproof5 | $D2_COLD_DIR/d2d-lab/d2d-lab/palproof5 | 21 | 0.428 |
| ~/d2d-lab/sorcproof3 | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcproof3 | 13 | 0.404 |
| ~/d2d-lab/sorcproof4 | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcproof4 | 17 | 0.392 |
| ~/d2d-lab/imgroll3 | $D2_COLD_DIR/d2d-lab/d2d-lab/imgroll3 | 25129 | 0.230 |
| ~/d2d-lab/sq4 | $D2_COLD_DIR/d2d-lab/d2d-lab/sq4 | 19 | 0.285 |
| ~/d2d-lab/sorcseed13 | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcseed13 | 17 | 0.250 |
| ~/d2d-lab/imgroll4 | $D2_COLD_DIR/d2d-lab/d2d-lab/imgroll4 | 25448 | 0.241 |
| ~/d2d-lab/paladinproof | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinproof | 18 | 0.295 |
| ~/d2d-lab/palproof3 | $D2_COLD_DIR/d2d-lab/d2d-lab/palproof3 | 30 | 0.268 |
| ~/d2d-lab/palproof2 | $D2_COLD_DIR/d2d-lab/d2d-lab/palproof2 | 24 | 0.260 |
| ~/d2d-lab/palproof1 | $D2_COLD_DIR/d2d-lab/d2d-lab/palproof1 | 22 | 0.259 |
| ~/d2d-lab/paladinlate | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinlate | 42 | 0.246 |
| ~/d2d-lab/palandy | $D2_COLD_DIR/d2d-lab/d2d-lab/palandy | 11 | 0.217 |
| ~/d2d-lab/labops3-zm | $D2_COLD_DIR/d2d-lab/d2d-lab/labops3-zm | 8383 | 0.119 |
| ~/d2d-lab/paladintomefix | $D2_COLD_DIR/d2d-lab/d2d-lab/paladintomefix | 8 | 0.149 |
| ~/d2d-lab/fightrowdiag | $D2_COLD_DIR/d2d-lab/d2d-lab/fightrowdiag | 12703 | 0.113 |
| ~/d2d-lab/sorcnew2 | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcnew2 | 10 | 0.128 |
| ~/d2d-lab/sorcnew | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcnew | 10 | 0.122 |
| ~/d2d-lab/imgroll3c | $D2_COLD_DIR/d2d-lab/d2d-lab/imgroll3c | 12576 | 0.112 |
| ~/d2d-lab/sorcenergy | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcenergy | 10 | 0.117 |
| ~/d2d-lab/paladinhammer2 | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinhammer2 | 9 | 0.109 |
| ~/d2d-lab/sorcproof | $D2_COLD_DIR/d2d-lab/d2d-lab/sorcproof | 20 | 0.104 |
| ~/d2d-lab/paladinhammer3 | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinhammer3 | 17 | 0.092 |
| ~/d2d-lab/palact2rows | $D2_COLD_DIR/d2d-lab/d2d-lab/palact2rows | 11 | 0.089 |
| ~/d2d-lab/paladinhammer | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinhammer | 6 | 0.081 |
| ~/d2d-lab/paladinrerun | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinrerun | 8 | 0.057 |
| ~/d2d-lab/skpround2 | $D2_COLD_DIR/d2d-lab/d2d-lab/skpround2 | 24 | 0.033 |
| ~/d2d-lab/skp1292 | $D2_COLD_DIR/d2d-lab/d2d-lab/skp1292 | 17 | 0.028 |
| ~/d2d-lab/labops2-fs | $D2_COLD_DIR/d2d-lab/d2d-lab/labops2-fs | 12 | 0.002 |
| ~/d2d-lab/skpround3 | $D2_COLD_DIR/d2d-lab/d2d-lab/skpround3 | 7 | 0.010 |
| ~/d2d-lab/teleportproof | $D2_COLD_DIR/d2d-lab/d2d-lab/teleportproof | 8 | 0.009 |
| ~/d2d-lab/paladinhammer4 | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinhammer4 | 9 | 0.009 |
| ~/d2d-lab/skpassa | $D2_COLD_DIR/d2d-lab/d2d-lab/skpassa | 10 | 0.007 |
| ~/d2d-lab/paladinproof-p0 | $D2_COLD_DIR/d2d-lab/d2d-lab/paladinproof-p0 | 7 | 0.001 |
| ~/d2d-lab/teleportnav | $D2_COLD_DIR/d2d-lab/d2d-lab/teleportnav | 8 | 0.005 |
| ~/d2d-lab/skprerun1 | $D2_COLD_DIR/d2d-lab/d2d-lab/skprerun1 | 1 | 0.000 |
| ~/d2d-lab/skpdruid | $D2_COLD_DIR/d2d-lab/d2d-lab/skpdruid | 2 | 0.000 |
| ~/d2d-lab/skpbarb | $D2_COLD_DIR/d2d-lab/d2d-lab/skpbarb | 1 | 0.000 |
| ~/d2d-lab/setupequip | $D2_COLD_DIR/d2d-lab/d2d-lab/setupequip | 1 | 0.000 |
| ~/d2d-lab/necrosummons | $D2_COLD_DIR/d2d-lab/d2d-lab/necrosummons | 2 | 0.000 |
| ~/d2d-lab/labops3b-out | $D2_COLD_DIR/d2d-lab/d2d-lab/labops3b-out | 3 | 0.000 |
| ~/d2d-lab/labops3a-out | $D2_COLD_DIR/d2d-lab/d2d-lab/labops3a-out | 3 | 0.000 |
| ~/d2d-lab/labops3c-out | $D2_COLD_DIR/d2d-lab/d2d-lab/labops3c-out | 2 | 0.000 |
| ~/d2d-lab/labops2c-out | $D2_COLD_DIR/d2d-lab/d2d-lab/labops2c-out | 10 | 0.000 |
| ~/d2d-lab/labops2b-out | $D2_COLD_DIR/d2d-lab/d2d-lab/labops2b-out | 11 | 0.000 |
| ~/d2d-lab/labops2a-out | $D2_COLD_DIR/d2d-lab/d2d-lab/labops2a-out | 10 | 0.000 |
| ~/d2d-lab/bundles | $D2_COLD_DIR/d2d-lab/d2d-lab/bundles | 1 | 0.032 |
| ~/d2d-lab/g6 | $D2_COLD_DIR/d2d-lab/d2d-lab/g6 | 144 | 0.007 |
| ~/d2d-lab/gemini-home | $D2_COLD_DIR/d2d-lab/d2d-lab/gemini-home | 15 | 0.000 |
| ~/d2d-lab/night-logs-20261128 | $D2_COLD_DIR/d2d-lab/d2d-lab/night-logs-20261128 | 3 | 0.000 |
| ~/code/d2lod-wt/labops2/provingground-out | $D2_COLD_DIR/worktree-pgout/code/d2lod-wt/labops2/provingground-out | 1516 | 0.658 |
| ~/code/d2lod-wt/labops3/provingground-out | $D2_COLD_DIR/worktree-pgout/code/d2lod-wt/labops3/provingground-out | 414 | 0.645 |
| ~/code/d2lod-wt/navproof/provingground-out | $D2_COLD_DIR/worktree-pgout/code/d2lod-wt/navproof/provingground-out | 524 | 0.300 |
| ~/code/d2lod-wt/skpdruid/provingground-out | $D2_COLD_DIR/worktree-pgout/code/d2lod-wt/skpdruid/provingground-out | 12 | 0.017 |
| ~/code/d2lod-wt/etdata | $D2_COLD_DIR/etdata/code/d2lod-wt/etdata | 703 | 0.656 |

To restore one: `rsync -rt $D2_COLD_DIR/<area>/<path>/ <old path>/` and remove the stub. Not moved though large (needs owner): the earned-run summaries (30.9 GB, read by compare scripts), the tick run dirs (9.0 GB, 2 days old), the act*refresh dirs (2.3 GB), the fork build trees and fork worktrees (hot dir), the slots pg-pg dirs (hot dir), the d2d-lab pv, pv3 and featuresoak dirs (registered worktrees or referenced).

## 7. Pass 3 (owner approved removing the old fork leftovers and the labrun mirror, 2026-12-10)

### 7a. Fork worktrees: 111 removed with plain `git worktree remove` (no --force). Each was clean, its HEAD was contained in a ref of the fork private remote after a fresh fetch (recoverable from there), unchanged for 24 h, no process cwd, not named in fork-pins.json, tools/ or docs/process. 5.4 GB. The 53 prunable entries (missing dirs) were pruned. Skipped: 19 dirty, 17 unpushed, 7 recent, wt-durielhf (protected), 7 referenced or in use. Branch and short commit before removal (V):

| path | branch | commit |
|---|---|---|
| ~/d2d-lab/fork/wt-atomicsave | didle/atomic-save-20261128 | 69e8e62a7b |
| ~/d2d-lab/fork/wt-b2r3-A | local/batch2-mana-teleport | dc6618aeb2 |
| ~/d2d-lab/fork/wt-b2r3-B | local/batch2-monsterdmg-pr | bbd339addc |
| ~/d2d-lab/fork/wt-batch2-minmana | local/batch2-minmana | 82f8d3e463 |
| ~/d2d-lab/fork/wt-batch2-monsterdmg | local/batch2-monsterdmg | 6f9ded7cf4 |
| ~/d2d-lab/fork/wt-batch2-teleport | local/batch2-teleport | d2572d6c2f |
| ~/d2d-lab/fork/wt-batchc-r6 | local/batch2-C-r6 | 1f4773f3c5 |
| ~/d2d-lab/fork/wt-bundlefinal | local/bundle-final | 48faf360c0 |
| ~/d2d-lab/fork/wt-bundlefinal-base | (detached) | bdc1eb02b5 |
| ~/d2d-lab/fork/wt-cheats | lab-cheats | 6320d674f8 |
| ~/d2d-lab/fork/wt-cheats2 | lab-cheats2 | f35516bf28 |
| ~/d2d-lab/fork/wt-cheats3 | lab-cheats3 | 2266a5efeb |
| ~/d2d-lab/fork/wt-click | lab-click-modifier | dc1bcf48b3 |
| ~/d2d-lab/fork/wt-crfix3 | local/bundle-3 | f68c3e0d06 |
| ~/d2d-lab/fork/wt-crfix3-stage | stage/bundle-3 | 053a050783 |
| ~/d2d-lab/fork/wt-crfix4 | local/bundle-4 | 9ea8af57ea |
| ~/d2d-lab/fork/wt-crfix4-stage | stage/bundle-4 | d5eda66d93 |
| ~/d2d-lab/fork/wt-debugskills | lab-debug-skills | d9b96c2ba6 |
| ~/d2d-lab/fork/wt-devp17 | didle/devp17-20261121 | eba3306cde |
| ~/d2d-lab/fork/wt-devp8 | sandbox-devp8 | dbaf61fa7a |
| ~/d2d-lab/fork/wt-devp9 | didle/rebase-20261115 | fabae9359a |
| ~/d2d-lab/fork/wt-f14msvc | fix/F14-msvc | 77efffe609 |
| ~/d2d-lab/fork/wt-fiddocs | didle/fidelity-docs-fetishfix | f0c5adb982 |
| ~/d2d-lab/fork/wt-forkcube | forkcube | 5619dac3bc |
| ~/d2d-lab/fork/wt-framefeed | d2d.lab3-framefeed | 80cc7adc12 |
| ~/d2d-lab/fork/wt-gb | local/ground-burst-v1 | 73ca62cf53 |
| ~/d2d-lab/fork/wt-gb-base | (detached) | b04d6d0f81 |
| ~/d2d-lab/fork/wt-gb-up | (detached) | cb716f1021 |
| ~/d2d-lab/fork/wt-heroless | didle/drlg-heroless | 53b1e1447a |
| ~/d2d-lab/fork/wt-iconorig | fork-only/icon-original | a392bcbd67 |
| ~/d2d-lab/fork/wt-integrate-20261129 | didle/integrate-20261129 | 1475e48286 |
| ~/d2d-lab/fork/wt-itemgen-cubemods | itemgen-cubemods | 03f0839c44 |
| ~/d2d-lab/fork/wt-itemgen-fix3 | itemgen-fix3 | 3f26aaede0 |
| ~/d2d-lab/fork/wt-itemgen-rare | itemgen-rare | 63f7e76a95 |
| ~/d2d-lab/fork/wt-itemgen-trace | itemgen-trace | 6c09f378fc |
| ~/d2d-lab/fork/wt-itemgen-upgrade | itemgen-upgrade | 583ce99098 |
| ~/d2d-lab/fork/wt-itemverbs | didle/item-verbs | 1f136abb4a |
| ~/d2d-lab/fork/wt-lab | lab | 07453d1502 |
| ~/d2d-lab/fork/wt-lab2 | lab2 | 3cbf2743a2 |
| ~/d2d-lab/fork/wt-lab2stats | lab2-stats | d68ff0389d |
| ~/d2d-lab/fork/wt-lab3 | lab3 | 8b649b5e6b |
| ~/d2d-lab/fork/wt-lab4 | lab4 | 4a90173ac4 |
| ~/d2d-lab/fork/wt-lab5 | lab5 | 217dd20f56 |
| ~/d2d-lab/fork/wt-lab6 | lab6 | e417d2b855 |
| ~/d2d-lab/fork/wt-labverbs23 | didle/labverbs-20261123 | b3c6b775bd |
| ~/d2d-lab/fork/wt-ladderflag | didle/ladderflag | d3faa3bb27 |
| ~/d2d-lab/fork/wt-line-ci | didle/line-ci | aa6aeed0cb |
| ~/d2d-lab/fork/wt-line-ci2 | didle/line-ci2 | 46e28cb26e |
| ~/d2d-lab/fork/wt-line-ci3 | didle/line-ci3 | 96456a4273 |
| ~/d2d-lab/fork/wt-line-ci4 | didle/line-ci4 | 1b705b28d5 |
| ~/d2d-lab/fork/wt-line-ci5 | didle/line-ci5 | e05999a973 |
| ~/d2d-lab/fork/wt-line-prep | didle/line-prep | e7c0970e84 |
| ~/d2d-lab/fork/wt-mac-artifact | didle/mac-artifact | 85da5254ec |
| ~/d2d-lab/fork/wt-mac-lab | didle/mac-lab | b7efbc3aef |
| ~/d2d-lab/fork/wt-missilediff-up | pr/missile-record | 28400999ec |
| ~/d2d-lab/fork/wt-missilepoison | pr/missile-combined | 11bc2c4d9b |
| ~/d2d-lab/fork/wt-monfid1 | didle/monfid1-arach | 9871b4fefc |
| ~/d2d-lab/fork/wt-monsterpace-base | (detached) | 6935cf649e |
| ~/d2d-lab/fork/wt-mp-clean | local/monsterpace-clean | eeebb4b6a5 |
| ~/d2d-lab/fork/wt-mpa | local/monsterpace-a | 260eb34f49 |
| ~/d2d-lab/fork/wt-mpb | local/monsterpace-b-velocity | 8a77a4abab |
| ~/d2d-lab/fork/wt-mpb2 | local/monsterpace-b-v2 | 25ed5cf15e |
| ~/d2d-lab/fork/wt-mpb2-base | (detached) | 5df5437226 |
| ~/d2d-lab/fork/wt-mpb2-final | fix/monster-base-velocity | f8447aff28 |
| ~/d2d-lab/fork/wt-mpbase | (detached) | 3be426d384 |
| ~/d2d-lab/fork/wt-mpla | local/monsterpace-lab-a | b7d9feb3de |
| ~/d2d-lab/fork/wt-mplb | local/monsterpace-lab-base | 0e613753eb |
| ~/d2d-lab/fork/wt-mplv | local/monsterpace-lab-b | 4e64f2270e |
| ~/d2d-lab/fork/wt-nexthit | lab-nexthit | 2c6c4a1a65 |
| ~/d2d-lab/fork/wt-nmlevel | local/nmlevel | 9672fc6c0e |
| ~/d2d-lab/fork/wt-nmlv2 | local/nmlevel-v2 | 461afdcfe6 |
| ~/d2d-lab/fork/wt-nmlv3 | local/nmlevel-v5 | 945628694c |
| ~/d2d-lab/fork/wt-nmlv3-lab | local/nmlevel-v3-labhead | 68d80ddacb |
| ~/d2d-lab/fork/wt-nocursor | d2d.lab3-nocursor | c418e235d7 |
| ~/d2d-lab/fork/wt-oracleport-A | local/batch2-A-r4 | ac3193f2c2 |
| ~/d2d-lab/fork/wt-oracleport-B | local/batch2-B-r1 | b6d1be244e |
| ~/d2d-lab/fork/wt-playerroll-lab | local/playerroll-lab | 51e4eb1e1f |
| ~/d2d-lab/fork/wt-port | lab-port-148 | 3a62937103 |
| ~/d2d-lab/fork/wt-prep | prep/I5 | f0ee0a8c41 |
| ~/d2d-lab/fork/wt-prep-f1 | prep/F1 | 8e4aed8a69 |
| ~/d2d-lab/fork/wt-prep-f14 | prep/F14 | 5b4d24c3b7 |
| ~/d2d-lab/fork/wt-proenplayerroll | fix/player-missile-damage-roll | 7d4f6f0e81 |
| ~/d2d-lab/fork/wt-questverbs | didle/quest-verbs | b5e2e924c5 |
| ~/d2d-lab/fork/wt-rebase-20261128 | didle/rebase-20261128 | df517276aa |
| ~/d2d-lab/fork/wt-rebase-20261205 | didle/rebase-20261205 | 4a766efabb |
| ~/d2d-lab/fork/wt-rebase-20261205-fix | didle/rebase-20261205-fix | 1eacba09ab |
| ~/d2d-lab/fork/wt-rebase1113 | didle/rebase-20261114b | 7589165045 |
| ~/d2d-lab/fork/wt-recallsorc | didle/recallsorc-20261122 | 09cfe8eb61 |
| ~/d2d-lab/fork/wt-repairgate | local/vendor-repair-gate-v3 | f036048786 |
| ~/d2d-lab/fork/wt-respec-gold | didle/respec-gold-20261208 | bd4dcbf6f9 |
| ~/d2d-lab/fork/wt-skmelee3 | local/skmelee3-v1 | 81b7a0a0d5 |
| ~/d2d-lab/fork/wt-sm3b-d1 | local/skmelee3-d1-final | 46ced89a96 |
| ~/d2d-lab/fork/wt-sorc-lseq | local/sorc-lightning-seq | e4cf2253a5 |
| ~/d2d-lab/fork/wt-stepverbs | didle/stepverbs-20261123 | bd448c4d01 |
| ~/d2d-lab/fork/wt-up1113 | (detached) | 73bf565b0e |
| ~/d2d-lab/fork/wt-upstream-10cc534 | (detached) | 10cc53438f |
| ~/d2d-lab/fork/wt-vnl-base | (detached) | 3be426d384 |
| ~/d2d-lab/fork/wt-vnl-head | (detached) | 945628694c |
| ~/d2d-lab/fork/wt-vnl-labbase | (detached) | abbc4efff6 |
| ~/d2d-lab/fork/wt-vnl-labhead | (detached) | 68d80ddacb |
| ~/d2d-lab/pv2/w/F1 | (detached) | 8e4aed8a69 |
| ~/d2d-lab/pv2/w/F14fix | prep/F14-fix | 5a66df37f6 |
| ~/d2d-lab/pv4/wt-nr | final/itemgen-nr | e677b98f6d |
| ~/d2d-lab/pv4/wt-o-F1 | (detached) | df10c527e1 |
| ~/d2d-lab/pv4/wt-o-F14 | (detached) | daf01dbed1 |
| ~/d2d-lab/pv4/wt-o-L2 | (detached) | 7ceca4ac30 |
| ~/d2d-lab/pv4/wt-o-itemgen | (detached) | c14ee4a5e0 |
| ~/d2d-lab/pv4/wt-o-nr | (detached) | e677b98f6d |
| ~/d2d-lab/pv4/wt-seed | fix/itemgen-seed | 18dbc874fb |
| ~/d2d-lab/respecdriver/wt-fork | didle/respec-verb | 07a5adcc54 |
| ~/d2d-lab/wt-line-ci6 | didle/line-ci6 | ecee7dc3bf |

### 7b. fork build-* trees: 51 directories removed (rm -rf on the realpath, each checked to be under ~/d2d-lab/fork/build-*). Older than 14 d, no file changed in 24 h, not named in tools/, docs/process, fork-pins.json or the labrun and d2* caches. Kept: build-didle-rebase-20261208 (running process), build-rebase-20261130, build-line*. 8.43 GB, rebuildable (U).

- build-nocursor
- build-lab2
- build-rg-head
- build-propenmonsterpacea
- build-sm3b-md12
- build-sm3b-d2
- build-bundlefinal-probe
- build-rg-base
- build-click
- build-up1113
- build-playerroll-head
- build-sm3b-base
- build-mpb2-labbase
- build-sm3b-d12
- build-mpb2-labhead
- build-sm3b-md2
- build-vnl-base
- build-vnl-labbase
- build-gb-head
- build-freezeresume
- build-lab6
- build-sm3b-md1
- build-debugskills
- build-nmlevel-labhead
- build-nmlevel-labbase
- build-vnl-labhead
- build-nexthit
- build-nm5-base
- build-cheats2
- build-nexthit-before
- build-port
- build-sm3b-d1
- build-propenplayerroll
- build-framefeed
- build-nmlevel-base
- build-vnl-head
- build-batch2-monsterdmg
- build-forkarmor-phead
- build-gb-base
- build-nm6-tests
- build-nexthit2
- build-mpb2-base
- build-cheats3
- build-forkarmor-pbase
- build-playerroll-lab
- build-bundlefinal
- build-nmlevel
- build-nm5-head
- build-nm5-tests
- build-labverbs
- build-mpb2

### 7c. ~/labrun

- the repo mirror under ~/labrun (the code dir, regenerated by rsync --delete on the next labrun run): 6.4 GB removed. No job was running on this host. Kept the d2d-lab and gate mirrors (tonight's recert may use them).
- scratch-fidoracle, scratch-fidpr2, scratch-fidrevive, scratch-fidverify (Nov 7 fidelity scratch, 1.3 GB, not regenerable): copied to $D2_COLD_DIR/labrun/ with rsync -a, verified with an rsync -c dry run (0 differences each), then removed; stubs <name>.MOVED.txt in the old place.

After pass 3: df / 306 GB free (82 percent); du ~/d2d-lab 75 GB (was 88), du ~/labrun 1.4 GB (was 8.9).
