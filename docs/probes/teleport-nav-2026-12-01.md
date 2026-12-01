# Teleport hop does not move the hero: cause and fix, 2026-12-01

Author: Claude (agent teleportnav). Card TASK-1461. Input: `docs/probes/teleport-proof-2026-12-01.md` (agent teleportproof, branch commit f0b9abbfe): a CHEATED clvl 30 Sorceress with Teleport and 235 mana logged 33 `nav teleport did not move`, 4 `declined why=mana`, 0 hops. CHEATED hero, mechanics only: nothing here is evidence about balance or pace.

## Verdict: bot bug (wiring), not d2d, not setup

- V (run, seed 11, one slot, nice 19): the first hop of the old run, `(109,173)` to `(109,191)` in level 4, logged with the extended did-not-move line (key, positions, mana, temporary instrumentation, not committed): `key=f3`, position unchanged, `mana=235 manaAfter=235`. So nothing was paid: no Teleport cast reached the game.
- V (code): the d2d stack's hotkey map binds F keys (`cmd/d2bot/hotkeymapwire.go`), so `Fighter.TeleportKey()` is `f3`. `d2dcombat.Input.CastAt` only casts by id (`cmd skill 54 x y`) for keys listed in `Input.Skills`; that map is filled with `sk<id>` by `rig.BindSkills` (the leveler's rebind) only. `f3` was not in it, so `CastAt` fell back to `Key("f3")` plus a right click on a pixel (`internal/d2dinput/controller.go`, marked U: transform not calibrated on d2d). The combat skills cast by id and work (Blizzard, Glacial Spike kills in the same log); the nav hop was the only caller on the key path. The older drills (D22, act2 rig) call `BindSkills`, which is why they hopped.
- d2d is fine: the fork's Teleport branch (`fight/strike.cpp`, read only) refuses only town, level rule 0, or a point outside the near rooms; and with the fix the same first hop lands.

## Fix (cmd/d2bot only)
`wireTeleportByID` (`cmd/d2bot/telewire.go`, called after `wireTeleport` in `buildD2DStack`): registers `sk<id>` -> the id of the skill named Teleport (from the tables, no literal) in `rig.In.Skills` once at wiring time, and makes `TeleportKeyFn` return that key while the Fighter still reports Teleport known and bound (no skill, no key, as before). Test `TestWireTeleportByID`: learned, not learned (same table), table without Teleport. Other classes have no Teleport row; the hotkey map for other skills is unchanged. Not changed: Game.exe stack (`behaviors.go`), where the key plus click is the real path.

## Rerun (V, same row, seed 11, same binary and seed, load 6 to 9, nice 19, stopped after about 3.5 minutes)
`PG_DIR=<lab>/w PG_D2D_BIN=<fork bin>/d2d.rebase-20261130-d7e6d776-linuxbuild PG_DATA=<lab>/data D2D_AGENT=teleportnav nice -n 19 tools/provingground/run.sh -id loadout.sorceress-teleport-cheated -class Sorceress -seed 11 -parallel 1 -out <out>` at teleportproof's tip plus this fix (agentrun name teleportnav, ttl). Result: 3 `nav teleport` info hop lines (first per level; the first is the very hop that failed before, `(109,173)` to `(109,191)`), 0 `did not move`. The run was cut by hand, so no judged result row and no `writes after start` line from the runner; setup is the row's SETUP writes only (U: ledger not read since the run was stopped).

## The mana lines (not a bug)
`declined why=mana` at 116 of 235: reserve is the knob `nav.teleReservePct` (40, `internal/env/tuning_nav.go`): 116 - 24 < 94. Data, not a literal. The same rule shows after the fix (`declined mana=103 max=235`).

## Left for others
- Ownership: nav (`internal/nav`) and d2dcombat belong to the To Do cards TASK-731 and TASK-730; not touched. A more general fix is `d2dcombat.Input.CastAt` resolving a key through the Fighter's table (so any key-path caller casts by id); say so to the owner of TASK-730.
- `hotkey map: not applied` (Book of Townportal not known) still happens; harmless for this fix because the cast no longer needs the key.
