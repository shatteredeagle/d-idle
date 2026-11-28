# D2 tooling landscape (survey, 2026-11-28)

> status: research survey, docs only. Consumer card: d2tools (TASK-1151); the five proposed cards at the end are for the coordinator to turn into tasks.

Target: classic Diablo II LoD 1.14d, offline single player. D2R-only facts are flagged `[D2R]`.

## How to read the tags

- V = read on a primary page or via the GitHub API on 2026-11-28 (URL given). "Last push" is the API `pushed_at` date, V.
- S = search snippet or secondary page only.
- U = from memory or not confirmed. Every U must be checked before a card depends on it.
- Licence column is the SPDX id the GitHub API reports. "-" means GitHub detected none, which is NOT the same as "public domain": treat as all rights reserved until read in the repo (U).

## Constraints used for the verdicts

- Go, standard library only; external tools run in the lab only, never linked (`docs/decisions.md`, ADR 0010 licence).
- No decompiled game code and no game data tables in this repo (`docs/process/gamecode-guard.md`). This also limits how much of a decompilation repo we should read while writing our own notes.
- GPL: d2d is GPL-3.0-or-later; we talk to it over its socket and never copy its code. A GPL tool in the lab is fine; copying its code into the Go tree is not (the repo licence follows d2d, so GPL code is licence-compatible but still stays out by the "own summaries" rule in `docs/decisions.md`).
- Nothing is posted publicly without the owner.

---

## 1. Save-file libraries, editors, legitimacy validators

| Project | Lang | Licence | Last push | 1.14d / D2R | Notes |
|---|---|---|---|---|---|
| nokka/d2s https://github.com/nokka/d2s | Go | MIT | 2022-03-08 | LoD era, version not stated on the page (V: README lists header, attributes, skills, items, merc, golem); 1.13c data in sibling projects | Parser only (read), "character progression, waypoints, NPC intros" not complete per README (V) |
| dschu012/d2s https://github.com/dschu012/d2s | TypeScript | none detected | 2024-08-15 | read AND write; example constants are 1.13c (V); `extendedStash` option (V) | Round-trips; mirrors nokka output. Editor: https://github.com/dschu012/d2s-editor (MIT, 2025-02-03) |
| WalterCouto/D2CE https://github.com/WalterCouto/D2CE | C++ | GPL-3.0 | 2023-12-08 | tested 1.14d and D2R (V, README "Known Issues") | GUI editor; also has a d2s format doc mirror (S, see below). Edits stats/skills/quests/waypoints/items (V) |
| daidodo/diablo_edit https://github.com/daidodo/diablo_edit | C++ | MIT | 2024-09-23 | tested 1.09, 1.10, 1.13, D2R PTR (V) | GUI; no 1.14 claim |
| feored/halbu https://github.com/feored/halbu | Rust | MIT | 2026-03-21 | `[D2R]` | .d2s library; NOTES.md cites format references (S) |
| tormod23/d2rr-toolkit | Python | MIT | 2026-06-11 | `[D2R]` mod "Reimagined" | Lossless round-trip, auto-backup (V description) |
| crabsmadethis/d2r-horadric-tools https://github.com/crabsmadethis/d2r-horadric-tools | Python | MIT | 2026-07-25 | `[D2R]` | "Horadric tools": save editing and character creation, MCP integration (V description) |
| D2R-Reimagined/d2rlint https://github.com/D2R-Reimagined/d2rlint | TypeScript | none detected | 2026-05-24 | `[D2R]`; "partially backwards compatible with legacy" (V README) | NOT a save validator. It lints mod `.txt`/json table files (successor of D2TxtAnalyzer). Do not mistake it for a character validator (V). |
| squeek502/d2info https://github.com/squeek502/d2info | Lua | Unlicense | 2020-12-08 | 1.13c-1.14d memory reader (V) | Reads a running game for XP/min; not a save tool |
| ATMA / GoMule | Java | U | U | 1.x | Stash managers. Only a converter repo found; not examined. UNVERIFIED |

