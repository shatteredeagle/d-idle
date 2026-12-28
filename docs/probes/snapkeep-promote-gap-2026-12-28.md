# Snapkeep promote gap: before-andariel and andariel-kill saves, 2026-12-28

Card snapkeep3 (TASK-76099). Tags: V = read or run in this session, U = unverified.

## Findings

1. Promote cap cut the late milestones (V, tooling, fixed). `keep_snaps` in `tools/provingground/andyrecert.sh` walked the pool with `ls | sort -r` and stopped at five promotes. Milestone dirs are named `<run>__<split>`, so reverse name order is smith, den, countess, cain, blood_raven, before_andariel, andariel: a run that logged den, cain, blood_raven, countess and smith promoted those five and dropped before_andariel and andariel. The walk now ranks by milestone, latest first (andariel, before_andariel, smith, countess, blood_raven, cain, den), same cap. The drain-test case "seven milestones, cap five" fails on the old script (V: old file restored, one FAIL) and passes on the new one.
2. Druid has no before-andariel save because the split never fires (V, bot side, not fixed here). `internal/splits/splits.json` defines `before_andariel` as a state split: `sisters_burial` done, `sisters_to_slaughter` not, clvl at least 18, hero in the act 1 town. The 10 Druid arms in `~/.cache/andyrecert/exp-g1-dru-2026-12-28` (bot logs, read only) logged den, cain, blood_raven, sometimes countess or smith, never before_andariel. Their last split lines read clvl 12 to 16, and arm 129400 (killed Andariel) shows clvl 15 on its last minute line. The Druid fights Andariel below clvl 18, so the state never holds. The Necromancer arms logged before_andariel at clvl 18 in all 8 arms. No promote change can create the save.
3. No class has an andariel-kill save (V for the counts, U for the cause; bot or scenario side, not fixed here). The `andariel` split fires when `sisters_to_slaughter` reads done in `pollQuests` (`internal/bot/observe.go`, limited by `questPollEvery`), after which `saveAtSplit` writes the character file. Across the bot logs of the eight `exp-g1-*` night folders only 2 `andariel` split lines exist, although Druid logs show `boss run ... killed:true` and the quest board auto-finishing the quest afterwards. Likely the scenario ends right after the kill before the poll and save run; not confirmed.
4. Amazon refusals 129378 and 129380: correct (run_label Unverified from VOID arms), no fix.

## Proposed card for the owning lane (bot or scenario; not filed here)

"splitkill: take the andariel split snapshot on the kill, and make before_andariel reachable for under-levelled classes". Options for the card owner: (a) force a `pollQuests` plus `saveAtSplit` on the boss-kill event before the scenario stops; (b) make `before_andariel` min_clvl per class, or add a split that fires at the Catacombs gate. Option (b) changes `internal/splits/splits.json`. Live check: one Druid arm that promotes `dru-earned-before-andariel-*` and `dru-earned-andariel-*` with `writes after start: 0`.

Verified live: no. The tooling fix was tested offline with `bash tools/provingground/andyrecert_drain_test.sh` only.
