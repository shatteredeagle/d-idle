# Placer live drill: vault player chain (card placerlive)

> status: prepared, NOT run (2026-12-10). Row: `vault.placer-player-chain` in `tools/provingground/scenarios/vaultplacer.json` (status pending). Tags: V = checked offline in this tree, U = needs the live run.

## What the row does
Throwaway hero (banked, level 20) wears a normal cap; the vault holds a magic cap (record 0) and a magic small charm (record 1), both unpositioned (shelf). Calls: Carry the charm (20 s), direct Equip of the magic cap (90 s; displaces the worn cap), Stow the charm (240 s), then a Tidy preview (420 s, body `{}`, no confirm). Asserts: shelf 0, vault count 2, Main used at least 5 cells, preview `n` 0, `d2bot ops vault check` clean, `no_writes`.

## Provenance
Setup (level, gold, worn cap, vault records) is written BEFORE the start by declared verbs, so the row is CHEATED/IMPOSSIBLE for balance questions and valid only as a mechanics check. After the start only the bot's own orders run, no memory write (`writes after start: 0` must be in the result). Fresh heroes are made by the runner; add them to `docs/probes/test-characters.md` after the run (names are runner-chosen; row text below is the pre-filled entry).

Pre-filled test-characters entry: runner-named Paladin and Sorceress (seeds 11 and 3), fresh hero, SETUP before the start (level 20, 5000 gold, worn cap, two vault records), `writes after start: 0`, CHEATED, mechanics only.

## Offline checks (V)
`go run ./cmd/d2scenario validate` ok (396 scenarios); `setup-golden -write` regenerated two rows (Paladin, Sorceress).

## Night-window command (U, not run)
00:00 to 08:30 EST (flex slot of docs/probes/night-plan-v2-2026-12-10.md), hidden lab slot, from the worktree on the worker host:
`tools/live.sh placerlive d2scenario run vault.placer-player-chain` (or the usual Proving Ground runner call for one row, matrix classes Paladin and Sorceress, seeds 11 and 3: 4 runs).
Capacity: one hidden instance (the lab d2d slot, about one core), about 5 minutes wall per run (20 virtual minutes budget on a fast lab), 20 minutes for the four sequentially; run the worker-host top check from the lab rules first (idle plus nice at least 25 percent) and `tools/capacity.sh --add 1` per the lab rules. Keep under the 60 min background limit; use `--bg`.

## Risks (U)
- Tabs are on only when `D2BOT_RUN` is unset (`cmd/d2bot/vaultkeep.go` `tabsEnabled`). If the runner sets it for the bot, the player chain degrades to the shelf by design and the row reads RED. The existing `vault.tabs-*` rows have the same dependency; check the first run's result for `tabs.version`.
- The delays are guesses; a direct Equip may need the hero in town. Adjust `after_s` after the first run.
- Reply field `ok` of Carry/Stow/Equip assumed `true`; unconfirmed.