Format docs (V unless noted):
- Yuri Sakhno / Trevin Beattie "Diablo II Save Game File Format", mirrored at https://tristram-archives.github.io/diablo2_infodump/2013/just%20hosting%20these,%20Downloaded%20from%20Internet/documentation/d2s_save_file_format_1.13d.html (S: search result says it covers the 0x60 layout, v1.10+) and the item format at the same path `d2s_save_item_format_1.13d.html`.
- https://github.com/krisives/d2s-format (last push 2024-08-25, no licence detected): notes the 765-byte header, little endian, checksum rule (S).
- No dedicated 1.14 format spec found (S: search for it came back empty). 1.14d keeps the 1.10+ layout (version 96 per the Rust crate notes, S).

### Legitimacy validators: the finding

A web and GitHub search found NO ready-made validator for 1.14d single player saves that checks skill/stat point budgets by level and quest, item level against area, or hacked-item markers (S: search engine answer "did not turn up a dedicated validator"; GitHub searches for `d2s lint`, `hacked items`, `legit` returned nothing relevant, V as a negative result of those queries only; absence is not proof). The closest artefacts:
- fw42/diablo2 https://github.com/fw42/diablo2 (PHP, no licence, 2016): a dupescanner and web ladder for a PvPGN server (V README). Idea source only: duplicate detection by item id/seed.
- D2CE's editor operations (V README) list exactly the hack surface a validator must detect (gem upgrades, potion upgrades, stackable maximums, durability max, sockets).

What a legitimacy checker for our purpose needs, from first principles (U, to be proven against our own tables and live data, not taken from any tool):
1. Stat points: sum of stat points = base per level-up (5 per level) plus quest awards, minus unspent; compare to the header values. U for the exact quest award list; our own `internal/data` has the quest table.
2. Skill points: 1 per level plus Den of Evil, Radament, Izual (U exact list).
3. Item rules: item level versus the area the item could drop in, affix level windows, unique/set combos, sockets. Needs the item tables.
4. Item fingerprint: the 32-bit item id and seed fields; dupes show as repeated ids (S via fw42 idea).

Candidates: top 1 to 3
1. nokka/d2s (Go, MIT): only Go save parser; read-only; we already have `internal/savesafe` and must compare, not adopt. Use as a cross-check oracle on field layout (borrow ideas, MIT permits porting small parts with attribution).
2. dschu012/d2s: read/write oracle in the lab (call as a separate Node tool to diff our parse against it; its output deliberately mirrors nokka).
3. WalterCouto/D2CE spec: GPL, so read the format doc, do not copy code.

Directly usable: format docs as a cross-reference for `internal/savesafe` tests. Inspiration only: validator rules. Integration cost: port-the-idea for a Go legitimacy validator (new code), or lab-only calls to dschu012/d2s for diffs. Risks: dschu012/d2s has no detected licence (call it, do not vendor), 1.13c constants may lag 1.14d (V says 1.13c), no maintainers' guarantees.

---

## 2. Item, drop and treasure-class simulators; MF and affix tools

| Project | Lang | Licence | Last push | Notes |
|---|---|---|---|---|
| pairofdocs/d2-drop-simulator https://github.com/pairofdocs/d2-drop-simulator | Python | AGPL-3.0 | 2021-09-10 | Uses TreasureClassEx.txt, ItemRatio.txt, item type and quality functions (V README); "D2 / D2R" target; web version pairofdocs/d2-dropsim-web (AGPL, 2021-09-26) |
| realmonster/diablo2_drop_calc https://github.com/realmonster/diablo2_drop_calc | Python | MIT | 2022-06-01 | Drop probability calculator, 1.13d treasure classes (V README) |
| PaigeM89/D2DropCalc | F# | GPL-3.0 | 2021-07-18 | Not examined (U) |
| IgorKonovalov/diablo-2-recompilation (d2-recon) https://github.com/IgorKonovalov/diablo-2-recompilation | Python/docs | NOASSERTION | 2026-11-19 | Documentation spec of 1.14d item generation, TC resolution, quality, affixes, uniques/sets, monster spawn, DRLG, RNG, evidence-tagged; no game data and no decompiled source claimed (V README). Closest match to our needs. Licence unclear: check LICENSE before reading deeply |

