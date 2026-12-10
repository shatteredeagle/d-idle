# Corpse retrieval in Kolbot, SoloPlay, SoloLeveling and Koolo, against ours (2026-12-07)

> status: research, offline (card `corpseprior`, TASK-11230). Docs only: no Go changed, no game, nothing pushed or posted. Owner rule: read deep, keep the register. Kolbot, SoloPlay and SoloLeveling are GPL-3: ideas only, no code, tables or comments copied.

Tags: **V** read in source (file, function) or in our code; **S** inferred. Sources (shallow clones outside this repo): `blizzhackers/kolbot` `f74106d`, `blizzhackers/kolbot-SoloPlay` `cf741fd`, `isid0re/SoloLeveling` `e938a70`, `dulingzhi/koolo` `91a0455` (MIT; the D2R Go bot, read for design only). Issue trackers read through `gh search issues`. Reddit not read (nothing needed it).

## 1. Detection and recovery

- Kolbot never fetches a corpse in the field. A chicken or a death ends the game; the next game's start-up calls `Town.getCorpse` once, before the script list (V `d2bs/kolbot/default.dbj` one time maintenance; same call in SoloPlay `SoloPlay.js` and SoloLeveling `default.dbj`). That works because the game moves a field corpse to town of the next game, the same fact our `corpsereset.go` relies on (V d2d spike).
- Death is not seen live in the main flow. SoloPlay infers it at the next game start from an experience drop, only when life chicken is on, and bumps a death counter (V `SoloPlay.js` `Experience` compare). Scripts that stay in the same game (helpers, leeches) test `me.dead` / the Dead mode and call `me.revive()` in a loop until in town (V `OrgTorchHelper.js` `handleDeath`, `Rushee.js revive`, `Wakka.js revive`).
- Finding the corpse: `Game.getPlayer(me.name, Dead mode)` returns the player unit of our own name in the dead mode (V `core/Town.js getCorpse`). It keeps ones within 20 cells, or any in town. The click is `Pather.moveToUnit` then a plain unit click, 500 ms pause, loop until the unit is gone. Koolo reads a `Corpse` struct (found, position), converts to screen coordinates, moves the pointer, sleeps 300 ms, left-clicks, repeats while `Found` (V `internal/action/recover_corpse.go`).
- Leech scripts (Wakka, AutoBaal, TravincalLeech) call it again after porting back to the death area in the same game, with a 15-cell filter in Wakka (V `scripts/Wakka.js getCorpse`, `AutoBaal.js` after the throne and chamber portals).

## 2. The decision

- Kolbot: always, no value test, no threat test, no level threshold. If the character wears nothing it polls up to 2.5 s for the corpse to appear (V `Town.js` first lines), so a late-loading unit is not mistaken for no corpse. A nudge to a random nearby cell after 3 s, and after 30 s it logs "Failed to get corpse" and stops the profile (V). Lost if it stops: everything on the body; no retry in a later game.
- Killer still there: not an issue, because it runs in town. A same-game leech retrieval has no check at all (S: not in the code).
- Boss lair, sealed area, corpse under a monster, other area: no special case in any bot read (V by absence: grep corpse in all four repos; the only hits are retrieval, Corpsefire, Corpse Explosion, container names). Issue search found none either.
- Koolo: at the start of every run and after every in-run town return, no condition, no cap in the step (V `action/pre_run.go`). Death ends the run (`ErrDied`, V `health/health_manager.go`).
- Hardcore: Kolbot stops the profile on death (V `OrgTorchHelper.js`) and SoloPlay prints one console line with level and play time (V `OOG/OOGOverrides.js reportHardcoreDeath`); the retrieval code does not look at hardcore at all. Hardcore only moves the lines: chicken 45 vs 10 (V in the earlier deep read, `Core/Globals.js`), a 25 vs 10 line in the Ancients fight (V `Scripts/ancients.js`), and abort the Nith walk when vipers are seen (V `Scripts/nith.js`).

