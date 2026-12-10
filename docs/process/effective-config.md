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

## effcfg versus the bot, per way of getting a config

Layer numbers are those of the order above. `go test ./cmd/d2bot -run TestMergeSitesAgree` feeds the same inputs (preset, config file, saved tuning.json, row and env knobs, `D2BOT_RUN`) to effcfg and to the real d2bot path (`withPlayerTuning`, `withGearPolicy`, `BuildTuning`, `NewTuner` on a saved file) and requires equal values for every knob (V: runs in the default `go test`).

| how a run gets its config | layers, in order (later wins) | `effcfg --app --check` describes it? |
|---|---|---|
| packaged app (`d2bot play`, bundle) | default, player preset, d.idle preset (`internal/apppreset`), config file keys, saved `tuning.json` of the instance or the active character, ladder post hook, earned automations for keys the player did not set | yes for default plus presets (V: `TestEffectiveConfigMatchesTheRealApp`, case "app preset"); a config file via `--config`, saved edits via `--state DIR` (V: cases "app, config file...", "saved edit..."). Not modelled: handicap profile, mode overlay, per-character plan, earned automations (listed under `unlocks`, locked). `--check` asserts the features of `release/features.json` on the preset only |
| lab default (`--lab`; any gate or soak with `D2BOT_RUN` and no ladder) | default, measured-run policy (`withGearPolicy`: gear and points decisions = 1), config file keys, saved tuning.json | yes (V: "lab default", "lab, config file over measured policy"); no player preset, the ladder is off |
| scenario row (`tools/provingground/run.sh` through `cmd/d2scenario`) | default, measured-run policy, config file keys (if the row passes one), then the row's `trigger.knobs` plus `D2SCEN_KNOBS` written by the runner as the instance's saved `tuning.json` | yes (V: "scenario row", "scenario row, env knobs", the two "no --state" cases). The runner's own SETUP argv and capabilities are in the dump, not compared to the bot |
| `--state DIR` | adds the saved `tuning.json` of DIR as the last knob layer | yes: it is the dump's name for layer 5 |
| per-character `tuning.json` | the active character's file is swapped in as the saved file (`cmd/d2bot/charwire.go`) | same as `--state` pointed at that character's state dir (U: charwire swap itself is not driven by this test) |
| dark-launch defaults | not a layer: a dark knob is a code default of 0 plus its row in `data/darklaunch/`; the dump shows it as `default` | yes, trivially (it is the default layer) |

One disagreement was found and fixed (2026-12-10, V by the test failing before and passing after): in lab and scenario mode effcfg applied the row and `D2SCEN_KNOBS` layers BEFORE `--config`, so a config key beat the row's key. The real path is the other way round (the runner writes the row knobs as the saved tuning.json, which layers over the config file). effcfg now applies row and env knobs after the config file. This only changes the printed dump when `--config` and a row name the same key; shipped behaviour (the bot) is untouched and the `--app`, `--lab` and scenario hashes without `--config` are equal before and after (list in card TASK-32633).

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
