# drill.act5.baal-restart: can setup set the progression byte? (2026-12-10)

Docs only. Tags: V read in this tree (agent/drillrows 4b28465e8 and main), S secondary doc claim, U unverified. No game was run.

## Question
Row `drill.act5.baal-restart` (tools/provingground/scenarios/questdrill.json, id at line 7345) needs the d2s header progression byte (0x25, >= 5) set before the restart so the character-select difficulty box shows (held fix agent/w-baalrestart 769efe3be).

## Findings
1. V: the row's setup is scenario verbs only. `internal/scenario/setup.go:111-132` turns `pre.difficulty` into `debug difficulty N` and `pre.quests` into `debug quest set R 0xWORD`. These are fork verbs that write live game memory, not the save file. No scenario verb touches header 0x25 or 0xA8+d.
2. V: the byte is writable, but only by the offline save editor. `internal/cheat/d2s/d2s.go:28` (`offProgression = 0x25`), `SetProgression`, `SetActive` (edit.go:43, writes 0xA8+d = 0x80|act, clears bit 7 on the others). Exposed as `d2cheat unlock-difficulty FILE nightmare|hell` (cmd/d2cheat/main.go:43, 386; save_progress.go:179-205: raises the byte to 5*d), `d2cheat act FILE D/A`, and params `progression=N`, `difficulty=D act=A` of KindSaveEdit (save.go:231-245). All log through internal/cheat with a reason and a ledger line.
3. V: the faithful fixture sets both bytes by hand (cmd/d2bot/automation_baal_synth_test.go:34, `h[0xA8] = 0x80`, word 40 = 0x8001, progression 5*(d+1) per the row's provenance), no game.
4. S (docs/cheats.md:182) / U: a completed word 40 made the game itself rewrite progression to 5, but that was observed after a save-file edit and reload; whether a memory-written word 40 (`debug quest set 40`) makes the game write byte 0x25 on exit is U. The row relies on exactly that, so as written it may never show the box.
5. S (docs/cheats.md:182): with progression 5 the dialog offered Normal/Nightmare; with progression 0 there was no dialog. Only the `progression`+`unlock` path is documented live.

## Answer: the setup cannot set the byte
No existing setup verb writes 0x25 or 0xA8+d. The row is red as a fixture fault unless one of the two routes below is added.

## Route A (cleaner, no memory write): edit the save offline before launch
Between the hero's creation and the restart, run through the existing logged save editor, with the game at the main menu (docs/cheats.md:149, a 25 s cycle):
`d2cheat --reason "baal-restart drill SETUP" unlock-difficulty <Hero> nightmare` (byte 5) and `d2cheat ... quest <Hero> eve_of_destruction done` (word 40 = 0x8001, drops the `debug quest set 40` verb). Needs a scenario field the runner applies pre-launch, for example `pre.save_edit: [{"unlock": 1}]` (new `Pre` field in internal/scenario/scenario.go near FromSave at line 119-120, handled in BuildSetup as a pre-launch step, not a `debug` verb; tag `save-edit`, folded into the `cheated` list at setup.go:356). Hash-neutral: test tooling only, golden setup rows change for this one row. Owner paths are outside the drillrows card (internal/scenario, cmd/d2scenario): a new card.

## Route B (memory verb): U
Add a fork verb `debug progression N` writing the header field. Needs the fork and a push the same day, and the byte lives in the save writer, not obviously in memory (U where the game computes it). Not recommended.

## What the drill honestly proves
CHEATED/IMPOSSIBLE (save edited, word 40 hand-set, level 60): mechanics only. It proves the start path of d2dinput.LoadSaved: the box appears at character select and is answered (pick key, hero reaches ingame in Nightmare). It does not prove a Baal kill, drops, or anything about game behaviour; keep it out of gates and baselines. Log the hero in docs/probes/test-characters.md as CHEATED.

## Open
- Does the game rewrite 0x25 on exit when word 40 was set in memory (finding 4)? One live probe would settle it and might make Route A unnecessary.
- Box name and keys remain U until the first run.
