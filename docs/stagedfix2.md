# stagedfix2: review items 5 and 6 on stagedladder and chickenpct

> status: current (card stagedfix2, TASK-76389, review ~/.cache/tick/review-stagedladder-2027-01-03.md). Carries branch agent/chickenpct (TASK-76300, docs/chickenpct.md).

- D2-2: `Fighter.Staged()` now also needs `boss.behaviour` on, so it never says staged while the row line is ignored. `stagedTune` is the one place the row line (and the hardcore max) is applied.
- D2-3: `CastExposed` (castguard.go) reads `stagedTune(tune())`, so the cast waiver uses the row line in a boss run. fight.go (reaction sleep) and hard.go (Hell antidote) no longer read the chicken line; see D6-4.
- D6-4: chickenpct moved two thresholds by accident (chicken line plus 10: reaction sleep 35 to 20, Hell antidote 40 to 20). They are fixed values again (`reactionSleepAbovePct` 35, `antidoteAbovePct` 40, fighter.go), pinned by `TestPinnedLifeThresholds`. Not knobs.
- D6-3, stance ordering: DOCUMENTED, not retuned. The chicken line is layered: the global knob (10) is the Balanced stance, Cautious (35) and Aggressive (20 to 22) rows in `internal/decide/policy_chores.json` override it per situation, so Aggressive leaves earlier than Balanced and the Paladin (starts Aggressive) leaves at 20 to 22. Retuning the rows is a value decision with goldens pinned (policy sheet) and is left to the owner. Stale texts fixed: the Balanced `says` (now the global line), `internal/combat/bandhealth.json` note (10/10); GLOSSARY.md:245 was already current after chickenpct.
- Hell: `resource.HellTuning` no longer floors the chicken line at 25, so the resource policy and `safety.go` share one Hell line (the global knob, or the row line in a boss run).
- Counts (knobs/paths/override rows): knobs 0/0; decision paths -1 (the Hell floor); override rows unchanged (policy rows kept); fixed constants +2 (replace two `chicken+10` expressions).
