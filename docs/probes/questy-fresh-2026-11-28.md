# Questy fresh hero, 2026-11-28

Container `d2play-20261125q` (volume `d2play-q-data`). The old `Questy.d2s` was 0 bytes (disk had filled), the bot looped on `d2d: not in game after 1m30s` (V: `docker logs`; `ops status` refused the operator socket). No `savebackups` dir existed, so there was nothing to restore. `classForStart` (cmd/d2bot/d2dloadsave.go) returns the class when the save is missing or 0 bytes, so d2d creates a new hero (`D2D_CLASS=2` is the Paladin in d2d UI order; V: old `.d2s.bak` class byte is Paladin).

## What was moved (nothing deleted)
Save dir `/data/instances/main/d2d/config/d2d/save/`:
- `Questy.d2s` -> `Questy.d2s.zero-20261128`
State dir `/data/instances/main/state/quests/`:
- `Questy.quests.json`, `Questy.quests.json.bak`, `Questy.audit.jsonl` each -> `<name>.lost-20261128`

Kept: `Questy.d2s.bak` (1020 B, level-1 creation copy), `.key`, `.map`, `.ma0` (U: whether per-character automap data should be reset is not documented; the game rewrote `.map` and created `.ma1` for the new hero), `/data/vaults/Questy` untouched, a copy of the broken dir is in `~/d2play-q-rescue-20261128/save`.

## Deploy
`tools/dev-update.sh --to d2play-20261125q -v` (local mode on the worker host): 0.0.261128071012 -> 0.0.261128134819. Tuning overrides in `state/tuning.json` unchanged.

## Result
V: after the deploy the bot logged a fresh Paladin at level 2, state `clearing` in act 1. No memory writes (provenance in docs/probes/test-characters.md). Watch: the first `.d2s` write lands at the next game save; disk was 92 percent used (140 GB free) at the time.

## Undo (reverse, with the container's bot stopped)
`mv Questy.d2s.zero-20261128 Questy.d2s` (only if you want the empty file back, which re-triggers a create); `mv Questy.quests.json.lost-20261128 Questy.quests.json` and likewise `.bak` and `.audit.jsonl`. Restoring the old quest state onto the new hero would be wrong: the progress belonged to the lost character.