Probability math in the sims is equivalent to ours only if they model NoDrop scaling by party size, quality ratio cascade and MF diminishing returns; each tool's coverage is U until compared with the d2-recon spec (V that the spec covers them; its correctness U).

Candidates
1. d2-recon `docs/specs/items/*` (TC, quality, affixes): reads as a cross-check for our own drop model docs.
2. realmonster/diablo2_drop_calc (MIT): numeric oracle for TC probabilities from our own extracted tables.
3. pairofdocs/d2-drop-simulator (AGPL): lab-only Monte Carlo cross-check; do not link.

Use directly: none in Go. Inspiration: d2-recon spec structure (language-neutral pseudocode, tagged claims) matches our honesty tags. Cost: write a Go TC oracle test over `internal/data`, compare distributions with the Python tools in the lab. Risks: AGPL (never copy), 1.13d tables versus 1.14d differences are U, d2-recon quality is from a single maintainer; the codex's own AGENTS.md shows it is built for AI assistants (V README), d2-recon's authorship process U.

---

## 3. Game-data extractors and table docs

| Project | Lang | Licence | Last push | Notes |
|---|---|---|---|---|
| StormLib https://github.com/ladislav-zezula/StormLib | C | MIT | 2026-11-18 | The standard MPQ library (V); bindings in many languages |
| Gophercraft/mpq https://github.com/Gophercraft/mpq | Go | GPL-3.0 | 2026-10-13 | Pure Go MPQ decoder, versions 1-4 (V README). GPL: lab use or read-only; our `cmd/d2tables` already extracts, so check what it uses before adding anything |
| andersgong/d2bin2txt, Themperror/Diablo2BinConverter | C/C++ | GPL-3.0 | 2018 / 2020 | .bin to .txt for `patch_d2.mpq` tables (V descriptions). 1.14d stores some tables as .bin (U exactly which) |
| blacha/diablo2 `bintools`, `mpq`, `huffman` https://github.com/blacha/diablo2 | TypeScript | MIT | 2023-03-06 | Binary parsers for .bin files, MPQ reader, huffman for the network stream (V README) |
| Nugwa628/d2-114d-codex https://github.com/Nugwa628/d2-114d-codex | docs + Ghidra output | NOASSERTION | 2026-10-30 | About 260 specs in own words plus raw decompiler output of every Game.exe function (V README). The decompiler output must never be copied into our repo or read into notes verbatim |
| Community docs | | | | Phrozen Keep knowledge base https://d2mods.info/forum/kb/index?c=4 (S, not opened: the forum needs login; the page fetched was a login wall, V). Arreat Summit: no archive page found (S). Fandom/Fextralife not fetched |

Directly usable: StormLib or our own extractor for the data side; table column docs from d2-recon `docs/tables/` (V path named in README). Inspiration: the codex's check-corpus idea (4,100 behaviour checks, V README claim). Integration cost: low, we have extraction; this category is mostly reference. Risks: the codex and redivivus repos carry Blizzard-derived content (names, decompiler output): do not mirror, do not paste.

---

## 4. Map and DRLG tools (nav ground truth)

| Project | Lang | Licence | Last push | Versions | Notes |
|---|---|---|---|---|---|
| jcageman/d2mapapi https://github.com/jcageman/d2mapapi | C# + C++ | none detected | 2026-09-12 | README: requires an installed **1.13c or 1.09d**, version detected from `D2Common.dll`; claims layout (collision, bounds, exits) is identical across versions for the same seed (V) | REST API: map layout per area given seed+difficulty; runs under Wine (Docker example, V) |
| soarqin/d2mapapi_mod https://github.com/soarqin/d2mapapi_mod | C++ | MIT | 2022-05-30 | 1.11, 1.11b, 1.12, 1.13c, 1.13d (V) | Library, image generator (seed, difficulty, map -> PNG), pipe server |
| blacha/diablo2 `map` | TypeScript | MIT | 2023-03-06 | "Map generator for v1.13c" (V) | CLI dumps per-act maps with seed and difficulty; D2R path also exists `[D2R]` |
| RulerOf/d2mapapi-docker | Shell | none | 2021-11-02 | | Docker wrapper (V description) |

