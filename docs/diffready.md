# Difficulty readiness and the opt-in hop (diffready, diffbaal)

> status: current 2026-11-29 (graduated: the knob `bot.diffReadyV2` is gone, the predicate and the opt-in hop are the only path, card TASK-1288), offline only. Design: [design/difficulty-transition-2026-11-27.md](design/difficulty-transition-2026-11-27.md) section 4. Cards TASK-1058 (diffready) and TASK-1059 (diffbaal).

> SUPERSEDED in part (owner, accepted audit recommendation Q7, docs/decisions.md section 2027-01-01): the 2026-12-10 resist-gate line is later and reverses "Hell has no resist gate"; `leveler/resistgate.go` (20 Nightmare, 25 Hell) is the single owner of the resist floor. The Hell rows below stay U placeholders.

User decisions 2026-11-27: Hell has no resist gate (SUPERSEDED, see above; clvl, Baal dead and the survival model decide); the bot never goes back down; the hop is opt-in: the bot shows "ready for X" and waits for the owner's go, it never hops alone.

- Data: `internal/diffready/difficulty_ready.json`, per target and class. Nightmare rows copy the SME "Enter Nightmare" values (S); Hell rows are U placeholders (Nightmare life x1.4, clvl 75) and have no resist field.
- Predicate: `diffready.Table.Check(target, Hero)` returns a verdict with `Missing` (blocks) and `Unknown` (unread, shown, does not block). Unknown class or difficulty is an error naming it. Resists use `d2.ResistTable.Effective` (penalty, then cap), as `leveler.ResistGate`.
- Baal: `quest.BaalDead(reader, diff)` reads the `eve_of_destruction` word (U: flag position not read live). The runner reads the same word through its QuestView.
- Wiring (graduated 2026-11-29, user decision; the clvl-only check is deleted): `wantedDifficulty` and the goal chain (`taskChain` gate) use the predicate; the hop needs `Runner.GrantDifficultyGo(target)` (one shot). The line shows in `ExplainView.Difficulty` (ops why).
- The player's go (card diffgo): operator verb `d2bot ops go-difficulty <nightmare|hell> --why ".."` (audited, rate limited, internal/ops) and the Return screen button "Ready for Nightmare: Go" (POST /api/difficulty/go on the answer listener; shown only when ready, else the missing list; busy feedback from the shared toast.js dBusy) both call `Runner.RequestDifficultyGo`, which refuses with the reason unless ready and for the next difficulty only. The go is kept in `state/diffgo.json` until the hop consumes it or the difficulty moves on. `ExplainView.difficultyOffer` carries target, ready, pending, missing. U: not run live; no separate live-view panel yet (the Return screen is the only button).
- Not built: portal count, key skill level and merc alive are unread (listed as unread).

## Live checklist (not run)
1. On a throwaway character that killed Baal in Normal, read the word with `quest.BaalDead`: expect Done; on one that did not, Needed/Started. Record the raw word.
2. Set bot.diffReadyV2 1 on a sandbox; ops why shows "ready for nightmare ... waiting for your go" and no new game starts.
3. Grant the go; one Nightmare new game starts, verifyDifficulty passes; a second ready check does not hop again.
4. Check the post-penalty resists against the character sheet (TASK-216 basis).

## The go: scope, end, doors (fix4, fable review 4 finding 4)

- `state/diffgo.json` holds `{"granted":[{"target","hero","at","expires"}]}`. A go belongs to the hero that was in the game when it was given and ends after 7 days (`diffready.GoTTL`). A go for another hero, an ended go and the old file shape (no hero) are never used; the first two are dropped with the log line `difficulty go ignored`. (V: `go test ./internal/diffready ./internal/bot -run 'Consent|Difficult'`; not verified live.)
- Both doors (operator verb `go-difficulty`, `POST /api/difficulty/go`) end in `Runner.RequestDifficultyGo`, which refuses while `D2BOT_RUN` is set (a measured run).
- The page door writes the audit log line `quests: action=go-difficulty quest=<target> ...` (client class and agent family, never an address) and allows 6 requests an hour (429 `rate_limited` after that). It does not write the quest board's audit journal; the operator verb does.
- Open: a cancel route and a second tap (review finding 4) are not built.

## Future: auto-advance as an account meta unlock
Not built, and no per-hero auto-advance setting exists or may be added (user decision 2026-11-29). Today a ready hero waits at the choice for the owner's go (operator verb `go-difficulty`, Return screen button); a hero that stalls there is acceptable. Hopping without asking is a possible FUTURE ACCOUNT META UNLOCK, earned like the other convenience tiers: friction-free is earned (principle and the meta unlock room: [design/loot-vault-player-agency-2026-11-28.md](design/loot-vault-player-agency-2026-11-28.md)). When built it would reuse `wantedDifficulty` unchanged except for the go check.
