# GLOSSARY proposals from the 2026-12-10 decomposition and release docs (2026-12-10)

> status: proposal only. Agents may not edit `GLOSSARY.md` (AGENTS.md); the owner or a grill session applies what it accepts. Card glossprop. Tags: V = definition read in the cited doc on origin/main or the agent/decomp6x branches, S = inferred from several uses, U = unverified. `docs/research/proposed-glossary-terms.md` is an older proposal list; none of the terms below are in it or in `GLOSSARY.md` (grep, 2026-12-10).

Entries are written in GLOSSARY.md's style (term, one or two plain sentences, defining doc).

## A. Decomposition vocabulary (decomp56 to 66)

**El side part (El1..El3 slot)**:
The elemental extra damage a monster row carries in MonStats columns `El1..El3` (type, percent chance, min, max, duration, per mode A1/A2/S1..). It is applied by the mode overlay when the monster enters that mode, not by the Skills.txt row of the attack. `docs/research/decomp56-melee-el-side-parts-2026-12-10.md` (V).
_Not to be confused with_: the skill's own `EType`/`EMin` damage.

**mode overlay**:
Game.exe's per-mode stat rewrite (`FUN_005a4f50`): entering A1/A2/S1.. writes that mode's attack rating, damage and El side stats onto the unit and leaving it restores the spawn values. It does not stack. decomp56, decomp61 (V). (Used in decomp60 to 65 without an entry.)

**real entry (mode entry)**:
The function game.exe actually calls to change a monster's mode (`FUN_005a7c20`, reached from the think `FUN_005dead0` or the melee path), which leaves the old mode, rates and starts the new one, and then runs the overlay. "From the real entry" means a differential ran that path rather than calling the overlay or the skill function directly. decomp60 section 1, decomp61 Q2..Q4 (V). Written "real entry" in decomp56/60/61/65.

**start function / do function (srvstfunc / srvdofunc)**:
The two Skills.txt columns that pick game.exe's server routines for a skill: the start function runs on frame 0 of the swing (to-hit roll, overlay, record built and queued), the do function runs on the event frame (the effect lands). Index into the tables at `0x732140` (start) and its do twin; example: Fire Hit `srvstfunc` 42. decomp61 section 2 (V); decomp60 Radament Resurrect2 `srvdofunc` 97 (V). Older docs (`sk-missile-trace.md`, `skamazon-trace.md`, `sk-passives-trace.md`) use the column names without defining them.

**hcIdx (hardcoded class index)**:
The class id in MonStats.txt `hcIdx` (Summoner 250), used by game.exe to spawn a unit (`FUN_00555230`). Not the row number of SuperUniques.txt. decomp60 Q1, decomp56 harness (V).

**SuperUniques index (hcIdx of a super unique)**:
The row number in SuperUniques.txt (Fangskin is 12), which names a super unique's monster and its fixed room; separate from the MonStats `hcIdx` of its base class. decomp65 flagged this as missing; the exact decomp65 text is on branch agent/decomp65 (S: only the flag was read, not its context). U for the "separate from MonStats hcIdx" wording until decomp65 is merged.

**monster flags +0x16 (monster data flags)**:
A flag byte in the unit's monster data: 2 super unique, 4 champion, 8 unique, 0x10 minion. Game.exe filters on it (Radament's search excludes `8` outside Normal). decomp63 section 9 and D1 (V). Not the unit flag at `+0xc4`, and not the stat `0x16` (max damage; decomp61 reads stat 0x13/2/0x15/0x16). Watch the clash: "0x16" means a struct offset in decomp63 and a stat id in decomp61.

**think / ctx**:
The think is a MonAI function run every game frame for an AI type (`FUN_005dead0` is the shared caller, `FUN_005f2b10` the GreaterMummy think). `ctx` is the context block its unit search passes to the per-candidate callback. decomp63 (V; flagged there).

## B. Release, gate and soak vocabulary (12-10 docs)

**GATE line**:
A line at column 0 of an evidence file, `GATE Gn: MET|PARTIAL|MISSING (reason)`, that `tools/didle-gate-check.sh` reads to mark release gate G1..G8 from `release/gates.json`. The writer adds it only when the facts are true in that file. `docs/process/didle-promote-rc-to-stable.md`, `docs/probes/windows-smoke-0.1.6-2026-12-10.md` (V). Not the unrelated KITGATE/BOSSGATE/PALBRGATE gates of earlier docs.

