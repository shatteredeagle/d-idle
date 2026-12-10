# Effective config: one resolved dump, asserted

> status: current (card effcfg). Recommendation 1 of `docs/research/setup-failures-fable-review-2026-12-09.md`: what a hero does is the product of engine flags, knob defaults, the app preset, a config file, scenario row knobs and a few environment variables, and nothing printed that product. This does.

## What it is

`go run ./cmd/effcfg` resolves and prints ONE JSON, with a short hash of all of it:

| command | what it resolves |
|---|---|
| `--app` | the packaged app: code defaults, then the player preset and the d.idle preset (`internal/apppreset`, laid by `cmd/d2bot/ladder.go`), the bundle's d2d argv, overlay on |
| `--lab` | the Proving Ground default: code defaults, the measured-run policy (`D2BOT_RUN` lays `resource.gearDecisions` and `resource.pointsDecisions`, `cmd/d2bot/gearpolicy.go`), `--lockstep` |
| `--scenario ROW [--class C]` | a row of `tools/provingground/scenarios`: the lab config plus the row's knobs and `D2SCEN_KNOBS`, the runner's SETUP and bot d2d argv (`internal/scenario/d2dargs.go`), the capabilities the row needs |
| `--config FILE` | with any of them: a bot config JSON whose `tuning` is layered last |
| `--check` | with `--app`: assert `release/features.json`; exit 1 and one `FAIL feature "id": ...` line per miss |
| `--check --caps a,b,c` | also compare the engine's own `caps` reply with what the features need (the 2-minute live part; an empty list fails) |

Fields: `engine` (pin from `release/fork-pins.json`, `argv`, `setup_argv`, `caps_expected`), `knobs` (every knob: value and the layer that set it: `default`, `app-player-preset`, `app-didle-preset`, `config-file`, `scenario-row`, `env D2SCEN_KNOBS`, `measured-run policy (D2BOT_RUN)`), `env` (the behaviour-changing variables as the run sees them), `plan` (source, build, hash of the embedded plan tables), `overlay`, `warnings`, `hash`. `hash` covers everything else, so an edited or truncated dump does not verify (`Config.Verify`).

Read a dump: look at the knobs whose `source` is not `default` (that is the whole difference from the code defaults), then `engine.argv`, then `env`.

## Shipped-closure digest

The config hash does not cover shipped Go code or most embedded data. `--digest` and `--digest-diff A B` print a separate, report-only digest of the shipped closure; see `docs/process/ship-digest.md`. `D2BOT_RUN` and other environment warnings are not hashed, so `--app` prints the same hash in a measured-run shell.

## Where it runs

- `go test ./internal/effcfg` (default `go test`, no game, no network): the app config satisfies every feature, a miss names the feature and the knob or flag, a lab default golden (`internal/effcfg/testdata/lab-default.golden.json`, regenerate with `go test ./internal/effcfg -update` only on purpose), and the loader fails closed (empty list, a feature that checks nothing, unknown field, missing pin).
- `cmd/d2bot` and `cmd/didlebundle` tests bind the replay to the real code: every knob of the real app tuning equals the dump, and the d2d argv d2bot builds equals `engine.argv`.
- `tools/ci/check.sh --hygiene-only` (and so `tools/preflight-local.sh`) runs the assertion. `tools/preflight-local.sh` also runs `packaging/release.sh --dry-run ci` when the diff touches `CHANGELOG.md`, `release/`, `packaging/`, `docs/releases/` or `tools/didle-release*` (it was a CI-only check that turned main red on 2026-12-08).
- `d2scenario run` writes `config_hash` and `config_dump` (path of `<result>.effcfg.json`) into each result JSON. Empty hash means it could not resolve (the `config_dump` field says why): such a result is not bound to a config and must not be pooled with one that is.

## Add a feature to release/features.json

Every player-facing feature a release note advertises gets a row, in the same PR as the note:

```json
{"id": "short-id", "title": "what the player sees", "knobs": {"group.key": 1}, "flags": ["--engine-flag"], "caps": ["engine.cap"], "overlay": false, "notes": "where it is decided"}
```

- `knobs`: resolved values the app config must have (cite `docs/knobs.md` keys). `flags`: d2d flags in `engine.argv`. `caps`: engine capabilities the live `caps` reply must list (not checkable offline: the pin file has no caps list). A row that requires nothing is rejected.
- Something OFF on purpose goes in `off` with an honest `reason` and what must stay off (`knobs`, `flags_absent`, `setting`); `never_flags` are lab-only flags the app argv must never carry.
- To make a feature true, change `internal/apppreset` (the preset or `D2DArgs`), not a copy: `cmd/d2bot` and the bundle read the same data. The test then tells you the knob or flag that is still missing.

## Limits

Order of the layers the bot applies (V: `go test ./internal/bot -run TunerOrder` builds through the real `NewTuner` path; this block is checked against that test):

<!-- knob-order:begin -->
1. code default
2. handicap profile
3. mode overlay
4. app preset and config file (Config.Tuning; player preset, then d.idle preset, then the config file's own keys)
5. saved tuning.json (instance file or the per-character file swapped in; only keys the player edited)
6. post hooks (the ladder flag)
7. earned automations, only for a key the player has not set
<!-- knob-order:end -->

Not modelled by effcfg: handicap-profile rows and the mode overlay (softcore has none), the hero's own plan choice, and saved `tuning.json` edits unless `--state` names them (saved edits layer over the preset, only the edited keys; a reset falls back to the preset or config value). Earned automations are listed in `unlocks` and apply only to a key the player did not set. Whether the engine binary really has a flag is `--check --caps` on the live engine. Not a config system: it observes the layers, it does not merge them.
