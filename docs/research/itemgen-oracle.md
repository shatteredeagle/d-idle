# Item generator oracle: game.exe's own item rolls in the emulator

> status: current (2026-11-28, cards itemoracle-probe TASK-1182, upgrade-remake-trace TASK-1183, itemgen-cubemods TASK-1184, itemgen-rare TASK-1185). Gap list and proof standard: `docs/research/d2d-item-generator-gaps-2026-11-28.md` (sections 2 to 4).

Tags: **V** checked here (says how), **S** secondary, **U** unverified. No game, no Wine: everything below ran in the emulator image on the worker host (`docs/emu-image.md`) at nice 19.

## 1. The probe (G0a)

`tools/emu/igo_probe.py` (run through `tools/emu/igo_run.sh`, which points at the image's pinned upstream checkout) builds on upstream's `drops.Oracle(items=True)`: a fake item unit, the real stat functions hooked into a Python stat store, the item's seeds taken off a game seed `{seed, 666}` as a drop's are. Per job it calls FUN_00557ab0 with its "quality too" argument 1, so the asked quality goes through game.exe's own dispatcher and finishing tail. Nothing of the roll is re-implemented.

```
tools/agentrun.sh <agent> --ttl 900 -- bash tools/emu/igo_run.sh igo_probe.py rin,amu,jew,uap 6 40 1-500
tools/agentrun.sh <agent> --ttl 300 -- bash tools/emu/igo_run.sh igo_tables.py 301 1137     # affix ids -> table rows
```

Seeds: job s uses game seed `s * 0x9E3779B1` (32 bit), high word 666. Line format (the twin G0b prints the same):

```
SEED CODE iILVL qASKED: seeds UNIT OWN | qMADE rare RP/RS auto A pre P1,P2,P3 suf S1,S2,S3 eth E sock N def D dur C/M [stat:param=value,...] -> OWN_AFTER
```

| Field | Where it is read | Tag |
|---|---|---|
| qMADE | item data +0 | V (6 for a rare, 8 crafted, 4 magic) |
| rare RP/RS | data +0x32 / +0x34 (rare name ids) | V that they are set for 6 and 8 and 0 for 4; the id base (RarePrefix vs RareSuffix numbering) U |
| pre / suf | data +0x38.. / +0x3e.. (three words each) | V: a suffix id is the MagicSuffix data line, a prefix id minus 747 the MagicPrefix line (checked by the mods: Ocher res-ltng, Viridian res-pois, of the Ox str, of Frost Novas charges skill 44) |
| auto | data +0x36 minus the automagic base | S (upstream drops.py) |
| eth | data +0x18 bit 0x400000 | V (6 percent of rare caps) |
| sock, def, dur | stats 0xc2, 0x1f, 0x48 / 0x49 from the hooked store | V (values present) |
| props | the item's modifier list, ValShift applied | V |

Note: the affix table's name field read at record +0 is shifted against the txt lines for suffixes; use the txt lines, not that name (V: igo_tables.py prints both).

### Results (V, emulator runs 2026-11-28)

- Deterministic: rerun of 200 lines byte-identical.
- Speed: about 140 items a second on one process (2 000 rares in 14.3 s). The gap doc's 0.7 million game-side items: about 85 CPU minutes, under 10 minutes over 8 processes.
- **R1 (rare affix count)**: rings, amulets, caps at ilvl 40, 500 each: 3 / 4 / 5 / 6 affixes 63 / 115 / 197 / 125, the 1:2:3:2 table of the gap doc; jewels 257 / 243 for 3 / 4. The gap doc's S becomes V.
- **R8 (finishing tail on rares)**: 31 of 500 rare caps ethereal (6.2 percent): the tail runs for rares. V.
- **C1 (crafted count)**: amulets and rings, 1 000 per ilvl: ilvl 20 gives 1 / 2 / 3 / 4 affixes 400 / 190 / 206 / 204; ilvl 40: 2 / 3 / 4 590 / 206 / 204; ilvl 60: 3 / 4 796 / 204; ilvl 80: all 4. A 0..4 draw raised to the ilvl floor (1, 2, 3, 4). V. These are the random affixes only; the recipe's fixed mods come from the cube.
- Charged-skill suffixes (group 44, `charged`, rings, amulets, circlets, gloves) appear on 77 of 1 000 rare rings and amulets at ilvl 40: game.exe's own result, the table allows them (V by table read). The fork's rare roll must produce them too.

Not hooked or not covered yet: the drop request's forced affixes and flags (args +0x40 and the creation flags, R10 / F1 / E1); the owner's class (class-specific rows on class items, R4); gambling and imbue entry points. Each needs a job field when its fix card runs.

## 2. Base upgrade (G5): what game.exe keeps

Traced on fork branch `itemgen-trace`, commit `6c09f378f` (on the private remote), section "Base upgrade (mod): what is kept" of the fork's `docs/research/re/cube.md`. Summary:

- FUN_0055a2a0 copies by save and reload; the class is changed; FUN_00557ab0 runs without the quality step. V (disassembly read).
- Kept: quality, unique / rare / affix ids, ilvl, the ethereal flag, sockets and their contents, all mods; nothing re-checks the new base's socket cap. V read.
- Redrawn: defence `minac + rand(maxac - minac + 1)` of the new base (V run), durability max = the new base's, current `dur/2 + rand(dur/2)` (ratio not kept, V run), a stack's quantity (V read only).
- Lost: the ethereal +50 percent defence and damage and the halved durability (written only at creation). V read, defence also V run.
- Seed: the copy's unit seed restarts from the input's fingerprint; defence, durability and then the output mods' chance rolls draw from that stream in that order. V read.

## 3. Cube output mods (G4)

Fork branch `itemgen-cubemods`, commit `03f0839c4` (on the private remote): `cube_make` applies the five output mods with the item as target (sockets open, ac% lifts an armor's defence first) and rolls a copied input's mods on a stream seeded from its fingerprint (`Item::uid`), which section 2 confirms for the copy. `test_cube` checks a socket output in range, spread over inputs and the same for the same input, and the safety ac% lift (V: built and run on the worker host). Open: for a NEW item (usetype / code outputs) the fork rolls the mods on the item's own seed after making; whether game.exe uses the unit seed there instead is U (G5b or G0b settles it with the oracle). The equality check against the oracle on the 7 socket rows waits for the twin (G0b).

## 4. What remains

| Card | State |
|---|---|
| G0a itemoracle-probe | done (this page, section 1) |
| G5 upgrade-remake-trace | done (section 2) |
| G4 itemgen-cubemods | fork change and unit test done; oracle equality waits for G0b |
| G1 itemgen-rare | not started: the port needs FUN_005c21a0 / FUN_005c1bf0 / FUN_005c1e80 traced; the oracle above is ready for it, and G0b's twin (the fork's drop-dump `items` mode extended to qualities 6 and 8) is the equality test |
| G5b upgrade-remake | can start now from section 2 |
