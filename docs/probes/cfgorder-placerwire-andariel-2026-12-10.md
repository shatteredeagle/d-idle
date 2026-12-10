# cfgorder and placerwire versus the rc on an Andariel run (2026-12-10)

Question: can main (merge of agent/cfgorder, cfgorder2, placerwire) behave differently from rc 1767faa24 on a measured Andariel recert run (clvl 1 to the kill, Paladin and Sorceress, shipped app preset, scenario row, fresh character)? Method: read `git diff 1767faa24..origin/main` of the touched files, ran `go run ./cmd/effcfg` on both trees. No builds beyond that, no live run. Tag: V = read in code or run output here.

## Verdict

- cfgorder: identical effective behaviour on the shipped-preset Andariel run. V
- placerwire: identical behaviour on the Andariel run (code path unreachable in a measured run). V
- Both change behaviour only in cases that need a dashboard edit, a config-file knob that a row also sets, an earned automation overlapping a saved key, or a player vault order. None is part of the recert.

## cfgorder (commits c6f0cddae, 9f9c77ce0)

Changed code:
1. `internal/bot/tuner.go`: new `AutoPost`/`NewTunerAuto`; the automation layer runs after the `post` hooks and receives `playerSet(key)` = key is in `t.dash` (dashboard edit or key loaded from the saved `tuning.json`). `cmd/d2bot/automation.go`: an automation knob is skipped if the config file names it (as before) OR `playerSet(k)` (new). `d2dbackend.go` builds the Tuner with `NewTunerAuto(..., automationPost, ladderPost)`: same order as rc (ladder post, then automation). Comments only in `ladder.go`.
2. `internal/effcfg/effcfg.go`: lab/scenario row and `D2SCEN_KNOBS` layers move after the config-file layer (`runLayers`). This is the reporting tool only (`cmd/effcfg`, `shipdigest.go`); the bot does not import it for its run.

Every place the changed precedence is reached on the run path: `cmd/d2bot/d2dbackend.go` Tuner construction (only call site of `NewTunerAuto`), `Tuner.build`/`apply` (each rebuild and `Edit`), `automationPost`. The effcfg change is reached only by the effcfg CLI.

Constructed cases where rc and main differ:
- (a) an earned automation sets knob K, and K is in the saved `tuning.json` or was edited on the dashboard with a different value: rc lets the automation overwrite it, main keeps the player value.
- (b) effcfg only: a config file and a row both name K with different values: rc reported the config value, main reports the row value (the bot already used the row value because the runner hands row knobs as `tuning.json`; cfgorder2 made the report agree).

Does either occur in the Andariel run? No:
- Row knobs (`level.fresh-andariel-b-recert`, `level.fresh-andariel-sorc-b-recert`, tools/provingground/scenarios/levelfresh.json): `quests.board`, `resource.pointsDecisions`, `resource.gearDecisions`, `boss.retreat`, `leveler.gearScore`, all 1. The scenario rows say "default config": no config-file tuning, so case (b) has no second layer to reorder. V (effcfg output, source column: exactly these 5 non-default knobs).
- Earned automations (data/unlocks/automations.json): auto_equip sets `resource.gearDecisions`=1 and `leveler.gearScore`=1 (overlap with the row, but the same values: identical result either way); auto_quests sets `quests.autoAll`, `quests.autoGapMin`, `quests.autoDayCap`; auto_vault_tidy sets `loot.vaultTidyAuto`. The last two are not in the row. All three unlock on a Baal kill, so a fresh recert character has none earned (the gate reads the per-hero ledger). Even if one were earned, case (a) needs a differing value on an overlapping key: only the two auto_equip keys overlap and the values match. V (read; "fresh hero has no ledger" is U, not run).
- No dashboard edit in a measured run (nothing drives the dashboard).

## placerwire (2cfc31dda)

Change: `wireTidy` (cmd/d2bot/vaulttidy.go) also sets `Keeper.Placer` and `Footprint`. Consumer: `Keeper.addPlayer` (internal/vaultkeep/place.go), called from `vaultBack` (equip.go, the displaced piece of an Equip or a Stow, both player orders through the vault API/watch) and `equipdirect.go:555` (direct-equip repair, `quiet` and direct-equip disabled when `measured()`). With Placer nil (rc) such items went to the shelf, with Placer set they get a tab position.

Constructed differing case: a player Equip order that displaces a worn item, or a charm Stow, with the vault enabled. Then rc files the record on the shelf and main on a tab. The Andariel run issues no vault orders (the bot's own gear equip goes through `leveler.Equip` and `town`, not `Keeper.Equip`; grep of callers of `vaultBack`: only equip.go:665 and :759). `measuredRun()` (D2BOT_RUN set) is wired as `k.Measured`; the automatic tidy also refuses under `measured()`. V (read).

## effcfg comparison (rc worktree at 1767faa24 vs main f70245953)

- `effcfg --app`: byte-identical output, 2251 lines, hash bfaf8094fdc6 on both. V
- `effcfg --lab`: byte-identical output, hash 62392c854fee on both (2214 lines). V
- Scenario rows: `level.fresh-andariel-b-recert` and `-sorc-b-recert` do not exist on rc (levelfresh.json is new on main), so there is no rc output to diff. On main: Paladin hash 37e87fbde423, Sorceress e12f5c5c5439, 5 row knobs each (above). The layering change only matters for a row plus config overlap, absent here.

## What the stand-in soak write-up can claim

- The effective knob set of an app/lab run on main equals the rc's (hash bfaf8094fdc6, `effcfg` diff empty), so cfgorder cannot alter it.
- On the recert rows no automation, config or dashboard layer competes with the row, so knob precedence is the same as on the rc; the vault placer is unreachable in a measured run.
- It must not claim: that behaviour with a dashboard edit, an earned automation or player vault orders is unchanged (it is not; that is the point of both changes), or that the other main-vs-rc changes (see rc-vs-main-engine-diff) are covered. I did not review other commits touching `cmd/d2bot` (glancewire_reset, playcapwire, milestone).
