# Saved tuning.json and the app preset

Fix of the 0.1.6 report "Identify all is not available: paying for reveals in gold is switched off" although
`go run ./cmd/effcfg --app` showed `loot.vaultRevealGold` = 1.

Cause (V: `TestTunerSavedFileLayersOverPreset` fails on the old `internal/bot/tuner.go`, passes now): the tuner
replaced the whole preset/config knob map with the saved `<state>/tuning.json` as soon as that file existed, so any
preset knob missing from the file (a file written by one dashboard edit, or by an older build before the knob
existed) fell back to the code default. `effcfg` resolves without that file, so it could not see it.

The per-character file (`characters/<name>/state/tuning.json`, parked and swapped in by charsel as `state/tuning.json`) goes through the same load (`TestTunerCharacterFileLayersOverPreset`). Both files on the Mac need the same check (use `--state` on each dir).

Now: the preset and config file are the base; saved keys are applied on top (an explicit saved 0 wins); only keys
edited in the dashboard are written to the file; a reset of a knob falls back to the preset value. The bot logs
`saved tuning overrides preset/config knobs` with the key list at start when a saved key differs from the base.

## Check on the Mac (read only)

The instance state dir is `<data>/instances/<name>/state/` (`ip.State()`); for the app `<data>` is
`~/Library/Application Support/d.idle/bundle/data`.

    ls ~/Library/Application\ Support/d.idle/bundle/data/instances/*/state/tuning.json
    go run ./cmd/effcfg --app --state ~/Library/Application\ Support/d.idle/bundle/data/instances/<name>/state | grep -B1 -A2 vaultRevealGold

Keys with source `dashboard` come from the saved file. Other things that can mask the preset: a bot config file
passed with `--config` (its `tuning` map is layered over the preset; `effcfg --config F` shows it as `config-file`)
and the `D2SCEN_KNOBS` / `D2BOT_RUN` environment (measured runs only).
