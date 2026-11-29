# d2d fork item generator vs game.exe 1.14d: random cube recipes

> status: current (TASK-1179, card itemgen-gaps, 2026-11-28). Research only: nothing in the fork was changed. Consumer: lootspec (TASK-1171, the UI cube of `docs/design/loot-vault-player-agency-2026-11-28.md` section 8) and the fork fix cards in section 4.

User decision 2026-11-28: vanilla statistical correctness is the baseline for d.idle. Gaps of the private d2d fork against game.exe 1.14d are fixed before we deviate on purpose. This page lists the gaps for the random-roll Horadric Cube recipes, says how to prove equality, and proposes the fix cards.

Tags: **V** checked this session (says how), **S** secondary (a reference recreation or the fork's own research note, not re-traced here), **U** unverified.

## 1. Sources

| Source | What it is | Use here |
|---|---|---|
| fork `components/rules/rules.hpp` (`generate_item`, `pick_affix`, `affix_level`, `apply_mod`), `components/rules/cube.hpp` (`cube_match`, `cube_make`), `components/game/loot.hpp`, `components/game/item_text.hpp` | the fork's item maker and cube, at fork commit `bf7671a78` (on the private remote, V `git branch -r --contains`) | read in full for the paths below (V source read) |
| fork `docs/research/re/cube.md` | the fork's trace of the 1.14d transmute (FUN_005665f0, FUN_00565ab0, the creation flags) and its own "Gaps" list | S (the fork's trace; not re-traced here) |
| fork `docs/research/re/game-calls.tsv`, `game-functions.tsv` | the 1.14d call graph | V read: the quality dispatcher FUN_00557450 calls FUN_005c21a0 (rare), FUN_005c21d0 (crafted), FUN_005c1bc0, FUN_005565e0 (magic); FUN_005c21a0 calls FUN_005c1bf0 and FUN_005c1e80 |
| D2MOO (ThePhrozenKeep, public recreation of 1.10f with 1.14d address notes): `D2Game/src/ITEMS/ItemsMagic.cpp`, `Items.cpp`, `ItemMode.cpp`, `D2Common/include/D2Items.h` | reference for the rare, crafted, magic and finishing logic | S only: 1.10f, not always accurate; read, nothing copied. The Redivius recreation was not consulted |
| CubeMain.txt from the game's own archives (printed with `cmd/mpqcat`, kept out of the repo) | which enabled rows roll randomly, with their lvl / plvl / ilvl and mods | V read: the row families below; no table text is copied here |

## 2. The gap list

Two kinds of difference matter differently:
- **stat**: the distribution of outcomes differs (a player would see other items over many tries). These break the baseline.
- **seq**: only the order in which random numbers are drawn differs; each outcome keeps the same distribution. These matter for bit-exact replays only.

### 2.0 Shared: the rare roll is not game.exe's (affects every rare, not only the cube)

The fork's rare branch in `generate_item` (quality 6) is used by monster drops (`loot.hpp`), the cube, imbue and gambling (V source read: the branch runs before the magic branch and does not look at the unit seed).

