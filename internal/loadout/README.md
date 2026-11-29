# internal/loadout

The player's combat loadout, `didle.loadout/1` (design: `docs/design/combat-loadout-2026-11-28.md`; cards loadoutmodel TASK-1226, loadoutexec TASK-1227).

- `File`: one per hero (`loadout-<hero>.json` in the state dir, `Store`; atomic write, `.bak` one-step undo). `follow` is `example` (the profile the hero's build selects today), `preset:<profile id>`, `auto` (the planner's `agency.Plan.Rotation`) or empty (the player's own `slots`, skill names only). A missing file is `follow: example`: today's behaviour.
- `Validate`: strict decode plus the codes of design 3.2 (`class_mismatch`, `skill_unknown`, `skill_other_class`, `skill_unsupported`, `word_unknown`, `too_many_slots`, `follow_unknown`, `follow_with_slots`); every text names the class or skill. No fallback to another class.
- `Compile`: the file to a `delivery.Rotation`. Presets keep stages (the profile bands); an own list is one list whose lanes come from the skill's delivery row through `tactics.json` (data: lane and role per purpose and observe, the default tactic per shape, and the ceilings that make a skill "not supported yet": no driver, passive, the summon, curse and trap side loops, utility without a word). A move slot (Teleport) is left to the move lane. Unsupported slots are never compiled and leave a note.
- Presets come from the caller: `combat.(*Profile).Preset` and `combat.ClassLibrary` (golden test `TestPresetFromProfileEqualsRotation`: every profile, levels 1 to 99, equal to `Profile.Rotation`), `AutoPreset` wraps the planner. This package imports `internal/delivery` and the embedded table only.

Not here yet (later cards): words (option B), the API and editor, the fight tape and preview, the store wired into `cmd/d2bot`.
