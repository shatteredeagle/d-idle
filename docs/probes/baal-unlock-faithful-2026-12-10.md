# Baal unlock detection, faithful synthetic save (gate G7)

> status: evidence for gate G7, refreshes [baal-unlock-synthetic-2026-12-10.md](baal-unlock-synthetic-2026-12-10.md). SYNTHETIC SAVE, mechanics only, not a real Baal kill. Provenance CHEATED/IMPOSSIBLE (hand-built files, no character).

## What changed
The fixture of `cmd/d2bot/automation_baal_synth_test.go` now writes the bytes game.exe writes at the kill (decomp76 (docs/research/decomp76-baal-unlock-2026-12-10.md, branch agent/decomp76) Q2..Q4, V run, 264 cases): quest word 0x28 = 0x2001 (bits 13 and 0, was 0x8001), header 0x25 = 5 x (d + 1) with d the highest killed difficulty (was 0), and bit 7 of byte 0xa8 + d (was always 0xa8). Pinned by `TestSyntheticBaalBytesMatchGame` for Sorceress and Paladin on Normal, Nightmare and Hell: it fails if the word or the progression byte drift, and checks that the progression byte alone unlocks the next difficulty in `saves.Progress`.

## Ran
`go test -count=1 -p 1 -run SyntheticBaal ./cmd/d2bot`: both tests pass (V by the run). Same asserts as the first probe: 4 ledger lines, hardcore flag, counters 4 and 1 points, no double count, hero and account unlock, knobs.

## Honest scope
- Proven: scan, `quest.BaalDead` (bit 0) on the real word 0x2001, the ledger and the gate unlock, and the save-side Nightmare unlock from the progression byte.
- Not proven: a real kill (the on-disk bytes of the game's save writer are U, decomp76 Q6), and the restart into Nightmare. The bot cannot do that restart today (decomp76 B1: `okDifficulty` refuses Nightmare; B2: `Return` at character select opens the difficulty box and no key is sent). Those are separate fixes and were not changed or tested here.
- What G7 can claim for 0.1.7: "Baal kill detected from the save and the Nightmare gate unlocked in the account ledger and save". Not claimable: "the bot restarts into Nightmare".

RESTART INTO NIGHTMARE: NOT VERIFIED (B1/B2). Limits: synthetic save, no real kill, on-disk writer bytes U.

GATE G7: MET (detection and Nightmare unlock in ledger and save verified with game-faithful bytes; restart into Nightmare NOT claimed: decomp76 B1/B2, fix held for 0.1.8)