**stand-in run / player stand-in (stand-in soak)**:
A soak with `DIDLE_DEV=1` and scripted taps (one every 1200 s) that plays the owner's choices for the hero, to judge progression; the shipped-config soak has no stand-in and passes by parking. ADR 0037, `docs/contracts/soak-gates.md` line 200 (V). Different meaning elsewhere: `d2d-lan-oracle.md` (the `ijl11.dll` whisper stand-in) and `d2d-fidelity.md` (d2d as a stand-in for Game.exe).

**parks cleanly / Parked: waiting for you**:
The pass condition of the shipped-config soak: the hero reaches the first player-owned wall (a quest Start, gear choice, etc. under ADR 0036), shows the status `Parked: waiting for you`, and stays up with no crash, memory growth, disk growth or death. ADR 0037, soak-gates.md (V). `lab-night-plan-2026-11-27.md` uses "parks cleanly" for a board state machine after a bot restart (older sense, same idea: stops at a wait, not a fault).

**first kill (autoStart policy `firstKill`)**:
The one automatic quest Start the owner allows: the Act 3 to 4 hop (`act3_done`) after the character's first Mephisto kill, never while farming him. `docs/decisions.md` (2026-12-10), `docs/automation-unlocks.md`, ADR 0036 item 2 (V).

**tray helper**:
The `didle tray run` process that stays alive after d.idle stops by design (`Persistent: true`, `cmd/didlebundle/tray_model.go`) so Start can be used; soak "clean stop" checks ignore it, all other leftovers (d2d, bot, launcher, viewer) still fail. `docs/probes/windows-smoke-0.1.6-2026-12-10.md` (V).

**recert (recertification)**:
Re-running a closed gate's drill on the shipped engine and config with fresh heroes, zero setup writes and new seeds (`*-recert` scenario rows, own file under `data/seeds/heldout.d/`), expecting label Earned. Example: andyrecert (Andariel G1, 20 control rows). `docs/probes/andyrecert-runbook.md`, `docs/official-rows.md` (V).

**held branch**:
A branch with finished work the owner has not yet released, whose changes are listed in the 0.1.8 plan as "(if released)" items; releasing or not changes the ship hash. `docs/process/didle-0.1.8-plan.md`, `docs/releases/0.1.8-draft.md` (V).

**rc / stable channel**:
The `channel` field of the signed `MANIFEST.json` (`release/release.json`). Installs default to stable and refuse an rc manifest, so an rc release is invisible to them; promotion means a NEW version with channel stable and a higher `seq`, not re-tagging. `docs/process/didle-promote-rc-to-stable.md`, `docs/design/update-path-2026-12-08.md` (V). GLOSSARY.md mentions "rc" and "stable" in passing only.

**config hash vs ship digest (shipped-closure digest)**:
The config hash is the short hash of the `effcfg` JSON (engine pins, knobs and their layers, env), covering 96 of 247 embedded data files and no Go. The shipped-closure digest (TASK-32632, Proposed, report-only) is a separate hash of everything the shipped path reads, added beside it; the config hash stays unchanged. `docs/process/effective-config.md`, `docs/research/config-scope-2026-12-10.md` (V). "Ship hash" in the 0.1.8 plan is a third wording: the bot commit hash in `release/gates.json` (S).

## C. Where two docs use a term differently

| Term | Sense 1 | Sense 2 | Suggestion |
|---|---|---|---|
| stand-in | decomp/soak: scripted player (ADR 0037) | `d2d-lan-oracle.md`, `d2d-fidelity.md`, `leakhunt.md`: a substitute DLL, backend or process | Define "stand-in soak" only; keep the others as plain English |
| parks cleanly | soak: hero waits at a player-owned wall | lab-night-plan: board state machine rests after restart | one entry, note both |
| 0x16 | decomp63: monster-data flag offset | decomp61: stat id (max damage) | always write "flags +0x16" vs "stat 0x16" |
| hcIdx | MonStats class id (decomp56, 60) | SuperUniques row (decomp65 wording, U) | two entries as above |
| ship hash / config hash / digest | effcfg hash | bot commit in gates.json | one entry above |
| real entry | game.exe mode entry (decomp56/60/61) | decomp65 reuses it for its own scripts (U, not read in full) | keep |

## Not checked
decomp64 and decomp66 were not read for flags (only grepped, no "glossary" line found); decomp65 was read only through grep.
