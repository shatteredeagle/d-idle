# Fork "save now" verb (2026-12-03)

> status: finding. The verb already exists; no new fork branch was needed.

Question (from agent/splits, docs/splits.md): can the bot make d2d write the character .d2s at the instant a split quest completes, without Save and Exit?

## Finding

1. d2d already has it: the control verb `save` (V: read in the fork checkout, `apps/d2d/devctl/verbs.hpp` `channel.on("save")`, commit cbd04ef7b on the private remote branch `didle/line-ci-nosndio`; `docs/control_channel.md` row `save`). It runs `ClientSession::save()`, the same code path that Save and Exit runs (`apps/d2d/session/setup.cpp`, game.exe FUN_0045a5c0 for the automap part), then `World::save()` -> `CharacterStore::save` (temp file, checked write, fsync, rename; `.bak` of the last whole save; didle atomic-save commit 69e8e62a7). Answers `ok`, or `err <why>`; `err not in a game` outside `Screen::InGame`; `err no character store` under `--no-save` (V by the bot comment in internal/d2denv/proc.go).
2. It is not gated by `--lab-verbs` (control_channel.md: "Not gated: ... `save`, `quit`") so it needs no lab flag and is not a cheat: it only persists state the game already holds.
3. The bot side exists too: `d2dctl.Client.Save` (internal/d2dctl/verbs.go) is what `d2dinput.Process.SaveExit` sends before `quit`. Only the call at a split instant is missing.
4. Repeated mid-game saves are exercised by `tests/save_atomic_d2d.py` in the fork (saves twice in one run, checks the .bak is the first of the two; U: not re-run today, it needs the game data and a built binary).

## What the real game does (default-to-game-behaviour)

game.exe 1.14d single player writes the .d2s on Save and Exit only (V: SAVECHECK on i5, docs/soak-analysis.md 6c); there is no autosave on quest, waypoint or area change. The only mid-game write is the network path (host sends the joiner's save back, FUN_0045c520; d2d comments "a joiner's every few minutes"). So an in-place save is a lab/instrumentation convenience, not original behaviour: the file after `save` is what Save and Exit would have written at that instant (the item in hand stays in hand, `World::save_bytes` comment). It does not change game state, so a save-then-continue run stays a faithful run; record `saves: N` in the run record, since a restart-free save differs from the game only in file timing.

## Safety limits (when to call)

- Only in a running game (`state` shows `screen=ingame`). The verb runs on the main thread between frames, so a level change in progress is never half-written (S: single-threaded loop; U: not stress-tested at a transition).
- Not while a `--no-save` hero; not in a joined LAN game (`ClientSession::save` then leaves the game instead: lan_client branch).
- Call it from a quiet moment is not required for correctness, but a split snapshot should read `dump quests` first and save after the quest flag is set in the same poll; then copy the save folder.
- The d2d must be started WITHOUT `--no-save` and the bot's own d2d (not game.exe under Wine: the Wine game has no control socket).

## Proposed bot-side call (names only, not implemented here)

- In the splits watcher (internal/splits, `d2splits snapshot` caller): on a `split` line with `pre=false`, call `d2dctl.Client.Save(ctx)`, then `d2splits snapshot ... -lag 0`.
- `savePointDue` unchanged; the knob idea (1) of docs/splits.md is then unnecessary for d2d runs; keep it only for game.exe runs.
- Optional hardening in the fork (not done, not needed today): reject `save` with `err no actor` when `session.world.actor` is null (the handler dereferences it through `World::save`).

## Not done

No new fork branch (`didle/save-verb`), no push: nothing to add. No game run.
