# Portal OP animation trace (card opanim, TASK-76259)

> status: research, current. Closes the 768 ms "OP" U of docs/research/decomp-row25-trace.md. Docs only: no game, no emulator run by this card. Tags: V read = read in game.exe disassembly or upstream source (GET only); D = MPQ tables as quoted by upstream; S = shown by an existing upstream proof or earlier trace; I inferred; U unverified.

## Verdict

Finding, no PR candidate. The "OP" 768 ms cell is not a player animation and not a cast time. It is the OPEN mode of the town portal OBJECT (objects.txt row 59, TP), a client drawing thing. The hero has no OP mode and no animation for using the tome or scroll from the pack: the click path has no cast (S, town-portal-trace.md Q2, V run 108,000 cases), so the hero is never busy and never vulnerable because of it. d2d's only OP use is the drawn mode label and frame (merged upstream PR 1054), which does not gate gameplay (V read, below). The one open U left is whether game.exe's server-side operate gate refuses entering during OP; that needs an emulator oracle (plan in section 5).

## Q1. What is "OP", how long, per class and gear?

- OP is object mode 1 of the portal object: objects.txt row 59 FrameCnt1 15, FrameDelta1 200, CycleAnim1 0 (hold on last frame, then ON); ON 15 frames at 200, CycleAnim2 1 (loops). 15 x 256 / 200 = 19.2 ticks = 768 ms at 25 ticks/s. D, S (upstream PR 1054 body and objects.md).
- game.exe client step: FUN_004bcbb0 advances the unit counter (+0x44) by the rate at +0x4c up to FrameCnt x 256, holds CycleAnim 0 modes on the last frame and moves OP to ON there; FUN_00624390 sets the rate from FrameDelta (with Sync 0, varied on the unit seed: first mode gets 188 + (next low % 25), so the real length is about 15 x 256 / 188..212 = 18.1..20.4 ticks, 725..815 ms). V read (upstream objects.md and PR 1054 evidence; not re-disassembled here). The exact spread is I until run.
- Class and gear independent: object frames come from objects.txt, not from the player COF, FRC, FHR or FCR (I; no player term appears in FUN_004bcbb0 / FUN_00624390 as quoted). The cast side portal starts in OP (0x56d259), its town twin directly in ON (0x56d104). S (objects.md).
- Skill-bar cast (skills 219/220, anim SC, srvdofunc 113 FUN_005bf3d0) is a different thing: the player's SC cell, class and FCR dependent (Sorceress SC 13 ticks, 0 FCR = 0.52 s per row 25; others not tabulated here, U). That path is not the pack click.

## Q2. When is the hero busy or vulnerable?

- Pack click (tome or scroll, the bot's path): no cast, no busy time on game.exe, portal on the click tick, any player mode. S (town-portal-trace.md Q2).
- Skill-bar cast: busy for the SC animation, runs to the end even if hit, portal at the action frame (S, row 25). Not used by the bot's click path.
- Walking into the portal: d2d `World::use_portal` (components/game/world/travel.cpp:790) requires within 2 cells; `portal_lets_in` (travel.cpp:767) tests hostilities, strangers, quest flags and `hostile_at` within 5000 ms; it does NOT test the portal's age or OP mode. V read (upstream main, GET only). So d2d lets the player in at once, in OP.
- game.exe: OperateFn 15 = FUN_00584870 and the generic object operate gate were not read for a mode test (row 25: not found in the first 90 lines). U.

## Q3. Does d2d match?

- Frame/draw: PR 1054 (merged) draws OP at objects.txt rate and holds the last frame; `kPortalOpenMs = 15*40*256/200` = 768 ms (apps/d2d/session.hpp), used only to label "OP"/"ON" in apps/d2d/session/view.cpp. V read. Same as game.exe's nominal rate; the Sync 0 seed variation is a ponytail note in the PR (D1 below).
- Gameplay: no OP gate on entering (above). Matches game.exe only if game.exe also has none (U).
- Other upstream portal PRs read by title: 1099 (seed animations on client assignment), 1287, 1397, 1186: none touches a cast time (titles only, I).

## Deviations

- D1 portal frame rate seed variation (Sync 0): game.exe 188 + rand%25 on the unit seed, d2d FrameDelta 200 flat. V read (PR 1054 note, objects.md). Visual only. Differential: PR 1099 and tools/emu/portal_seed.py already cover the seed stream; a length oracle is not needed for gameplay.
- D2 entering during OP: d2d none, game.exe U. Differential could be built: run FUN_00584870 and its operate gate with the portal unit in mode 1 vs mode 2 under tools/emu (a unit struct with mode, OperateRange 2, a player at 1 cell); oracle = the transfer happens or not. Needs the unit and room scaffolding of tome_use.py. Not run.

## Bot findings (described, not changed)

- B1 stale busy wait: `portalIdleWait` 2 s, `busyPMode`, `errPortalBusy` in cmd/d2bot/d2dwire.go:281-295 (copy cmd/d2drill/portal_copy.go:26). Per row 25 this is a game.exe-never rule and, on the current fork, also gone; the 768 ms OP animation is not a reason for it (the OP is the object's, the hero is free). Bot should wait nothing before the click, subject to which binary the lab runs (U, row 25 drill step 3).
- B2 `bot.portalCastMs` 2000 ms (internal/env/tuning_bot.go:166,220,211) and `ExposureSec` (internal/resource/castguard.go:20,47,53). For the click path the cast term is 0; the 768 ms OP must not be added (the hero is already free). Walk and load times are the real exposure. Guard window effect: I, the 4 s threatguard window should be measured from the click to arrival in town (click, walk into the portal, area load); the lab median 2 s and the tuning text's measured 3.5 s cast-to-zone are walk plus load, so a 4 s window is not shortened by OP; shortening it to the walk plus load measure is a bot-lane decision, numbers from threatobs (TASK-75267, 7.6 refusals per vh quoted in the tuning notes) are not re-derived here (U, not re-read in full).
- B3 the bot may wait for the portal to be "ready" after opening: no need on d2d (V read, no OP gate); on game.exe U (D2).

## Drill recipe (lab, not run)

1. Click the tome at +0 ms after a hit (GH mode) and in attack mode; log the object 59 appearance tick (confirms no busy gate; row 25 step 1).
2. After the portal appears, send the move into it at +0, +300, +800 ms; record transfer or refusal. Settles D2 on the lab fork (forkdbg verbs per docs/forkdbg.md) and on game.exe if run live later.
3. Time OP to ON: dump the portal unit mode every tick; expect 18 to 21 ticks (Sync 0 spread).

## Matrix-cell updates (proposed)

Row 25 of docs/decomp-queue.md: the "768 ms OP cell" U becomes "the object's own opening mode, not a cast; hero never busy on the click path; only entering-during-OP in game.exe remains U (D2)".

## Files read

docs/research/decomp-row25-trace.md, town-portal-trace.md, card file, internal/env/tuning_bot.go, internal/resource/castguard.go, cmd references via row 25; upstream (GET): PR list for "portal", PR 1054 body and diff, components/game/world/travel.cpp, docs/research/re/objects.md, code search for kPortalOpenMs.