| # | Fork today (V source read) | game.exe 1.14d | Kind | Tag of the game side |
|---|---|---|---|---|
| R1 | affix count uniform 3..6 for every base, jewels included | count from an 8-entry table indexed by a random number's low 3 bits: 3 one time in 8, 4 two in 8, 5 three in 8, 6 two in 8; jewels 3 or 4 with even odds | stat | S (D2MOO rare roll; 1.14d function FUN_005c1bf0 by call graph, V that it exists and is called from the rare dispatcher) |
| R2 | strict prefix, suffix, prefix, ... alternation | a coin per pick chooses suffix or prefix; a side that is full (3) or that found nothing is closed and the pick goes to the other side; a failed pick does not count | stat (the prefix / suffix split differs) | S |
| R3 | rare name pair: uniform over all rare name rows | uniform over the rare name rows that allow the base's item type; the item is not made rare when either side has no row | stat (names); also the fallback below | S |
| R4 | no class-specific filter in `pick_affix` | affixes tied to a class only on items of that class or none | stat, on class items | S |
| R5 | pick weight drawn below the total | drawn from 0 to the total inclusive; the last candidate takes the extra point (the fork's magic path already does this) | stat, tiny (1 in total+1) | S |
| R6 | each affix's mods rolled right after its pick, with no item target (`apply_mod` without the item) | all picks first, then the mods slot by slot (prefix 1, suffix 1, prefix 2, ...), applied to the item | seq for the order; **stat** for the missing target: an enhanced-defence affix does not lift the base defence to its maximum first, durability affixes do not raise durability | V fork; S game order |
| R7 | no staff mods on rare staves, wands, scepters, class items | staff mods also on rares | stat | S |
| R8 | no finishing tail on rares: no ethereal chance, no automagic class affix (the fork's `finish` is skipped by the early return) | the tail runs for rare and crafted too (ethereal unless the drop forbids it; automagic for bases with an auto prefix) | stat | S (D2MOO finishing step) |
| R9 | no fallback: a rare with no affix is returned as is | rare that fails becomes magic, then superior, then normal, each from the saved seed | stat, rare (only when nothing fits) | S |
| R10 | `generate_item` ignores the drop request's forced affixes and flags (struct +0x40 noted as missing in the fork's own comment) | see 2.2 | stat | S (fork cube.md) |

### 2.1 Crafted items (`usetype,crf`, 36 enabled rows: hit power, blood, caster, safety)

| # | Fork today (V source read of `cube_make`) | game.exe 1.14d | Kind | Tag |
|---|---|---|---|---|
| C1 | made as a rare (quality 6, all of 2.0 applies) then relabelled quality 8 | its own routine FUN_005c21d0 (V called from FUN_00557450): rare name pair as R3, then a random affix count drawn 0..4 and raised to a floor by item level: 1 up to ilvl 30, 2 for 31..50, 3 for 51..70, 4 above 70; so at most 4 random affixes | **stat, large** (the fork gives 3..6) | S (D2MOO crafted routine; matches the community "1 to 4 affixes by ilvl" rule) |
| C2 | as R2 | a coin per pick, suffix or prefix; a repeated id or group is rerolled up to a fixed number of tries | stat | S |
| C3 | fallback none | a crafted roll that fails becomes a normal item | stat, rare | S |
| C4 | item level: half the character level plus half the input's ilvl, each rounded down, 1..99 | the same (lvl / plvl / ilvl columns of the rows; formula in fork cube.md) | none | V rows, S formula |
| C5 | the four fixed recipe mods rolled on the item's own seed, but without the item as target | with the item: a fixed `ac%` (safety rows) lifts the defence as on any item; sockets would be honoured | stat (safety armor defence) | V fork, S game |
| C6 | required level shown as the highest affix requirement + 10 + 3 per affix (`item_text.hpp`) | the same rule | none | V fork, S game |

### 2.2 Forced prefixes and suffixes (`pre=` / `suf=`, 8 enabled rows: the prismatic amulet, the four resist rings, the spiked shield, the sword, the polearm)

| # | Fork today | game.exe 1.14d | Kind | Tag |
|---|---|---|---|---|
| F1 | `pre=` / `suf=` are parsed into the output (`cube.hpp` compile) and then never passed to `generate_item`: the output is a random magic item of the base | the forced row is handed to the magic roll as the preferred row; it is taken when it passes the usual filters (level window, type, group, frequency); the other side rolls normally (a suffix is forced when no prefix came) | **stat, total** (the named outcome almost never appears) | V fork; S game (D2MOO magic roll with a preferred row) |
| F2 | n/a | a preferred row that fails a filter does not abort: a normal random row is drawn instead | stat at the edges | U for 1.14d (S in D2MOO only) |

### 2.3 Base upgrades (`useitem,mod,exc` / `eli`, 8 enabled rows: unique and rare weapons and armor)

| # | Fork today | game.exe 1.14d | Kind | Tag |
|---|---|---|---|---|
| U1 | the input is copied and only its code changes: the old base's defence and max durability stay; damage follows the new code because the fork does not store base damage on the item | the item is re-made on its new class (FUN_00557ab0): defence drawn in the new base's range, durability from the new base, stacks; then the item's own mods apply on top | **stat**: an upgraded armor keeps its old defence | V fork; S game (fork cube.md) |
| U2 | the fixed `levelreq` mod is rolled off a constant seed (`Rng own{0}`), without the item as target | rolled on the item's own seed | none in practice (the rows use a fixed value) | V fork |
| U3 | unknown whether re-making keeps the ethereal defence bonus and the current durability ratio | U | U | U: needs the trace of FUN_00557ab0's keep list (card G5) |

### 2.4 Rerolls with a fresh roll (`usetype,mag`, `usetype,rar`)

| Row family | Fork today | Kind | Tag |
|---|---|---|---|
| 3 perfect gems + magic item (output level = input ilvl) | a new magic item through the fork's traced magic path (FUN_005565e0 port) with unit and own seeds from the game seed: matches the trace except the drop flags (2.6) | none known beyond 2.6 | V fork; S game |
| 6 perfect skulls + rare (40% clvl + 40% ilvl), skull + rare + Stone of Jordan (66% / 66%) | a new rare through 2.0: R1..R9 all apply | **stat** | V fork |
| 3 rings -> amulet, 3 amulets -> ring (75% clvl) | new magic item, as the magic reroll | none known beyond 2.6 | V fork |
| type outputs (`pole,mag,...`) | random base of the type on the game seed (FUN_00565930 port) | none known | V fork; S game |

### 2.5 Socket recipes and mods on outputs (`useitem` + `sock` mod 1..6: 4 rows; `usetype,mag` + `sock` 1..2: 3 rows)

| # | Fork today | game.exe 1.14d | Kind | Tag |
|---|---|---|---|---|
| S1 | output mods are applied without the item as target; the `sock` property (Properties func 14, V table read) needs the item and does nothing: **these recipes give no sockets** | sockets drawn in the mod's range and capped by the base, type and item level | **stat, total** | V source read (U by run: no fork test makes one) |
| S2 | `useitem` and `mod` outputs roll their mods off a constant seed (`Rng own{0}`), so any chance or range is the same every time | the item's own seed | stat (would show once S1 is fixed: the 1..6 roll would always land on the same value) | V fork; S game |
| S3 | `sock=N` output words (the Stone of Jordan socket row) are handled outside the mods: magic and tempered at most 3, set to crafted 1 | the same | none | V fork, S game |

### 2.6 Creation flags the cube passes (all `usetype` / code / type outputs)

| # | Fork today | game.exe 1.14d | Kind | Tag |
|---|---|---|---|---|
| E1 | no flags reach `generate_item`; the finishing tail rolls the 5% ethereal chance on every new weapon or armor (magic, normal, superior; rares skip it only because of R8) | without `eth` the cube passes "never ethereal" (fork cube.md: flag 2; D2MOO names 2 never-ethereal, 4 always-ethereal) | **stat**: about 1 in 20 fork cube outputs is ethereal, none in the game | V fork; S game |
| E2 | the drop socket roll (33% on normal and superior) runs on cube normals, e.g. the low-to-normal rows | without `sock` no flag, so the drop roll also runs in the game; with `sock=N` the flag "no sockets" (8) applies first and the count is set afterwards | none for today's rows (U whether any `sock=N` row makes a normal item) | S |

### 2.7 Outside this card, noted

- Ladder-flagged rows (the upper rune upgrades, 21 enabled rows) are skipped by the fork's matcher. Whether 1.14d allows them in a single-player game is the open point of the design note section 8.1; a deterministic-recipe question, not a generator one (U).
- Gambling and imbue call `generate_item` without a unit seed; the fork's own comment says magic there "isn't game.exe's", and their rares inherit 2.0 (V source read). Fixing 2.0 fixes their rares too.

## 3. How to prove statistical equality

### 3.1 Oracle: game.exe's own functions in the emulator (no game, no character)

The worker host has the emulator image that maps the 1.14d game.exe and calls its functions natively (`docs/emu-image.md`, V that it exists and is documented; earlier oracles such as `tools/emu/tre_act.py` drew native treasure-class and quality rolls). The plan:

1. **Probe (card G0a)**: can the emulator run the quality dispatcher FUN_00557450 (or the cube's item maker FUN_00558d90) on a prepared item with a given seed, base, ilvl, quality and drop flags, and read back the affix ids, rare name ids, stat list, defence, durability, sockets and the ethereal flag? U until tried; the treasure-class oracle shows the loader and the seed calls work.
2. **Twin (card G0b)**: a fork test mode (the `verify_*_mode.inc` pattern of earlier oracles) that calls `generate_item` and the cube's per-output steps with the same seeds and prints the same line format.
3. **Bit-exact first**: when both sides take the same two seeds (unit seed and own seed), the lines must be equal for every seed. Equality on 10 000 seeds per cell proves the distributions equal for those inputs, which is stronger than any test. After the fix cards land, this is the expected result.
4. **Statistics where bit-exact is not reachable** (seed plumbing differs, or before the fixes, to size the gaps): per cell, N = 20 000 items per side.
   - Categorical features (affix count, prefix / suffix split, each affix row id, rare name ids, socket count, ethereal yes/no, fallback quality): Pearson chi-square test of homogeneity, bins with an expected count under 5 merged.
   - Mod values (small integer ranges): the same chi-square on the values; defence and durability after an upgrade: two-sample Kolmogorov-Smirnov.
   - Multiplicity: Holm correction over all features and cells, family-wise alpha 0.01.
   - Power: with N = 20 000 per side a 1.5 percentage point shift of a category near 10% is found with power about 0.9 at alpha 0.001 (two-proportion normal approximation: n per side = (3.29 + 1.28)^2 x 2 x 0.09 / 0.015^2, about 16 000). Every gap marked "stat" above is far larger than that (R1 moves whole categories by 12 points, C1 by tens of points, F1, S1 and E1 by up to 100 or 5 points).
5. **Cells** (base x item level band x recipe family), about 55:
   - crafted: an amulet and a ring (no `upg`), a helm and a rod (staff mods) x the four ilvl bands of C1: 16
   - rare reroll: ring, jewel, body armor, a class item with an auto prefix, a staff, each at ilvl 30 and 85: 10
   - magic reroll: amulet, a sword, a circlet (magic level weighting) at two levels: 6
   - forced affix: the 8 rows once each (forced row rate must be 100% where the filters allow it): 8 at N = 2 000
   - sockets: the 7 socket rows: 7 at N = 5 000
   - upgrade: the 8 rows: 8 at N = 2 000 (defence, durability)

### 3.2 End-to-end check in a game.exe lab slot (card G6, small)

The emulator tests the makers; one live check proves the cube path of game.exe calls them with the inputs and flags we assume (level formula, flags, mod chances). On a hidden instance (i1..i5, the 23:00 to 07:00 window): put input sets in the inventory, move them into the cube with the instance's input helper, press Transmute, read the output with the memory reader, about 30 transmutes per family (crafted, rare reroll, forced affix, socket, upgrade). The features of those 150 items must fall inside the emulator oracle's distribution (chi-square goodness of fit against the oracle, not a power test). Lab time: about 10 s per transmute with input, so about 30 minutes of transmutes plus setup, one session of at most 60 minutes.

Open point (for the coordinator): `d2cheat` has no item verb (V: its verb list), so inputs come either from a save written before launch (a SETUP write, ADR 0014, logged) or from items the bot finds. The provenance rule forbids using results of characters with unobtainable items as parity evidence; the inputs here are obtainable items, but whether a save-written input set keeps the character clean for this purpose is a ruling, not ours to make.

### 3.3 Lab-time estimate

| Step | Where | Time |
|---|---|---|
| G0a probe | worker host, emulator at nice 19 (allowed any hour) | half a day of agent time; seconds of CPU |
| G0b twin and the 55-cell run | worker host at nice 19 | 1 day of agent time; the run U: emulator speed for one item is not measured; at 200 to 1 000 items a second, the 0.7 million game-side items take 12 to 60 CPU minutes (the fork side is native and quick), over 8 processes 2 to 8 minutes |
| G6 live check | one hidden instance, night window | under 1 hour |

## 4. Fix plan (cards)

All fork cards hold `exclusive: fork-branch:<name>`, commit and push to the fork's private remote the same day, and never put patches in this repo. Each fix card closes with the bit-exact or statistical check of 3.1 for its cells, against two bases of different classes or types (build-flexibility rule applies to the bot only; the fork rule here is "two item types per path").

| Order | Card | What | Size | Exclusive | Start now? |
|---|---|---|---|---|---|
| 1 | **G0a itemoracle-probe** | the emulator probe of 3.1 step 1 (no fork change) | S | none (emulator image read only) | **yes** |
| 1 | **G5 upgrade-remake-trace** | docs-only trace of FUN_00557ab0 when the cube changes a base (what is redrawn, what is kept: defence, durability, ethereal, sockets), into the fork's cube.md | S | `fork-branch:itemgen-trace` | **yes** (d2-decomp agent) |
| 2 | **G1 rare-roll** | port the 1.14d rare routine (R1..R9): count table, coin per pick, filtered rare names, class filter, inclusive weight draw, mods after all picks with the item as target, staff mods, the finishing tail for rare and crafted, the rare -> magic -> superior -> normal fallback | M | `fork-branch:itemgen-rare` | **yes**; owns `generate_item` for this wave |
| 3 | **G2 crafted-roll** | crafted routine (C1..C3) on top of G1's shared pick loop; quality 8 kept end to end | S | `fork-branch:itemgen-crafted` | after G1 (same function) |
| 3 | **G3 drop-request** | a request struct for `generate_item` (forced prefix and suffix per slot, never / always ethereal, no / always sockets), filled by the cube from the output and by drops with defaults; forced rows as the preferred row of the magic and rare rolls (F1, F2, E1, E2) | M | `fork-branch:itemgen-request` | after G1 (same function); can run parallel to G2 only if G2 and G3 are one branch |
| 2 | **G4 cube-output-mods** | `cube_make`: apply output mods with the item as target (S1, C5), and on the item's own seed instead of seed 0 for `useitem` / `mod` outputs (S2, U2) | S | `fork-branch:itemgen-cubemods` | **yes** (touches `cube.hpp` only) |
| 4 | **G5b upgrade-remake** | implement G5's finding in `cube_make` (U1, U3) | S | `fork-branch:itemgen-upgrade` | after G5 and G4 |
| 1 to 4 | **G0b itemoracle-twin** | the fork test mode and the 55-cell comparison; reruns after each fix card | M | `fork-branch:itemgen-oracle` | **yes** once G0a says the emulator can make items |
| 5 | **G6 cube-live-check** | the end-to-end check of 3.2 | S | `instance:iN` | after G1..G5b; needs the provenance ruling |

What can start today in parallel: G0a, G5, G1, G4 (four agents; G1 and G4 touch different files). G2 and G3 wait for G1. The UI cube (lootspec) keeps refusing non-deterministic recipes until G1..G5b pass G0b; after that the remaining open item for the UI is the stored seed of design note 8.4.

What I would change in the fork (not done in this card): only what the cards above say. No read-only probe verb is needed for this work: the emulator twin is a fork test mode, not a devctl verb.
