# Mode overlay (modevars)

Rule: [ADR 0035](adr/0035-one-system-mode-keyed-variables.md); design: [mode-keyed-variables-2026-12-07](design/mode-keyed-variables-2026-12-07.md) section 4.

- `data/modevars/hardcore.json`: `{"mode", "knobs": {key: {value, tag, source}}, "classes": {class: {key: row}}}`. Softcore has no file.
- `internal/modevars` loads and validates: unknown field, knob key or class, value outside the knob range, tag other than V/S/U, or an empty source is an error naming it. Class names come from the caller (lowercase classdata names), no class literal here.
- `bot.Config.BuildTuningWith(mode, overlay, class)` applies defaults, profile, overlay, explicit overrides in that order; an overlay for another mode errors.
- Seeded rows are the knob rows of design note section 5 (1, 2, 5 to 8, 9 for `boss.brPotions`, 10), all S and UNVERIFIED until a hardcore arena cell measures them. Boss rows, class `safety` blocks and `pullMin*` are data outside the knobs (cards bossliterals, bossmoderows).
- Not done here: calling `BuildTuningWith` from `cmd/d2bot` (needs the mode resolved at character load, card modeflag), the start log line (`Overlay.Summary` is ready) and the `GET /knobs` mode field.

## Data rows outside the knobs (bossmoderows)

Boss encounter rows (`internal/boss/encounters.json`) and class `safety` blocks (`internal/combat/classdata/profiles.json`) take an optional `modes.hardcore` object that overrides existing values only (encounter: `retreatPct`, `chickenPct`, `drinkPct`, `pullMinPct`, `crowdN`, `crowdRetreatPct`, `pullMinPotions`; safety: `crowdN`, `crowdPortalPct`) and needs a `source` starting V, S or U. `Encounter.ForMode(mode)` and `SafetyRule.ForMode(mode)` return the merged row, validated by the plain-row rules; an unknown mode or field is an error naming it, rows without `modes` are returned unchanged. No hardcore value is filled (U, nothing measured). Not wired: the callers still read the plain rows until card modewire passes the mode.