## 3. Preparation, resume, chicken

- After the pickup Kolbot re-inits skills and, for the classic shard check, the shard (V `Town.js`). Issue 368 (closed) shows the cost of missing this: after a corpse the Battle Orders and Holy Shield precast never ran until the author re-checked the CTA after the corpse (V issue 368 and its fix thread). Issue 344: deaths and chickens with expired buffs, the answer a 30 s precast recheck.
- Resume: Kolbot starts the script list again from the top; SoloPlay re-derives the next task from character state, which users read as "starts over after death" (V issue 76, closed by "it is a leveling bot"). Restock is the normal first-town chores of the new game. Koolo runs RecoverCorpse before identify, stash, vendor refill, heal, merc revive, repair.
- Chicken: a tools thread (S: polling interval not read); life at or under the line outside town leaves the game, with the drink and town-trip lines above it (V `threads/ToolsThread.js`). Koolo: chicken 30 default (V `config.yaml.dist`). Details already in `kolbot-ecosystem-deep-read-2026-12-05.md`.

## 4. Failure classes in the trackers

Stale buffs after the corpse (368), expired buffs causing the deaths (344), early levels dying without potions then "luck" (SoloLeveling 176, closed), the same death at the same place with no loop breaker (SoloPlay 76), a hard timeout that stops the bot (Kolbot `getCorpse`). None has a death limit, a spot ban or a pause. Stuck on corpse, sealed area, corpse under a monster: no reports found.

## 5. Ours (V, `internal/bot`)

`retrievalDecision` (`death.go`): value, reach (`bot.corpseReachLvl`), boss rows, route guard, spiral and crowd spot rules, `bot.corpseSpotTries` (3); field run up to `bot.corpseRetries` (3), each under the travel timeout; then `resetForCorpse` and `corpseTownStep` (`corpsereset.go`: 3 tries, 15 min); `corpseSweep` once a minute; gear-first run (dark); poverty rebuild; death spiral ban and pause per hour (`deathspiral.md`). Hardcore: `r.cfg.Hardcore` returns "no corpse policy yet" (V `death.go`); softcore and hardcore decide the same (ADR 0034). Chicken `combat.chickenPct` 25 / 30 in Hell; crowd retreat rows.

## 6. Gaps and 5 ideas

We are ahead of all four bots on the decision (value, reach, spot cap, boss rows, spiral ban, reset to town). Gaps are small.

| # | Idea | Source | Tag | Cost |
|---|---|---|---|---|
| 1 | Late corpse unit: in the new game, do not count a not-found `TakeCorpse` in the first ~3 s of arrival as one of the 3 tries. Today `tried()` counts it (V `corpsereset.go`). | Kolbot polls 2.5 s when naked (V) | V/S | XS |
| 2 | Nudge: after a failed click, step to a nearby free cell before the next try. | Kolbot random cell after 3 s (V) | S | XS |
| 3 | After a town pickup set `needBuff` and re-read the weapon set; the town path only baselines items, the field path sets `needBuff` (V `finishRecovery`, `baselineAfterCorpse`). | issue 368 (V) | V/S | XS |
| 4 | One hardcore death summary line (level, play time, killer, area) in the death log as a consequence-only entry. | SoloPlay `reportHardcoreDeath` (V) | S | XS |
| 5 | Buff expiry check before leaving town with a recovered kit: chickens right after a corpse run came from expired buffs. | issue 344 (V) | S | S |

Not adopted: Koolo's uncapped click loop and Kolbot's profile stop (ours caps and moves on); SoloPlay's higher hardcore chicken lines conflict with the owner rule that both modes decide the same, so they are a question for the owner, not a card (S). (Answered 2026-12-07 by [ADR 0035](../../adr/0035-one-system-mode-keyed-variables.md): per-mode chicken lines are allowed as mode-keyed data rows; see [mode-keyed-variables](../../design/mode-keyed-variables-2026-12-07.md).)
