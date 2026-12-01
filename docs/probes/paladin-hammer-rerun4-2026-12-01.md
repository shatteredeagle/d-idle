# Paladin Hammerdin late-cheated run, 2026-12-01 (TASK-1460, card paladinhammer4)

Author: Claude (agent paladinhammer4). > status: FINAL for seed 12, result GREEN (mechanics only). Follows [paladin-hammer-rerun3-2026-12-01.md](paladin-hammer-rerun3-2026-12-01.md), whose late-cheated row was BLOCKED at setup until the hero.Requirer fix (teleportproof) bought Holy Bolt. Tags: V = verified (bot log, results.json).

CHEATED/IMPOSSIBLE hero (clvl 30 by ledgered SETUP before runstart, points spent by `paladin_hammerdin_guide`; see docs/probes/test-characters.md): proves that the skill casts, never balance, pace or what a played hero reaches.

## Run (V)
`tools/provingground/run.sh -id loadout.paladin-hammerdin-late-cheated -class Paladin -seed 12 -parallel 1` via `tools/agentrun.sh paladinhammer4 --ttl 9000`, nice 19, bot b078d8646, lab d2d d7e6d776. 10:09 to 10:23 EST (load 9.4 at start), rc 0, 120 virtual minutes.

| item | value |
|---|---|
| verdict | GREEN (all assertions incl. no_writes) |
| Blessed Hammer cast | YES: 154 `combat kill` lines with `last_skill=Blessed Hammer` (Attack 763, Smite 563); 317 bot log lines mention the skill |
| deaths | 0 |
| writes after start | 0 (ledger: 38 setup lines, then `runstart` as the last line; no_writes ok) |