Key finding (V): all three map generators drive the original game DLLs. In 1.14d those DLLs are merged into `Game.exe` (U: stated from memory; the map tools list only up to 1.13d, which is consistent), so none supports 1.14d directly. The README claim that layouts are version independent for the same seed (V, d2mapapi) is the bridge: generate on a 1.13c install and compare with 1.14d `drlg-dump`. Whether level seeds and the DRLG are byte identical between 1.13d and 1.14d is UNVERIFIED by us and is exactly what a parity card should prove.

Candidates
1. soarqin/d2mapapi_mod (MIT): CLI to PNG and JSON for a seed; lab-only oracle.
2. jcageman/d2mapapi: REST, widest community use; no licence detected.
3. blacha map package (MIT): same function in Node.

Use directly: as a lab oracle for nav ground truth (area collision for a seed) if a 1.13c install is available (needs game files, same as our existing needs). Cost: a separate tool call with a JSON diff against `drlg-dump`; no Go port. Risks: requires 1.13c files (which our lab may not hold, U), Windows-only native code under Wine, version parity unproven, untrusted binaries: build from source in an isolated box, not downloads.

---

## 5. Bots and automation as inspiration

| Project | Lang | Licence | Last push | Target | Notes |
|---|---|---|---|---|---|
| blizzhackers/kolbot https://github.com/blizzhackers/kolbot | JavaScript | none detected | 2026-11-27 | 1.14d via d2bs | Largest script library. Core files (V directory listing): Attack, Pather, Town, Pickit, Precast, Storage, Cubing, Runewords, Config, Loader, Packet |
| blizzhackers/kolbot-SoloPlay https://github.com/blizzhackers/kolbot-SoloPlay | JavaScript | GPL-3.0 | 2026-11-27 | 1.14d | Leveling/build-driven kolbot layer; closest to our goal manager (V description from the search, internals U) |
| blizzhackers/d2bs https://github.com/blizzhackers/d2bs | C | none detected | 2026-11-28 | 1.14d injected DLL | Original core |
| ResurrectedTrader/d2bsng https://github.com/ResurrectedTrader/d2bsng | C++ | MIT | 2026-11-28 | 1.14d | V8 rewrite on D2MOO structures; README says it was "vibe coded with Claude" (V). Ships `d2bs-sim.exe`: runs d2bs scripts on the real 1.14d game in a console process "faster than real time", plus a leaderboard (V README; details on the docs site Simulator tab were not readable by the fetcher, so mechanism UNVERIFIED) |
| blacha/diablo2 | TypeScript | MIT | 2023-03-06 | packet sniffer + clientless map HUD | Classic network protocol library (V) |
| isid0re/SoloLeveling | JavaScript | GPL-3.0 | 2022-08-08 | 1.14d | Older leveling bot (V metadata) |
| johannes-do/botty | Python | MIT | 2022-07-10, archived | `[D2R]` pixel bot | Pixel-based; archived (V) |
| squeek502/d2info, DiabloRun/DiabloInterface (MIT, 2022-12-08) | Lua / C# | | | memory readers | Offset tables for 1.13c to 1.14d exist inside d2info (V claims support list; the offsets themselves not read) |

Architecture ideas (V for the function lists in kolbot `Town.js`: `doChores`, `needRepair`, `buyPotions`, `fillTome`, `identify`, `shopItems`, `gamble`, `buyKeys`, `cubeRepair`, `stash`, `clearInventory`, `visitTown`; the semantic reading below is U):
- Town chores as one ordered list run on every town visit, each step self-checking its need (compare with our town package; a checklist diff could find missing chores such as key buying or cube repair).
- Separate Pickit (item decision as a rule parser, `NTItemParser`) from Storage (inventory packing) and Attack/ClassAttack (per class). We already keep builds as data; the pickit-as-rules idea is the same.
- Config-driven "Loader" scripts per run (farm routes) and `Precast` before fights.
- d2bsng simulator: running the unchanged bot against the real game binary at accelerated speed is the same idea as our Proving Ground; worth reading its docs for pacing and determinism solutions.

