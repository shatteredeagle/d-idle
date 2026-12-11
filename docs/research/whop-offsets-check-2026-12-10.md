# whopcheck: are the quest-word offsets per difficulty right in the bot, and does w-hop's test catch a wrong stride? (2026-12-10)

> status: current, 2026-12-10 (card whopcheck, TASK-42900; docs only, code read on branch `agent/w-hop` tip 277c1422d, nothing run, nothing changed there). Governs: the formula of decomp75 (`docs/research/decomp75-hop-words-2026-12-10.md`) section 3 (on branch `agent/decomp75`).

Tags: **V read** = the code was read this session (file:line on w-hop); **I** inferred; **U** unverified. Offsets are decomp75's (V run there, not re-proved here): save word `w` of difficulty `d` at `0x159 + 96 d + 2 w`; memory block `d` = `*(*(pdata + 0x10 + 4 d))`, 48 words, word `w` at byte `2 w`.

## Verdict

1. **The bot's offsets match decomp75 in both places** (V read). Save: `questOff(d,i) = offQuests + 10 + d*96 + 2*i` with `offQuests = 0x14F` (`internal/cheat/d2s/edit.go:131`, `d2s.go:34`) = `0x159 + 96 d + 2 i`. Memory: `ReadProgress` reads `pd + pdQuest + 4*d` (`pdQuest = 0x10`), dereferences twice (QuestInfo, then its buffer) and reads 48 words (`internal/d2/questmem.go:24,119-135`). Both stride and base agree with decomp75. The "U" on w-hop's offsets can be lifted to V read against decomp75's V run.
2. **w-hop's fix is complete for the gating path.** Every quest-word consumer that decides a row or a step takes a difficulty argument; the one that hard-coded 0 (`saveQuestReader.status`, `cmd/d2bot/task.go:160`) now takes `r.diff()`.
3. **w-hop's tests do NOT catch a wrong stride** (see section 3). One small bot-only test closes it.

## 1. Call sites that decode a quest word (w-hop tip)

| Site | Difficulty | Verdict |
|---|---|---|
| `internal/cheat/d2s/edit.go:131-155` `QuestWord/SetQuestWord` | arg `d`, range-checked 0..2 | stride right |
| `internal/saves/progress.go:208-222` `ProgressOf` | loops d 0..2 over `f.Quests(d)`, words by `s.Word*2` | per difficulty |
| `internal/d2/questmem.go:119-135` `ReadProgress` | loops d 0..2, pointer `pd+0x10+4d` | stride right |
| `internal/questmem/questmem.go:49-72` `Source.Word/WordIndex` | arg `diff`, 0..2, `p.Quest[diff][idx]` | per difficulty |
| `internal/d2denv/quest.go:56-77` `QuestSource.Word` | arg `diff`, same | per difficulty |
| `internal/quest/state.go:57-66` `SaveSource.Word`; `Reader.Quest/Status/Met/ActOpen` (`state.go:114-148`) | arg `diff` | per difficulty |
| `internal/quest/steps.go:114`, `act1.go:127-137`, `act2_env.go:57-74`, `baaldone.go:26-28` | diff passed by the caller (the executors carry it) | live difficulty by construction (I; callers not traced one by one) |
| `cmd/d2bot/task.go:207` `saveQuestReader.Read(diff)` | arg from the bot layer (`internal/bot/questboard.go:395` uses `s.Player.Difficulty`) | live |
| `cmd/d2bot/task.go:160-168` `status` (the dialog row gate) | **was `Status(0,...)`; now `r.diff()`** | fixed by w-hop |
| `cmd/d2bot/task.go:129-132` `logMem`/`save read` log, `internal/questmem/questmem.go:166,175` (`Difficulty[0]`), `internal/cheat/save_progress.go:52,57,79,110` | Normal hard-coded | log only or index-table building (the 0 is a scratch difficulty), no gating (V read; same finding as decomp75 F1) |
| `cmd/d2qmem/main.go:116` | prints `Quest[0]` | debug tool, no gating |
| `cmd/d2bot/automation.go:72` | `NewReader(SaveSource)` over all three difficulties through the gate's own `Observe` | not a hop gate |

No other `Status(0,` or Normal-assuming gate was found by grep over `internal/` and `cmd/` (patterns: `Status(`, `QuestWord(`, `.Quest(`, `Difficulty[0]`, `Quest[0]`).

Residual risk (I): `rd.diff` falls back to 0 when `e.Snapshot()` fails or returns an out-of-range value (`cmd/d2bot/task.go:288-291`). A failed snapshot in Nightmare then reads Normal's word for one call, the pre-fix behaviour. It is rare and short, not worth a retry unless a drill shows it.

## 2. The live difficulty source

`d2.Player.Difficulty` comes from the byte at RVA 0x3A060C (`internal/d2/player.go:31-41,224`), commented VERIFIED LIVE for Normal = 0; decomp75 Q11 V read says the client getter `FUN_0044dcd0` reads the same byte. Nightmare = 1 and Hell = 2 from the same decomposition (V read there), not re-checked live here (U).

## 3. What w-hop's tests would and would not catch

| Test | Catches | Does not catch |
|---|---|---|
| `cmd/d2bot/task_test.go:113-146` `TestStatusReadsTheLiveDifficulty` (fake `diffMem.Word(diff, id)`) | `status` hard-coding 0; a nil `diff` fallback | any stride error: `diffMem` answers by the `diff` argument above the decoder, so a wrong 96 or wrong `4*d` in `ReadProgress`/`questOff` is invisible to it (it would pass with a wrong stride) |
| `internal/d2/questmem_test.go:10-45` `TestReadProgress` (existing) | wrong memory stride or base: each difficulty has a distinct buffer and a distinct word (`0x10*(d+1)+1` at index `d+1`) | nothing wrong found; adequate |
| `internal/saves/saves_test.go:42-70` (existing) | Normal only: all `setQ` calls use diff 0 | a wrong save stride: no test decodes a Nightmare or Hell word through `saves.Decode`. `internal/cheat/d2s/d2s_test.go:142-163` round-trips `SetQuestWord`/`QuestWord`, which share `questOff`, so a wrong stride cancels out |

So the memory path is already guarded, the save path is not, and w-hop's test guards neither stride.

## 4. Additional fix (bot only, hash-neutral)

Test only, no production change (the stride is right):

- `internal/saves/saves_test.go`, next to `setQ` (line 42-43): add a test that builds a file with `setQ(h, 0, 6, 0x2009)`, `setQ(h, 1, 6, 0x200a)`, `setQ(h, 2, 6, 0x2001)` (word 6 = `sisters_to_the_slaughter`), decodes with `Decode`, and asserts `Difficulty[0/1/2]` for that quest return those three words. `setQ` hand-writes `0x14F+10+diff*96+word*2`, independent of `d2s.questOff`, so a wrong stride in either side fails. Optionally assert the three absolute offsets `0x165`, `0x1c5`, `0x225` (decomp75 section 3 table, word 6) so the doc and the code stay tied.
- Optional, `cmd/d2bot/task_test.go` after line 146: one case that uses a real `saves.Progress` through `quest.SaveSource` (Normal word 0x2009, Nightmare 0x200a) instead of `diffMem`, so the whole `status` path including the save decoder is covered at diff 1.

Nothing else is needed in `cmd/d2bot/task.go` or `internal/`. Neither change touches d2d, the fork or game hashes.
