# Item generator oracle: game.exe's own item rolls in the emulator

> status: current (2026-11-28, cards itemoracle-probe TASK-1182, upgrade-remake-trace TASK-1183, itemgen-cubemods TASK-1184, itemgen-rare TASK-1185; G0b TASK-1190, G1, G5b TASK-1192 in section 5; G2, G3, the cube oracle TASK-1193 in section 6). Gap list and proof standard: `docs/research/d2d-item-generator-gaps-2026-11-28.md` (sections 2 to 4).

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

Fork branch `itemgen-cubemods`, commit `03f0839c4` (on the private remote): `cube_make` applies the five output mods with the item as target (sockets open, ac% lifts an armor's defence first) and rolls a copied input's mods on a stream seeded from its fingerprint (`Item::uid`), which section 2 confirms for the copy. `test_cube` checks a socket output in range, spread over inputs and the same for the same input, and the safety ac% lift (V: built and run on the worker host). Settled 2026-11-28 (V read of FUN_00565ab0 at 0x566204 and FUN_0065e9e0): the chance roll `rand(100)` draws on the item's **unit** seed, the mod values on its **own** seed. A new item's streams carry on from its making; a copy's unit seed restarts from the fingerprint while its own seed is a fresh one off the game seed (FUN_00555230). So G4's "roll on the fingerprint" was half right; section 5 (G5b, branch `itemgen-upgrade`) corrects it. The equality check on the 7 socket rows still needs a cube oracle (FUN_00565ab0 in the emulator); the item twin of section 5 does not cover the cube.

## 4. What remains

| Card | State |
|---|---|
| G0a itemoracle-probe | done (section 1) |
| G5 upgrade-remake-trace | done (section 2) |
| G0b itemoracle-twin | done (section 5): `drop-dump igo` + `drops.py igo` on fork branch `itemgen-rare` |
| G1 itemgen-rare | done (section 5): bit-exact on every cell run |
| G5b upgrade-remake | done (section 5), fork branch `itemgen-upgrade` |
| G4 itemgen-cubemods | done: fork change, seed split corrected in G5b, socket-row equality by the cube oracle (section 6) |
| G2 crafted-roll | done (section 6), fork branch `itemgen-fix3` |
| G3 drop-request | done for the cube (section 6), fork branch `itemgen-fix3`; drops pass no request (game.exe's drops: none, S) |
| G6 cube-live-check | waits on the user's ruling on seeded input items (not this card) |

## 5. Twin, rare port, base upgrade (G0b, G1, G5b; 2026-11-28)

All fork commits below are on the private remote (V `git branch -r --contains`). Nothing of the game's code is in this repo; the fork's `docs/research/re/drops.md` section "Rare" and `cube.md` hold the trace.

- **G0b twin** (branch `itemgen-rare`, first in commit `06d932afd`): `drop-dump igo` prints made items in section 1's line format (affix ids as game.exe keeps them: a suffix's id is the fork's row, a prefix's the row plus the suffix rows minus 1, V by the oracle); `drops.py igo CODES QUALITY ILVL FIRST-LAST` runs game.exe's FUN_00557ab0 with its quality step in the emulator and diffs the two line for line. `drops.py items` now also runs the quality step for unique, set and rare asks (it used to redo the pick by hand and never compared the fallbacks): 9994 / 9995, the known elixir.
- **G1 rare port** (commits `06d932afd`, `a3cdd908f`, `e574f1b1a`, doc `63f7e76a9`): the expansion rare routine (R1..R9 of the gap doc; the classic FUN_005c1e80 is not used for expansion items): type-filtered rare names; count {3,4,4,5,5,5,6,6} by a step's low 3 bits, jewels 3 + rand(2); a coin per pick (odd suffix), a failed pick closes its side and does not count; the shared affix filter (rare-capable, class, sockets, groups); mods after all picks, prefix 1, suffix 1, ...; staff mods; the finishing tail; a failed rare goes magic, superior, normal from the saved own seed. Found on the way and fixed: a failed **set** goes magic, not rare (FUN_00557450 V read), and both reseed the own seed first; the class affix (FUN_005c1940) skips the spawnable test, needs rare-capable rows on rares and respects the item's affix groups; the unique / set durability bonus asks FUN_00629930.
- **Equality (V, emulator vs fork on the worker host, nice 19)**: every line equal. Rare: rin, jew, aar, ob1, sst, am1, dr1 at ilvl 30 and 85, 10 000 seeds each (140 000 items). Magic: amu, ob1, dr1 at 30 / 85, 5 000 each. Unique and set asks with their fallbacks: rin, aar, cap at ilvl 1 / 30 (3 000 each) and 8cb, hax, aar at 5 (1 500 each). Bit-exact equality is stronger than the chi-square plan of the gap doc section 3.1, so no statistical test was needed for these cells. Command: `drops.py igo <codes> <quality> <ilvl> 1-10000` in the fork's `tools/emu` with the emulator image's MPQs.
- **G5b base upgrade** (branch `itemgen-upgrade` on top of `itemgen-cubemods`, commits `66e35dbea`, `583ce9909`): `useitem,mod,exc/eli` now changes the code to the tier's base (it did not before); a copied input takes two game-seed draws per unit (the item and each socketed item), its unit seed restarts from the fingerprint, and with `mod` armor durability then defence (weapons: stack, durability) are redrawn from the new base; the ethereal flag stays without its bonus. Checked against game.exe's FUN_00557ab0 (quality step off) in the emulator on 7 exceptional / elite bases, 200 fingerprints each: defence and durability 1 400 / 1 400 equal (V). `test_cube` passes (an upgrade test added). Not kept on the fork's item: block, speed, a weapon's base damage.

Not verified live (no game instance used). Crafted (quality 8) remains the G2 gap.

## 6. Cube oracle, crafted, forced rows, creation flags (G4 box 4, G2, G3; TASK-1193, 2026-11-28)

Fork branch `itemgen-fix3` (on the private remote, V `git branch -r --contains`): commits `4cf9f11b8` (crafted, forced rows, flags, the cube oracle and twin), `8bfcc9e7d` (tests), `bf7f64c4f` (ethereal per cube mod), docs `c48896bd2`, `dadd353c4`, `3f26aaede`. The trace is in the fork's `docs/research/re/drops.md` ("Crafted, forced rows, creation flags") and `cube.md`; nothing of the game's code is in this repo.

- **Cube oracle** (`drops.py cube ROWS CLVL CODES ILVL FIRST-LAST`): FUN_00565ab0 runs natively on game.exe's own compiled cubemain row (FUN_0066a1b0), so the level formula, the type's random base, the creation args and flags, the item maker with its quality step, the output mods and the socket words are game.exe's. Hooked: the item unit (its seeds drawn off the game seed as game.exe draws them), the copy of a `useitem` / `mod` input (the save and reload of section 2, modelled), the inventory and the event. Its twin `drop-dump cube` runs the fork's `cube_make`. Line: the item's code, quality, ilvl, names, the six affix ids, class affix, ethereal, sockets, defence, durability, mods, and the own, unit and game seed lows after. V.
- **What the cube asks** (V read, FUN_00565ab0 0x565fee..0x5660c0): every new item carries "no drop sockets" (8) unless the output says `sock` without a count (0x10), and "never ethereal" (2) unless `eth` (4); the forced `pre=` / `suf=` go to args +0x68 / +0x74. So the gap doc's E1 (one cube output in 20 ethereal in the fork) and E2 (drop sockets on cube normals) are both real fork gaps, now closed; E2's S claim ("without sock no flag") was wrong.
- **Forced rows** (V read, FUN_005c1560): the forced row skips only the level window and is taken at once when it passes the other filters (type, rare, class, group, frequency); one that fails is passed over and an ordinary row is drawn (F2: V, e.g. row 17's shield suffix on a non-shield base). Rare and crafted take a forced row per slot.
- **Crafted** (V read, FUN_005c21d0): names as a rare; count rand(5) raised to the ilvl floor 1 / 2 / 3 / 4 (above 30 / 50 / 70); a coin per pick, a full side gives way; a repeated row or group is redrawn up to 251 times; a pick that finds nothing still takes its slot; no "no affix" failure; mods slot by slot, staff mods, then the tail. A failed crafted (no names) is made normal (C3).
- **Found on the way** (V read and run): after each cube output mod, game.exe re-applies the ethereal x1.5 on an ethereal item (FUN_00660240 calls FUN_0065e4d0): an ethereal armor through a socket recipe gains another half of its defence (264 of 5 000 ethereal inputs differed before the fork did the same). Base weapon damage gets the same x1.5 in game.exe; the fork does not keep base damage (known ponytail).

Equality (V, emulator vs fork on the worker host, nice 19), every line equal:

| Cell | Rows, bases | Items |
|---|---|---|
| socket, `useitem` | 123 aar/qui, 124 axe/lsd, 125 cap/skp, 126 buc/kit; input ilvl 20 and 50 | 8 x 5 000 |
| socket, `usetype,mag` | 15, 16, 147 on axe and lsd | 3 x 5 000 |
| forced | 6 amu; 7..10 rin; 17 buc/kit; 18 ssd; 19 kri | 2 000 each (8 000 for 7..10) |
| crafted | all 36 rows on their base, item level 20 / 40 / 60 / 90 | 144 x 300 |
| crafted asked directly | rin, amu, aar, sst at ilvl 20 / 40 / 60 / 90 | 16 x 3 000 |
| regression | rare, magic, unique / set cells of section 5; `drops.py items` | rare 14 x 10 000, magic 6 x 5 000, unique / set 12 x 3 000; items 9 994 / 9 995 (the known elixir, unchanged) |

Bit-exact equality is stronger than the chi-square plan of the gap doc section 3.1. Not verified live (no game instance used). G6 (the live transmute check) waits on the user's ruling on seeded input items.
