# Baal unlock detection, synthetic save (gate G7)

> status: evidence for gate G7. SYNTHETIC SAVE, mechanics only, not a real Baal kill (owner decision 2026-12-10).

SYNTHETIC SAVE, mechanics only, not a real Baal kill (owner decision 2026-12-10). Provenance tag: CHEATED/IMPOSSIBLE (no character exists; the files are built by hand in a test, nothing is recorded in `test-characters.md`). It proves the detection and ledger code path; it says nothing about whether a real game writes the Eve of Destruction word the way the fixture does (U, `internal/quest/baaldone.go`).

## What ran
`go test -count=1 -p 1 -run SyntheticBaal ./cmd/d2bot` (test `cmd/d2bot/automation_baal_synth_test.go`). No game, no memory writes. Four hand-built v96 `.d2s` files go through the real path `scanSaves` -> `saves.ProgressFile` -> `quest.SaveSource` -> `quest.BaalDead` (EvSave) -> `Gate.ObserveAs` -> `Ledger.Record` (`account-feats.jsonl`) -> `Gate.Statuses` / `Knobs`:

| hero | class | mode | Eve of Destruction word 0x8001 on |
|---|---|---|---|
| SynSorcN | Sorceress | softcore | Normal |
| SynPalNM | Paladin | softcore | Normal, Nightmare |
| SynHcPal | Paladin | hardcore | Normal |
| SynCtrl | Sorceress | softcore | none (control) |

## Asserted (all pass, V by the run above)
- Exactly 4 ledger lines (3 heroes on Normal, 1 on Nightmare), the hardcore flag only on SynHcPal, no line for the control.
- Counters: Normal 3 heroes, 4 points (hardcore weight 2 from the catalog); Nightmare 1 point.
- A second scan (later timestamp) leaves the ledger byte-identical: no double count.
- Hero unlock: Normal kill unlocks quest auto-start and vault tidy; the Nightmare kill adds auto-equip; a hero with no kill is locked on equip.
- Account unlock: with 4 Normal points (needs 3) a never-seen hero gets quest auto-start and vault tidy from the account scope; auto-equip stays locked (1 of 3 Nightmare points). Knobs `quests.autoAll`, `loot.vaultTidyAuto` flip to 1 for it; `resource.gearDecisions` and `leveler.gearScore` stay 0 until the Nightmare kill.
- The control hero is unlocked only through the account scope, by design (its own ledger line is absent).

## Not covered
A real Baal kill, the live memory path (`watchFeats` with game quest words), Hell difficulty (not in the catalog).

GATE G7: MET (synthetic save, mechanics only, owner decision 2026-12-10)
