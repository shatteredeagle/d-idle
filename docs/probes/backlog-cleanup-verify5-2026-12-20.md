# Backlog cleanup, shard verify5, 2026-12-20

> status: current (card bcleanverify5). Running table of the 92 Verify cards of shard verify5; read-only evidence from git, docs/probes and local test runs (go test -p 1 -count=1 on the tower builder, tools/*_test.sh on the head box, all 2026-12-20, V). Tags: V run or read here, U not checked.

Rules applied: ADR 0031 (synthetic proof replaces a user look) closes page, API, tool and data cards on a passing offline test; Act 3-5 and Barbarian live checks are parked behind the freeze; Act 1 and 2 behaviour cards stay Verify with a precise live_check.

| TASK | old status | new status | lane/verified | one-line reason and evidence | open question |
|---|---|---|---|---|---|
| TASK-25709 didleon | Verify | Verify | next | next bundle soak (Mac or Linux stand-in): grep the d2d log for 'ladder runewords: on (d.idle mode)' and the info line overlay=<hash8>; success = both  |  |
| TASK-25736 questnext | Verify | Done | offline | offline-verified: go test ./internal/questboard ./internal/watch ok 2026-12-20 (next and Journey text, fixtures Paladin and Sorceress); display only,  |  |
| TASK-25748 winsmoke | Verify | Done | live | verified live: Windows smoke of the 0.1.6 bundle ran 30 of 30 samples, 0 deaths, GATE G4 MET (docs/probes/windows-smoke-0.1.6-2026-12-10.md); tools/wi |  |
| TASK-25755 strfloor | Verify | Verify | next | earned Sorceress fresh run (level.fresh-andariel-sorc-b-recert): by clvl 4 Str 12 and by clvl 8 a worn body armor in the snapshot; success = both in b |  |
| TASK-25760 playcap | Verify | Done | live | verified live in the 0.1.6 Mac bundle soak: playcap enabled=true remainingSec=0 parked=true with the playcap:parked attention id and a clean park at t |  |
| TASK-25769 qwait | Verify | Verify | next | earned andyrecert drain night: bot.log has 'quest board: hold needs_potions' followed by a town trip for the route kit and NO 'gave up after 3 tries:  |  |
| TASK-25771 vaulttab | Verify | Verify | next | vault ledger move lines after a manual Tidy on an earned hero and the town-visit tidy log line (loot.vaultTidyAuto); needs a hero past the auto_vault_ |  |
| TASK-25772 vaulttip3 | Verify | Done | offline | offline-verified: go test ./internal/watch ./cmd/d2bot ok 2026-12-20 (tooltip quote fallback and statdesc per-kind tests); page behaviour, ADR 0031 (s |  |
| TASK-25773 vaultwords | Verify | Done | offline | offline-verified: go test ./internal/watch ok 2026-12-20 (DOM goldens vault_identall and vault_cube); page text, ADR 0031 (synthetic proof replaces a  |  |
| TASK-25774 vaultorders | Verify | Done | offline | offline-verified: go test ./internal/watch ./cmd/d2bot ok 2026-12-20 (DOM golden vault_orders, parked banner from the playcap state); the park itself  |  |
| TASK-26411 resistown | Verify | Verify | later | Nightmare hero: board reason reads 'have a weak resist (<res> resist N after the Nightmare penalty, need 20)'; needs a hero in Nightmare, so it waits  |  |
| TASK-26412 drills | Verify | Done | offline | offline-verified: tools/updatedrill_test.sh and tools/firsthourcheck_test.sh pass (2026-12-20); the real 0.1.5 to 0.1.6 update ran later on a real cli |  |
| TASK-26531 updrun | Verify | Done | live | verified live by the later real drill: the real 0.1.5 client updated to 0.1.6, data rule holds, rollback ok, GATE G5 MET (docs/probes/update-drill-rea |  |
| TASK-27312 placerwire | Verify | Verify | next | row vault.placer-player-chain (TASK-27380) run live GREEN with writes after start 0: an Equip that displaces a piece lands the piece on a tab, not the |  |
| TASK-27330 updrillfix | Verify | Done | offline | offline-verified: tools/updatedrill_test.sh ok 2026-12-20 (stage-only fake fails assertion 3); stand-in drill record docs/probes/update-drill-standin- |  |
| TASK-27380 placerlive | Verify | Verify | next | night window: tools/provingground command in docs/probes/placer-live-2026-12-10.md for row vault.placer-player-chain; success = GREEN, writes after st |  |
| TASK-27520 andyrecert | Verify | Verify | now | G1: the 20 control rows (10 Paladin, 10 Sorceress) through tools/provingground/andyrecert.sh; judge prints 'kills x of 10' per class and the GATE G1 l | G1 needs 8 of 10 earned kills per class: Paladin has 1, Sorceress 0 recorded |
| TASK-27801 nightv2 | Verify | Done | offline | offline-verified: dry runs and bash -n; the parametrised drain (ANDY_WIN_START, ANDY_SLOTS) was then used by the andyrecert night runs of 2026-12-15 a |  |
| TASK-28171 g7synth | Verify | Done | offline | offline-verified: go test -run SyntheticBaal ./cmd/d2bot ok 2026-12-20; synthetic save, mechanics only, gate G7 MET (synthetic) by owner decision 2026 |  |
| TASK-29310 g3prep | Verify | Done | offline | offline-verified: tools/macsoak-gate-evidence_test.sh ok 2026-12-20; the script produced the body of docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md |  |
| TASK-29320 g2prep | Verify | Done | offline | offline-verified: tools/linuxsoak-gate-evidence_test.sh ok 2026-12-20; G2 judged in docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md (GATE G2: MET) |  |
| TASK-29400 g2rejudge | Verify | Done | offline | offline-verified: tools/macsoak_test.sh ok 2026-12-20; the record docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md carries GATE G2: MET. |  |
| TASK-29801 hcwire | Verify | Done | offline | offline-verified: go test ./internal/boss ./internal/combat ./cmd/d2bot ok 2026-12-20 (hcwire tests, both modes, Paladin and Sorceress); zero diff wit |  |
| TASK-29950 hopreview | Verify | Verify | next | night row drill.act1.kill-to-sail (CHEATED mechanics set): success = the hero reaches Lut Gholein through the boat dialog with no stuck dialog; read t |  |
| TASK-30512 act34auto | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-30720 act3town | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-31622 act3portal | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-32633 cfgorder | Verify | Done | offline | offline-verified: go test ./internal/bot -run TunerOrder and cmd/d2bot TestMergeSitesAgree ok 2026-12-20; a precedence table is an offline property. |  |
| TASK-32634 radfix | Verify | Done | offline | offline-verified: comments only, no behaviour change (effcfg hash equal before and after); the measured-change candidates B1 and B3 in the result are  |  |
| TASK-34010 macE | Verify | Done | offline | obsolete: run E died under set -u (TASK-44302) and was replaced by runs F and G; G3 was judged and waived in docs/probes/mac-soak-0.1.6-rc-bound-2026- |  |
| TASK-36101 padfix | Verify | Verify | later | Arcane Sanctuary pad hop in an Act 2 run (Paladin); success = a bot.log line for each pad jump and the summoner reached; needs a hero in Act 2 |  |
| TASK-38101 hopwords | Verify | Done | offline | offline-verified: comments and docs only; the row gating itself is in TASK-42300 which stays open for its live check. |  |
| TASK-41301 capdata | Verify | Done | offline | offline-verified: the B8 legal-cap lint and the ratchet run in CI and pass (go test ./internal/buildlint ./internal/plandata ./internal/agency ok 2026 |  |
| TASK-42300 w-hop | Verify | Verify | next | same night row as TASK-29950 (drill.act1.kill-to-sail) plus the Act 1 to 2 hop in an earned run: hop log line, no ErrHopRowAbsent; Nightmare and Hell  |  |
| TASK-42500 w-act3 | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-42600 w-act4 | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-43100 drillrows | Verify | Done | offline | offline-verified: data-only rows, go test ./cmd/d2scenario ./internal/scenario ok 2026-12-20; running the rows is tracked by the cards that name them  |  |
| TASK-43301 w-act5 | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-43302 wseals | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-43401 wstairs | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-44000 g7faithful | Verify | Done | offline | offline-verified: go test -run SyntheticBaal ./cmd/d2bot ok 2026-12-20 (word 0x2001, progression 5 x (d+1)); still a synthetic save by owner decision, |  |
| TASK-44100 baalrestart | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-44302 macsoakfix2 | Verify | Done | offline | offline-verified: tools/macsoak_test.sh ok 2026-12-20 (lastnote initialised); later runs F and G ran with the fix (docs/probes/mac-soak-runG-2026-12-1 |  |
| TASK-44400 act3chain | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-44901 w-tidy1 | Verify | Done | offline | offline-verified on main 2026-12-17 (card result) and again 2026-12-20: go test ./internal/watch ok incl. TestVaultTidy; ADR 0031 (synthetic proof rep |  |
| TASK-45200 saveedit | Verify | Done | offline | offline-verified: go test ./internal/scenario ./cmd/d2scenario ok 2026-12-20 (save-edit reads back raw offsets, Paladin and Sorceress, three difficult |  |
| TASK-45401 m4relaunch | Verify | Done | offline | offline-verified: go test ./cmd/d2scenario ok 2026-12-20 (TestRunResumeTapsOnTheVirtualCadence); tapper harness only, record docs/probes/m4-act2-armin |  |
| TASK-45900 gidskip | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-46800 nophone | Verify | Done | offline | offline-verified: go test ./internal/d2dinput ./cmd/didlebundle ok 2026-12-20 (TestStartScrubsSentryEnv, TestBundleNeverEnablesCrashReports, red befor |  |
| TASK-46900 act2chain | Verify | Verify | later | Act 2 earned Paladin run: the tomb scan starts at the hinted tomb (log line of the first explored tomb equals the hint); open box 3 (Canyon journal po |  |
| TASK-47500 whywait | Verify | Verify | next | GET /api/glance on a hero held below the Monastery level: needs row id training:<quest>, kind info, text 'opens at clvl 10 (you are clvl N)' |  |
| TASK-48601 w-dualwield | Verify | Deferred | parked | Barbarian is frozen (AGENTS.md Freeze: no third class). Unfreeze: the owner lifts the class freeze and Paladin and Sorceress are green; then run a Bar |  |
| TASK-48802 guirun | Verify | Done | offline | offline-verified: tools/guirun_test.sh ok 2026-12-20 (fakes); rule in docs/process/gui-drill-isolation.md. |  |
| TASK-49101 routetable | Verify | Done | offline | offline-verified: TestRouteTable passes (2026-12-20); server-only, nothing live to see. |  |
| TASK-49801 buildstamp | Verify | Done | offline | offline-verified: tools/buildstamp_test.sh ok 2026-12-20 (hashes path, mode and content of every file and symlink); the Mac check is the next bundle b |  |
| TASK-49900 w-barb019 | Verify | Deferred | parked | Barbarian is frozen (AGENTS.md Freeze: no third class). Unfreeze: the owner lifts the class freeze and Paladin and Sorceress are green; then run the B |  |
| TASK-50900 tapskip | Verify | Done | offline | offline-verified: go test ./cmd/d2scenario ok 2026-12-20; tapskip default(2) is in use in the earned runs (RUN.txt lines cited in docs/probes/earned-a |  |
| TASK-50901 bosscap | Verify | Verify | later | earned run where an optional quest fails 12 slices: log line 'quest board: gave up spending gold on <quest>' and no boss purse draw afterwards; succes |  |
| TASK-51602 fluttermac | Verify | Done | offline | measured on the lab Mac, results in docs/research/ui-mac-window-flutter-2026-12-10.md; the owner's toolkit choice (Flutter, ADR 0038) rests on this an |  |
| TASK-51604 uifair | Verify | Done | offline | measured offscreen on both OSes, 30 pictures and metrics in docs/research/data/ui-fair; research record, nothing to run live. |  |
| TASK-51605 gidfix | Verify | Done | offline | closed: the decomp78 claim was retracted and the candidate dropped (docs/upstream/pack-inventory-2026-12-17.md lists gidbinn-drop-trigger as DROPPED 2 |  |
| TASK-52201 nofallback | Verify | Done | offline | offline-verified: go test ./internal/bot ok 2026-12-20 (TestStepsForUnknownClassNoFallback, red on old code); no live behaviour for the two shipped cl |  |
| TASK-52400 mercplayer | Verify | Verify | later | earned Act 2 run with merc.autoHire off by default: needs rows merc:dead and merc:claim on /api/glance after a merc death; success = row present and R | merc.autoHire default 0: is the dark knob row filed? |
| TASK-52600 w-act3b | Verify | Deferred | parked | Act 3-5 live check parked: Act 3-5 stays frozen until a class is green in Act 2 and then Act 3 (owner rule b, coordinator brief 2026-12-20; AGENTS.md Freeze). Unfreeze: Paladin green |  |
| TASK-52601 prnext | Verify | Done | offline | closed: independent verification PASS WITH CHANGES (docs/probes/meshif-pr-verification-2026-12-10.md), changes applied in TASK-53102, and the PR was m |  |
| TASK-52900 meshverify | Verify | Done | offline | closed: verdict PASS WITH CHANGES recorded; the PR merged upstream (#1042, docs/upstream/pack-inventory-2026-12-17.md). |  |
| TASK-53102 meshfix | Verify | Done | offline | closed: changes applied (48-row oracle, 0 of 48 after) and the PR merged upstream (#1042, docs/upstream/pack-inventory-2026-12-17.md). |  |
| TASK-53104 w-barb019c | Verify | Deferred | parked | Barbarian is frozen (AGENTS.md Freeze: no third class). Unfreeze: the owner lifts the class freeze and Paladin and Sorceress are green; then run the a |  |
| TASK-53600 bosscapneeds | Verify | Verify | later | same trigger as TASK-50901: GET /api/glance has needs row quest:gaveup:<id>; Try again lifts the cap and clears it |  |
| TASK-53601 w-rogue | Verify | Verify | next | earned drain night: bot.log line 'merc: free rogue claim blocked' carries a gate=<reason>; success = the reason names the blocking gate (the line is a |  |
| TASK-54002 capdata2 | Verify | Done | offline | offline-verified: B8 lint green on all seven tables (go test ./internal/buildlint ./internal/plandata ./internal/agency ok 2026-12-20); Amazon, Assass |  |
| TASK-54401 capdata3 | Verify | Done | offline | offline-verified: go test ./internal/buildfile ./internal/buildlint ./internal/plandata ok 2026-12-20 (Expand defers points above the cap, row-equalit |  |
| TASK-54700 w-lastchar | Verify | Verify | later | bundle on the lab Mac or Windows PC: switch hero, restart the app; success = it reopens on active-char, not the first hero (test TestRunResumesLastPla |  |
| TASK-54701 farmgates | Verify | Done | offline | offline-verified: go test ./internal/plandata ./internal/bot ok 2026-12-20 (fail-closed gates, runtime tests, no shipped band relied on it until TASK- |  |
| TASK-54705 drillsteps | Verify | Done | offline | obsolete: the owner ran the real 0.1.5 to 0.1.6 update on a Mac and GATE G5 is MET (docs/probes/update-drill-real-2026-12-11-macos.md); the install st |  |
| TASK-55400 prnext2 | Verify | Done | offline | closed: independent verification PASS WITH CHANGES (docs/probes/gidbinn-guardian-verification-2026-12-11.md); PR merged upstream (#1043, docs/upstream |  |
| TASK-55800 w-barb019d | Verify | Deferred | parked | Barbarian is frozen (AGENTS.md Freeze: no third class). Unfreeze: the owner lifts the class freeze and Paladin and Sorceress are green; then run the B |  |
| TASK-55901 apiadd | Verify | Done | offline | offline-verified: go test ./internal/watch ok 2026-12-20 (contract 1.1 shape goldens, SSE topics, tipView, quest words); additive API, ADR 0031 (synth |  |
| TASK-56400 gidgfix | Verify | Done | offline | closed: reviewer changes applied (per-seed test, 450 of 450 rows, 0 mismatches) and the PR merged upstream (#1043, docs/upstream/pack-inventory-2026-1 |  |
| TASK-56500 hirereader | Verify | Done | offline | closed: research trace and reader spec only (no PR candidate); the reader it specified landed in TASK-56700 (internal/d2dmerc). |  |
| TASK-56700 w-hirereader | Verify | Verify | later | capture of a full hire window through the d2d menu verb with aura and rows 8 to 10 (box 2); needs an Act 2 hire window open | live capture needs an Act 2 hire window; keep later? |
| TASK-56901 w-mercprice | Verify | Verify | later | earned Act 2 run (Paladin): the hire step reads Ready at the real Desert price band (hireprice.json) and hires; success = hire log line with the price |  |
| TASK-56903 morning0117 | Verify | Done | offline | offline-verified: tools/morning_test.sh all ok 2026-12-20; status screen already run read-only live at 02:05 EST on the 0.1.7 night. |  |
| TASK-57300 past30b | Verify | Verify | later | Nightmare run at clvl 38-44 for Paladin or Sorceress: gated farm band row is taken when resist gate holds and skipped otherwise; needs a Nightmare her |  |
| TASK-57601 prnext3 | Verify | Done | offline | closed: verification PASS WITH CHANGES (docs/probes/council-rounds-verification-2026-12-11.md); the PR merged upstream (#1051, docs/upstream/pack-inve |  |
| TASK-57700 resistpen | Verify | Verify | later | Nightmare hero: d2.Player.ResistShown from the d2d reader equals the in-game shown resist and readiness uses it once (no double penalty); needs a Nigh |  |
| TASK-58100 councilfix | Verify | Done | offline | closed: re-verification PASS (text only) docs/probes/council-rounds-reverification-2026-12-11.md; PR merged upstream (#1051, docs/upstream/pack-invent |  |
| TASK-58402 prnext4 | Verify | Done | offline | closed: verification PASS WITH CHANGES (docs/probes/radament-search-verification-2026-12-11.md); PR merged upstream (#1049, docs/upstream/pack-invento |  |
| TASK-58600 apiadd2 | Verify | Done | offline | offline-verified: go test ./internal/watch ok 2026-12-20 (contract 1.2 shape goldens, SSE topics, log cursor); additive API, ADR 0031 (synthetic proof |  |
| TASK-58700 w-brcount | Verify | Verify | next | earned drain night: a Blood Raven run cut by a safety exit counts as an attempt (attempt log shows Behaviour/Misfire retreat) and the wait level rises |  |
| TASK-58902 finalsteps | Verify | Done | offline | offline-verified: docs-only checklist; the 0.1.7 cut it describes shipped (tag didle-v0.1.7, docs/releases/0.1.7.md). |  |
| TASK-59501 prnext5 | Verify | Done | offline | closed: verification PASS WITH CHANGES (docs/probes/imbue-verification-2026-12-11.md); PR merged upstream (#1055, docs/upstream/pack-inventory-2026-12 |  |

Counts: Deferred 16, Done 53, Verify 23
