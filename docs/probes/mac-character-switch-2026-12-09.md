# Mac character switch crash, 2026-12-09

> status: root cause found from the owner's logs (V: bot.log and last-exit.json of the Neo, read-only), fixed on branch agent/macswitch.

## What happened (V, owner's bot.log 20:56:36 EST)
1. The Characters page asked for Doofer -> Neccy. The bot ran `reset requested hard:true`, then d2d did Save and Exit (the process quits, its socket goes away).
2. The child d2bot exited with code 6 (the switch code). The supervisor's `switcher.apply` wrote `active-char` = Neccy FIRST, then `charsel.SwapState` tried to park Doofer's files and failed: `goals.json is already parked` (a stale `characters/Doofer/goals.json`, 72 KB from 2026-12-08, and `ledger.json` were left by an earlier switch/restore).
3. apply returned false ("staying on the old character"), but the game was already gone. The exit code 6 is ALSO `exitStartup` ("d2d died before it started"), so the failed switch and the next children counted as startup failures: `giving up times 3`, d2bot exited 6, the app closed.

Not a macOS-only bug: macOS only differs in that a persisted data dir with an earlier switch exists. No Pdeathsig (macOS) was involved: SaveExit quits d2d before the bot exits (V code read: internal/d2denv/proc.go SaveExit).

## Fix (this branch)
- Parking never refuses on an existing parked file: the newer by mtime stays parked, the other is kept (never deleted) under `<inst>/characters-stale/<hero>/<path>.stale-<timestamp>` (internal/charsel/state.go keepNewer).
- Preflight BEFORE the game is left (`Manager.Preflight`, `charsel.CheckSwap`): a bad name or an unwritable state folder answers 409 `switch_unready` and the hero keeps playing.
- `apply` order: park/unpark files first, `state-owner` next, `active-char` LAST; a failure at the last step swaps back. A failed switch leaves `active-char` on the old hero.
- Startup self-heal (`charsel.Heal`, called by the supervisor): if `state-owner` (whose files are live) disagrees with `active-char`, active-char is set back to the owner.
- `exitSwitch` is now 7, no longer equal to `exitStartup` (6): a switch is never counted as d2d failing to start.
- `playerreset.json` `resetting`+hard is already turned into "rejoining" by the next process (internal/bot/playerreset.go SetResetPath), so it self-clears at the first in-game snapshot (V code read).
- U: why d2d "died before it started" on the old hero in the owner's log. The most likely cause is the miscounted exit code plus active-char = Neccy; not reproduced without the game. If it still happens after the fix, read d2d.out in the logs folder.

## Owner's manual recovery (do not run until the fixed build is installed, or do it first to unblock)
Quit d.idle completely (`didle stop`). In `~/Library/Application Support/d.idle/bundle/data/instances/main`:
1. Set `active-char` back to the hero whose files are live: `printf 'Doofer\n' > active-char` (the live goals.json/ledger.json are Doofer's).
2. Move the stale parked files aside, do not delete them: `mkdir -p ../../stale-2026-12-09 && mv characters/Doofer/goals.json characters/Doofer/ledger.json ../../stale-2026-12-09/` (also `characters/Doofer/state/tuning.json*` if you want the live ones to win; the fixed build keeps the newer one either way).
3. Clear the reset in flight: delete `state/playerreset.json` (or leave it; the next start shows "rejoining").
4. Neccy: `characters-archive/Neccy/<stamp>/` holds a COPY (restore copies, it does not move). Check that `Neccy.d2s` is in the game's save folder (`<data>/save`); if it is not, copy `Neccy.d2s`, `.key`, `.ma0`, `.map` back from the archive folder.
5. Start d.idle, then switch again from the Characters page.

## If it crashes again: logs to collect
`<data>/instances/main/logs/bot.log` and `d2bot.log*`, `d2d.out`, `last-exit.json`, `~/Library/Logs/DiagnosticReports/` (.ips for d2d / didle), `log show --last 10m --predicate 'process == "d2d"'`.

## Tests
internal/charsel (stale parked files, two heroes; Heal; CheckSwap; preflight leaves the game running), cmd/d2bot charwire_test.go (failed swap keeps the old hero, heal, exit codes) and charswitch_state_test.go (three switches between two heroes with saved tuning, automation gate and play cap: right hero's tuning loads, no goroutine left). U: the full run() with a fake world was not driven; the child constructors were.
