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