Candidates
1. kolbot core libs: inspiration for town chores, pickit grammar, cubing/runeword recipe handling; no code copy (no licence detected, so default all rights reserved).
2. d2bsng (MIT): simulator idea, 1.14d offset/function layer built on D2MOO structure names.
3. kolbot-SoloPlay (GPL-3.0): build progression tables (what to wear when); read-only for ideas.

Integration cost: ideas only, no code. Risks: botters' code mixes online-play evasion we do not want; no licence on kolbot; offsets are Blizzard-derived knowledge (we already have our own `docs/d2-1.14d-memory.md`).

---

## 6. Decompilation and reimplementation projects

| Project | Lang | Licence | Last push | Notes |
|---|---|---|---|---|
| psi29a/d2decomped (d2d) https://github.com/psi29a/d2decomped | C++ | GPL-3.0-or-later | 2026-11-28 | Reimplementation, 1.14d is ground truth, Linux/Win/macOS, single player complete, dedicated server not started (V README). Our fork base |
| jaenster/redivivus https://github.com/jaenster/redivivus | C++ | MIT | 2026-11-28 | "Game.exe recovered as C++ source that builds"; 82.0 percent of functions byte identical, single player works, includes `.cpp.map` address maps (V README). This is a decompilation, not a clean-room reimplementation |
| Nugwa628/d2-114d-codex | docs+Ghidra | NOASSERTION | 2026-10-30 | See category 3. Includes `tools/trace-recorder` and `cloud-game` (headless game under Wine) (V README) |
| IgorKonovalov/diablo-2-recompilation (d2-recon) | docs | NOASSERTION | 2026-11-19 | Spec-only (V) |
| ThePhrozenKeep/D2MOO https://github.com/ThePhrozenKeep/D2MOO | C++ | MIT | 2026-11-15 | Reimplementation plus patching, "currently based on 1.10f", not 1.14d (V README) |
| bethington/game-exe | C++ | GPL-3.0 | 2025-11-11 | Self-described complete Game.exe reimplementation; README license badge says "Educational" while the API says GPL-3.0 (V, contradiction). Treat as UNVERIFIED quality |
| OpenDiablo2/OpenDiablo2 | Go | GPL-3.0 | 2021-10-21, archived | Go engine; successor AbyssEngine/AbyssEngine (C, MIT, 2024-04-21) (V) |
| mofr/Diablerie (C#, MIT, 2022-12-05), collinsmith/riiablo (Java, Apache-2.0, 2025-01-13) | | | | Unity/libGDX remakes; no rule-accuracy claim (V metadata) |

Deterministic replay or frame stepping: only our d2d fork patch set (lockstep clock, step) and d2bsng's simulator (mechanism UNVERIFIED) are in this class; none of the others advertises replay (S, from the READMEs read).

Candidates
1. d2decomped upstream: keep pulling; compare behaviours with our fork.
2. d2-recon spec: independent specification to cross-check d2d deviations (SKMISS-style cards).
3. redivivus: highest function fidelity (byte matching oracle is a good idea), but is decompiled source.

Rule check for redivivus and the codex: these repos contain decompiled Blizzard code. `docs/process/gamecode-guard.md` forbids that in our repo. Reading them in a browser for our own notes is allowed by the guard text only as long as nothing is pasted; to be safe cards should cite them by file path and write original summaries, same as the d2d rule in `docs/decisions.md`. The owner should decide whether agents may open them at all (open question below).

Integration cost: none to our Go tree. Risks: GPL-3.0 reaches us only through d2d; MIT redivivus licence does not clear the underlying Blizzard code (legal status U, not our call).

---

## 7. Combat, damage, defense calculators; breakpoints

Search found mostly D2R and PD2 (a mod) tools:
- Almar's Guides FCR/FHR frame tables for LoD, e.g. Amazon FCR 0%:19, 7%:18, 14%:17 (S from the search snippet, https://www.almarsguides.com/Computer/Games/Diablo2/Misc/GameMechanics/Breakpoints/FasterCastRate/index.cfm; not opened).
- Maxroll breakpoints/animations https://maxroll.gg/d2/resources/breakpoints-animations `[D2R]` (S, Maxroll fetched via the worker-host browser was not attempted in this run).
- IAS has no simple table (S).
- ChthonVII/d2r_24ptr2_wereform_calculator, dongaroo IAS simulators: `[D2R]` 2.4+ (V metadata).
- Doudline/pd2-damage-calculator: Project Diablo 2 mod (V metadata); wrong ruleset.
- No maintained classic 1.14d damage oracle was found (S, negative).

Better oracle: the game itself via d2d and the formulas written in the d2-recon spec (`docs/specs/simulation/*`, per its status table, V) rather than a web calculator. FCR/FHR/IAS values are computable from the animation frame tables in our extracted data; a calculator is only a cross-check.

Use directly: none. Inspiration: Almar tables as spot checks for our frame-time code. Cost: a table test with ten data points (needs a V fetch of the table first). Risks: D2R rebalanced some breakpoints; do not mix.

---

## 8. Modding frameworks and hook layers

| Project | Lang | Licence | Last push | Notes |
|---|---|---|---|---|
| ThePhrozenKeep/D2MOO + Lectem/D2.Detours https://github.com/Lectem/D2.Detours | C++ | MIT / MIT | 2026-11-15 / 2026-02-08 | Detour-based patching of D2 DLLs; patches target 1.10f (V README). Not 1.14d, where code lives in Game.exe |
| ChaosMarc/PlugY https://github.com/ChaosMarc/PlugY | C++ | GPL-3.0 | 2022-07-14 | Stash/quest/etc. plugin; works on 1.14d in practice (S: d2info and d2bsng docs mention PlugY stash handling `docs/plugy_stash.md`, V file name in d2bsng) |
| bolrog/d2dx | C++ | GPL-3.0 | 2023-04-07 | Renderer wrapper for 1.14d |
| d2bsng | C++ | MIT | 2026-11-28 | DLL injection layer with typed host hooks, V8 scripting; its design docs (`host_hooks.md`, `game_thread_safety.md`, `lod_timing.md`, `belt_pickup_race.md`, V file names) address exactly thin-hook problems |
| olegbl/d2rmm | TypeScript | MIT | 2026-10-30 | `[D2R]` mod manager |
| D2SE, TVIS | | | | Not fetched; UNVERIFIED |

Directly usable: none for the d2d fork (it is a different codebase). Inspiration: d2bsng's documented game-thread-safety rules and hook list for what a thin hook layer must cover. Cost: reading its docs only. Risks: injection tools are INSTRUMENTATION under AGENTS.md and need the owner's go per hook set.

---

## 9. Test and CI aids

Found (V as listed):
- d2bsng simulator and leaderboard (see 5): the one existing public "bot test lab" for 1.14d; shows scenario submission by runs.
- Nugwa628 codex: `traces/checks/` about 4,100 behaviour checks "expected outcomes of scripted scenarios on the real game" and `tools/trace-recorder` (V README). Format of a check file: UNVERIFIED; it would be the reusable corpus if licence and content permit (data-free claim by the author).
- Save corpora: none found as a public set. Parsers' test fixtures (nokka/d2s `testdata`?) are U.
- Replay formats and desync detectors: none found for D2 (negative search, S).
- squeek502/d2info CI (V badge): memory reader tested in CI only on build.

Use: nothing to adopt; borrow the idea of a recorded-expectation corpus (check file = scenario + expected outcome) for Proving Ground. Risk: codex content is Blizzard-derived behaviour descriptions, licence NOASSERTION.

---

## Ranked table: adopt / borrow ideas / skip

| Rank | Tool | Verdict | Why |
|---|---|---|---|
| 1 | IgorKonovalov d2-recon specs | Borrow ideas (read, cross-check, never copy) | Same questions we ask (TC, affix, DRLG, simulation), evidence-tagged; licence NOASSERTION |
| 2 | soarqin/d2mapapi_mod / jcageman d2mapapi | Adopt in lab only (oracle), if 1.13c files exist | Only existing map ground truth; 1.14d unsupported |
| 3 | nokka/d2s and dschu012/d2s | Adopt in lab as cross-check parsers | Save layout oracle; MIT / unlicensed |
| 4 | d2bsng simulator and docs | Borrow ideas | Closest prior art to Proving Ground; mechanism unread |
| 5 | kolbot libs | Borrow ideas | Town chores, pickit grammar; no licence |
| 6 | realmonster drop calc / pairofdocs sim | Adopt in lab (numeric cross-check) | TC probability oracle; AGPL for one |
| 7 | StormLib | Skip (we have `cmd/d2tables`) | Already covered |
| 8 | D2CE spec and krisives d2s-format | Borrow ideas | Format reference; GPL for D2CE code |
| 9 | redivivus, codex, bethington game-exe | Skip as a source for notes unless the owner decides otherwise | Decompiled game code; gamecode-guard |
| 10 | Almar tables and D2R calculators | Skip (spot checks only) | D2R drift, no classic oracle |
| 11 | D2MOO/Detours, PlugY, d2dx | Skip | Not 1.14d, or not needed |
| 12 | OpenDiablo2, Diablerie, riiablo | Skip | Rule accuracy not claimed |

## Five proposed cards

1. `maporacle`: build the 1.13c d2mapapi_mod (MIT) in the lab sandbox, dump N seeds x difficulties for 12 areas, and diff against `drlg-dump` of 1.14d. Question: are layouts seed-identical across 1.13d and 1.14d. Needs a 1.13c install (owner to confirm we have one). Lab-only; output hashes, no map tables committed.
2. `savexcheck`: add a lab-only differential that parses the same hero saves with `internal/savesafe` and `dschu012/d2s` (and `nokka/d2s` via `go run` in the lab) and diffs fields; report disagreements. No dependency in `go.mod`.
3. `legitrules`: design doc and a Go validator in `internal/savesafe` for stat/skill point budgets and item-level windows, built from our own tables; first confirm the quest point awards live. Include a hacked-item fingerprint list from the D2CE edit surface.
4. `tcoracle`: Go test that computes treasure-class drop probabilities from `internal/data` and compares them with `realmonster/diablo2_drop_calc` output for ten classes, plus a Monte Carlo check; extends the cross-check to 1.14d differences found.
5. `simprior`: read d2bsng's docs site Simulator tab with a headless browser and write a half-page comparison with Proving Ground (determinism, pacing, leaderboard idea), plus a kolbot `Town.js` chore checklist diff against our town package.

## Unknowns I could not verify (UNVERIFIED)

- Exact last-commit dates of repos other than the API `pushed_at` values given; releases and tags not checked.
- Whether 1.14d merged the DLLs into `Game.exe` so that map tools cannot load them (memory; consistent with the tools' version lists).
- Whether DRLG output is byte-identical between 1.13d and 1.14d for the same seed (d2mapapi README asserts layouts match across 1.09/1.13c only).
- Licences of kolbot, d2bs, jcageman/d2mapapi, dschu012/d2s, krisives/d2s-format, d2-recon and the codex: no SPDX detected or NOASSERTION; actual LICENSE texts not read.
- The d2bsng Simulator mechanism (the docs page did not render for the fetcher).
- Whether the Phrozen Keep knowledge base documents the 1.14d save and table formats (login wall on the forum; KB index not opened).
- ATMA, GoMule, D2SE, TVIS, MapAssist, Maxroll breakpoint pages: not opened.
- Any quality check on d2-recon or the codex specs against our live-verified facts.
- A public legitimacy validator for 1.14d: not found, but a niche forum tool could exist outside GitHub search.
- The quest point awards and exact stat/skill budgets used in the validator sketch (from memory).
- Whether agents may read decompiled-source repositories at all (owner decision).
