# hoprowfix gate check: is quest `Done` the same as bit 0 (2026-12-10)

> status: research, offline, read-only (card hopgate, TASK-41700). Reads branch `agent/hoprowfix` (tip e02224599) against decomp67 ([decomp67-act-hop-2026-12-10.md](decomp67-act-hop-2026-12-10.md)). No code changed, no run. Tags: V read = read in the code at the cited place; I = inferred; U = unverified.

## Verdict

Equivalent for the two hops hoprowfix touches. `quest.Done` is bit 0 (reward taken) or bit 15; the kill word 0x200a is not Done. The gate names are right (`sisters_to_the_slaughter` is word 6, `seven_tombs` is word 14). Two real gaps remain, neither in the Done meaning: the gate reads Normal only (G1) and Meshif's bit 0 may need Tyrael, not Meshif's greeting (G2).

## What Done means (V read)

- `internal/quest/state.go:32-43` `Interpret`: Done iff `w & (QRewardGranted | QCompletedEarly) != 0`, i.e. bit 0 or bit 15 (`internal/saves/progress.go:12-21`: bit 0 reward granted, bit 1 reward pending, bit 15 completed before). Started = bits 2, 3 or 4; pending = bit 1.
- Kill word 0x200a (bits 1, 3, 13): bit 3 set, bit 0 clear, so **Started + pending**, not Done. After Warriv's greeting 0x2009 (bits 0, 3, 13): **Done**. So "Done" == "reward taken", never "kill recorded" (V read; decomp67 Q3 for the word values).
- Only difference from the game's test: bit 15 alone (0x8000) reads Done in the bot, while the game tests bit 0 only (V run, decomp67 Q1). In real play bit 15 appears with bit 0 (0x8001, "completed in a previous game"), so I: no practical case.
- Table ids: `internal/saves/progress.go:45` `sisters_to_the_slaughter` word 6; `:54` `seven_tombs` word 14 (Duriel); `:69` `terrors_end` word 27. Meshif's quest 14 is `seven_tombs` (confirmed).

## Where the bot gets the word (V read)

`cmd/d2bot/task.go:152-162` `saveQuestReader.status`: sources = live memory first (`questmem.Source`), then the save. `internal/questmem/questmem.go:1-12,51-61`: it reads the **embedded server's PlayerData** (not the client array), cached 200 ms. The server sets bit 0 in `said` at the same moment it resends the 0x28 array (decomp67 Q3), so the bot sees bit 0 no later than the client sees the row. The retry does not depend on the client refresh reaching the bot.

## Real run, hero killed Andariel, reward not yet taken (I from V reads)

1. Before greeting: word 0x200a, Started. Row absent in the game (client bit 0 clear).
2. `talkOnce` opens Warriv; the opener waits out or skips the greeting. The client sent 0x31 at the start of the speech (decomp67 Q3), the server wrote 0x2009 and resent the array before the menu opens. `talk.go:166-187` polls `base(gate)` for up to 2 s: Done at once, no re-greet, row present, pick "Go East" lands on line 2 of 3. This is the normal path; it does not greet three times.
3. Absent-bit case (hero not in the lair at the kill: bit 14 set, bit 1 clear, no greeting string 183, decomp67 Q3): memory stays not-Done; 3 greetings, 2 s each, each `Close` + `Talk` reopen, then `ErrHopRowAbsent`, nothing clicked. Matches the game (the row never appears, D-row logic in decomp67). Repeating does not help in that difficulty (decomp67 B6).
4. 3-greeting loop and the resend: re-greeting is harmless but pointless once bit 0 is set (string 183 acts only with bit 1; decomp67 Q3). A resent array only matters in the case the greeting was lost, and then the server word, which the bot reads, is the truth; the client row follows the same resend. Unverified live: whether a skipped speech loses the 0x28 (decomp67 U).

## Gaps

- **G1 (real bug in Nightmare and Hell, I).** `cmd/d2bot/task.go:160` ends `.Status(0, quest_)`: difficulty 0 hard-coded. The game gates per difficulty (decomp67 Q2 V run, 9 cases). In Nightmare/Hell the gate reads Normal's word, which is already 0x2001 or so, so `base(gate) == Done` at once: no wait, no retry, and if the current difficulty's bit 0 is still clear the menu has 2 lines and "Go East" (bottom anchored, 3 lines assumed) clicks **Talk**, the exact failure hoprowfix removes. Same for the quest table `dialog.go` `Cond` rows (they use the same `Status`). Fix (one line): pass the current difficulty, `task.go:160` `Status(diff, quest_)` with `diff` from the live character (the `Read(diff)` caller already has it at `task.go:200`); the `Status func(string)` signature in `talk.go:52` needs the difficulty bound in the closure at `task.go:282`. Offline: no Nightmare hop test exists (hoprowfix tests are Normal).
- **G2 (U, Meshif).** decomp67 proves Warriv's string 183 sets quest 6 bit 0; for quest 14 it proves only the row/gate, not what sets bit 0. Our act-2 chain talks to Tyrael in the tomb before Jerhyn and Meshif (`internal/quest/act2.go:184-185`, "ends the quest", S). If Tyrael's talk, not Meshif's greeting, sets bit 0, re-greeting Meshif can never fix a missing bit 0 and the correct failure is the same `ErrHopRowAbsent`, with the cause upstream (skipped Tyrael talk). The hop is correct only if the Tyrael step ran. A fork drill (set 0x200a... on quest 14, open Meshif, read the row) would settle it.
- **G3 (not touched).** A3->A4 is a portal object (`hops.go:62`, gate `guardian` word 0x16 bit 0, V decomp62), no NPC row. A4->A5 Tyrael: `dialog.go:114` still gates "Travel to Harrogath" on `terrors_end` Done (word 27, bit 0 or 15); not in `hopRows`, no retry, no V run of the Tyrael row. Not verified here; same Done==bit 0 meaning applies, so the gate is as right as the unverified row.

## Exact fix list

1. `cmd/d2bot/task.go:160`: use the live difficulty instead of 0 (G1).
2. Optional: drill G2 before relying on Meshif retries.
No change to `Done` or to the hoprowfix gate names.
