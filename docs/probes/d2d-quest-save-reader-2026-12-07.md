# d2d quest save reader (cmd/d2bot/task.go saveDirOf), 2026-12-07

Question: `saveDirOf` returns the Wine save folder (`mc.SaveDir()` / `cheat.DefaultSaveDir`), which never holds a d2d hero. Is that a gap?

## Finding: not a gap on the d2d backend; no code change

- Source order. `saveQuestReader.Read` and `.status` list the memory source FIRST, the save second (task.go; quest.NewReader takes the first source that knows a quest). On d2d `memQuestSource` returns `d2denv.QuestSource` ("dump quests", evidence EvMemory), wired in newTaskDeps with `QuestsLive: rd.mem != nil`. V (code read): its words are the full save-layout quest block and waypoint masks, exact and live.
- The save is prior knowledge only: it adds something only when the dump is unavailable (stock d2d without the verb, d2d not in a game, dump error). `QuestSource` then answers "unknown", never "not done" (quest.go comment, `Word` returns ok=false).
- What happens when the save path finds nothing: `load()` returns `have=false`; `Read` still returns a view from the memory source alone; `status` the same. No silent "not done" default, no hand-in loop: Den of Evil being done is read from the live dump, not from the file.
- V live evidence (earned logs ~/.cache/tick, e5-sorc2711, e5-sorc2712, e8-sorc2713, e9-pal bot.log): lines `memory quest words` with e.g. `den_of_evil=0x2001`, `sisters_burial_grounds=0x2012` (words move at once on claim/kill); the dump was called many times per run (`dump quests`); no `save read` line anywhere, so the save leg never fired on d2d and nothing depended on it. No `memory quest words unavailable (the save is used)` line either, so the dump never failed in these runs.

## Residual risk (not fixed)

If the dump ever fails in game (timeout 5 s in `QuestSource.progress`), the bot falls back to the in-game proxies for untouched quests, as on a new hero. Pointing the save leg at `internal/enginesave` roots would only help after a Save and Exit and would change behaviour (quests the proxies call not done would read done from the file). Under "default to game behaviour" reading done state from the hero file is right, but it is untestable as a need today, so it is left alone. If a log ever shows `unavailable (the save is used)` on d2d, reopen: use `enginesave.Find(enginesave.Roots(...), name)` behind the current fallback.

Quest gate logic and quest board rules untouched. Tests: none added (no code changed).
