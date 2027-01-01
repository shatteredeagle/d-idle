# Quest verbs and quest text in the UI (2026-12-07)

> status: point-in-time (banner added 2027-01-02, dated-name triage): a dated record, not kept up to date; today's rules are in docs/decisions.md.

> status: design (card TASK-7314) plus the fork verb, built and tested on private fork branch `didle/quest-verbs` (commit b5e2e924c, private remote). The bot adapter and the UI are not built; section 6 lists their cards.

Owner decisions (2026-12-07, chat):

1. Replace the click-based NPC quest dialogue (accept, hand-in, reward claim) with a d2d control verb.
2. Move almost all quest text out of the game and into our UI. In the game it adds friction: the player has to be there to see it, the dialogue box makes it small, and it matters little.

Tags: **V read** (read in the fork source or our code, file named), **V run** (seen in a run of the fork test, `tests/quest_verbs_d2d.py`, headless d2d on the worker host, two classes), **I** (inferred), **U** (unknown).

## 1. How it works today

The bot side:

- `internal/quest/dialog.go` holds the NPC menus as data (rows by label, bottom-anchored). Only Akara's rows are live-verified; the rest are U. `internal/talk/talk.go` (`townDialog`) opens the NPC by a click (`Town.OpenForTest`), waits out the greeting, and clicks lines (`Town.PickLine`, then a fixed 700 ms sleep). Akara's reward claim retries with the other line count, because a click one line off opens the shop. (V read)
- Charsi's imbue: `talk.Adapter` runs a plain talk first (the malus hand-in), then `Town.Imbue` (`internal/town/imbue.go`): `PickImbue` ranks the candidates, then a menu click and the item panel clicks. (V read)
- The quest board's hand-in tap (`questboard.Desk.HandIn`, `Exec.HandIn`, `internal/bot/questboard.go`) queues the dialogue on the runner loop and waits for it. (V read)

The engine side (d2d fork, base `didle/rebase-20261205-fix`):

- **E1.** The talk is C->S 0x13 Interact. On arrival the World sends the NPC's quest lines (`ev::OpenUI` talk, `World::quest_talk`: one `QuestMsg{string, greet}` per quest message). (V read: `components/game/world/tick.cpp`, `quests/shared.cpp`)
- **E2.** A greeting is heard as the talk opens. `ClientSession::take_npc_quest` starts its speech and sends C->S 0x31 QuestMessage `{npc, string}` at once. The Den of Evil's start and its reward are both greetings of Akara, so the click path's "plain talk" is the whole step. (V read `session/net.cpp`; V run: the Den given and rewarded by talk and close alone, Amazon and Sorceress)
- **E3.** A Talk topic is sent when the player picks it from the Talk submenu: 0x31 with the line's string, the same message as E2 (`session/update.cpp`, the `kQuest` branch). (V read; V run: Cain's Sisters to the Slaughter given by `quest hear`)
- **E4.** The World's 0x31 handler (`components/game/world/commands.cpp`) takes the string only if the NPC offers it now (`quest_talk(hc_idx)`), then calls `act1_said` to `act5_said`. It does not check that the hero is talking to that NPC or stands near it. Whether game.exe's handler checks that is U. (V read)
- **E5.** The talk closes when no menu, speech, item panel or store is open. The client sends 0x2f with -1 (`session/walk.cpp`) and the World runs each quest's talk-closed hook (`act<n>_talk_closed`). Some quest steps count only at that point: the fork's own quest test says "a quest given counts as it closes". (V read)
- **E6.** One greeting plays per talk. An NPC with several pending talks takes a talk each (`quests_d2d.py` `talk_until`). (V read)
- **E7.** Item services: 0x19 ToCursor, then 0x38 kind Imbue `{npc, item}`. The World checks that the held item is that item, then the quest bit and the item rule (`rules::imbuable` for Charsi, `socketable` for Larzuk, `nameable` for Anya), answers S->C 0x58 (6 done, 7 refused), and puts the item back in the pack. (V read; V run for Charsi)
- **E8.** Text: a quest message is a string-table id. `game::string_id` reads `string.tbl`, `patchstring.tbl` or `expansionstring.tbl` from the player's own MPQs, chosen by id range. A Talk line's title is `rules::quest_name(string)`. (V read; V run: `quest text` returned text for the greeting and its title)
- **E9.** Raw verbs already exist: `cmd said <npc> <string>` and `cmd imbue <npc> [item]` send the bare message with no checks. (V read: `devctl/verbs.hpp`)

There are no separate "hand-in" or "claim reward" messages. Accepting, handing in and claiming are all the same act, being heard (E2/E3), and the World decides from the quest state what that act means. The verb surface follows the engine's shape.

## 2. (a) The verb surface (built: `apps/d2d/devctl/quest_verbs.hpp`)

Rule (the fork's input-verb rule, `docs/control_channel.md` of the fork; ADR 0021 / Q13 here): an action verb sends only the client's own messages, applied by the handler a click reaches. Every refusal is checked before anything is sent, using the same condition the client UI would apply. Single player only.

| verb | sends | reply (one JSON line, then `ok`) | refusals (`err <code> <why>`, nothing sent) |
|---|---|---|---|
| `quest talk <npc>` | 0x13 Interact (walk up, talk) | `quest.talk`: npc, hc_idx, name, dist | `npc`, `nomenu`, `busy` (another NPC's talk open), `joined`, `dead`, `game` |
| `quest status` | nothing (read) | `quest.status`: talk, hc_idx, phase (none, speech, menu, panel, store), speech, service, lines `[{string, greet, title}]` | none |
| `quest hear <string>` | 0x31 QuestMessage; the talk closes (0x2f -1 next frame) | `quest.hear`: npc, string, title | `closed`, `panel`, `line` (the NPC does not offer it now), `greet` (already heard as the talk opened) |
| `quest close` | the talk shut as Escape shuts it (0x2f -1, talk-closed hooks) | `quest.close`: npc (-1 when none was open) | `panel` |
| `quest service <item>` | 0x19 ToCursor, 0x38 Imbue | `quest.service`: npc, hc_idx, item, code | `closed`, `service` (the menu offers none now), `cursor`, `item` (not in the backpack), `refused` (the rule says no) |
| `quest text <id>...` | nothing (read) | `quest.text`: strings `[{id, text}]` from the player's tables | `id` |

`caps` lists `input.quest-talk`. The bot uses the verbs only when that name is there, the same pattern as the other input verbs.

How the brief's names map onto this:

- `quest.talk npc` is `quest talk`, followed by `quest close`.
- `quest.handin quest` is `quest talk` (the greeting does it). When the NPC instead offers a Talk topic for the step, `quest hear <string>` does it.
- `quest.reward claim [choice]` is `quest talk` for rewards with no choice (Den skill point, Kashya's rogue, Akara's ring), and `quest service <item>` for the item choices.

The quest is named by the string the World offers, never by a quest id from us. The World refuses anything not on offer (E4), so a wrong guess does nothing.

**Category (docs/cheats.md, ADR 0014).** Ordinary input, not a cheat:

- no memory write, no quest bit set, no ledger entry
- allowed in measured runs, no flag
- product-safe: a real client sends the same bytes, and the precondition checks mean the verb never sends what the menu would not have offered

The raw `cmd said` (E9) skips those checks. It can send a string the menu never showed (the World still refuses it unless the NPC offers that string). It should move behind `--lab-verbs` (section 5, R6).

**V run** (fork test, both classes):

- the Den of Evil is given (bits `0x4`) and rewarded (bit 0, skill points +1) through `quest talk` and `quest close` alone
- Charsi imbues a pack hand axe through `quest service` (quest 3 bit 0, the World's log line names the axe, the item is back in the pack, the hand is empty)
- Cain gives quest 6 through `quest hear` on his topic, and no speech box is drawn for it
- every refusal answers `err` with nothing sent

The SETUP for the Charsi and Cain steps uses lab verbs (`debug quest bit 3 1 on`, `debug quest 2..5`). The setup is lab-only; the verbs themselves need no flag. The existing `input_verbs_d2d.py` still passes.

Not done: a differential against the click path in the same run. The quest bits the test checks are the same ones `quests_d2d.py` checks through clicks, but no single run compares the two paths.

## 3. (b) What the game window shows

- **The walk.** The hero walks up to the NPC, and the NPC turns and stands, as with a click: it is the same 0x13 message.
- **A greeting.** The engine opens the speech box (E2). The bot sends `quest close` as soon as `quest status` shows the talk open, so the box is up for a few frames. The greeting's voice: U whether it starts and is cut off, or never starts. A later client knob (card Q7) could skip drawing the greeting box altogether. That changes only drawing, not the messages.
- **A topic.** `quest hear` draws no speech box (V run: `speech=0` after it).
- **A service.** The menu shuts and no item panel opens. The item leaves the pack for a moment and comes back changed (V run).
- **What the player still sees:** the walk, the NPC, the quest log button's flash (`UI flag 0x11` on the game.exe side; d2d's equivalent is U), and the reward itself (skill point, merc, ring, the changed item).

## 4. (c) The UI side

**Where the text appears**

- **Journey page.** Finished quests and the current quest only, by name (owner decision 3 of `docs/design/ui-inspiration-decisions-2026-12-06.md`). Unreached quests stay empty boxes with a count. Each named quest can expand to its log text (the quest log's line for its state) and the last speech heard from it.
- **Feed line.** One short line from our own words ("Akara paid the Den of Evil: a skill point"), with a "read what Akara said" expander that shows the speech text.
- **Return screen** ("while you were away"). Quest events since the last visit, each with the same expander.
- The in-game box stays at the few frames of section 3.

**Where the text comes from at run time**

- Ids come from the verbs: `quest status` lines give the speech `string` and the line's `title`. A later read verb, `quest journal` (card Q2), gives each quest's name id and its current log-line id. The fork has the quest log's tables (`rules::quest_log`); which string ids it uses per state is U until that card reads them.
- Text comes from `quest text <id>...`, read from the player's own MPQs by the d2d process on their machine (E8).
- The bot keeps it in memory, optionally with a cache file in the hero's state directory on the player's machine.

**Licence and public-split rule.** Game text never enters the repo, test fixtures, logs we commit, telemetry, the public site or the stream overlay:

- tests assert only that the text is non-empty, and print ids, never text
- the UI fetches text from the local bot only
- `cmd/leakcheck` cannot recognise game text, so review enforces this. Card Q5 adds a test that the public payloads (`dashboard-pub`) carry no `text` field from this source.

**Choices as UI choices, not in-game clicks**

| Reward | Choice | UI |
|---|---|---|
| Charsi's imbue (Tools of the Trade), Larzuk's sockets (Siege), Anya's name (Betrayal) | yes, an item | The quest board's hand-in card lists the candidates `PickImbue` ranks (best first, with the reason), plus a default "let the hero pick". The tap calls `quest service <item>`. Auto mode uses `PickImbue`'s first. |
| Akara's reset (the Den's respec token) | yes, use now or keep | Stays the existing respec flow (`docs/respec-driver.md`). Not a quest verb. |
| Den skill point, Akara's ring, Kashya's rogue | none in d2d (Kashya: `World::kashya_merc` hires at once, V read) | Feed line only. |
| Qual-Kehk's free mercs (Rescue on Mount Arreat) | yes, a merc from the hire list | U. The hire list's rows are not menu lines; `Hire` stays a click (fork docs). Needs its own card (Q8). |
| Book or scroll rewards (Radament, Lam Esen, Malah) | none (an item given or dropped) | Feed line. |

## 5. (d) Migration from the click path

1. **Fork (done).** Branch `didle/quest-verbs`, to go into the next lab image rebase.
2. **Bot adapter (card Q3).** `internal/d2dctl/quest_verbs.go`: typed `QuestTalk`, `QuestStatus`, `QuestHear`, `QuestClose`, `QuestService`, `QuestText`, with refusal errors (`errors.Is`) and fake-backed tests. `talk.Adapter` gets a verb path:
   - It is used when `caps` lists `input.quest-talk` and the knob `quest.talk_verb` is 1. The knob defaults to 1; `ship: on`, because the click path stays as the fallback and the fast-lane list names no input change as risky (to confirm in the card).
   - The click path stays for the game.exe backend (no verbs there) and as the fallback when a verb refuses with `closed` or `busy` after one retry.
   - Row data in `internal/quest/dialog.go` stays in use by the click path only.
3. **Hand-in (card Q4).** `Exec.HandIn` and the auto runner go through the adapter. Charsi, Larzuk and Anya go through `quest service` with the choice from section 4.
4. **Tests on two classes.**
   - The fork test already runs the Amazon and the Sorceress.
   - The adapter's tests run the default Sorceress and the Paladin against the fake (the build-flexibility rule).
   - A live d2d drill on two hidden instances, two classes, with writes disabled after the start: Den given, Den rewarded, Charsi's imbue. It counts toward nothing until `writes after start: 0`.
5. **Proof window.** The click path is kept behind the knob until N canary runs (the card sets N, suggested 20 hand-ins across both classes) show no hand-in that needed the fallback. Then card Q6 removes the d2d click branch. The row data stays for the game.exe backend.

## 6. (e) Risks and unknowns

- **R1.** E4: d2d's 0x31 handler has no talk or distance check. The verb adds the client's checks, so it is no looser than a click. Whether game.exe's handler is stricter is U. It does not matter for d2d play, but a parity question for the fidelity work should note it.
- **R2.** The greeting box shows for a few frames, and the voice behaviour is U (section 3). Card Q7 removes it if the owner wants it gone.
- **R3.** Talk-closed timing. The verb closes in the next frame, where a player closes after reading. Quests that count at the close (E5) get the same hooks, only sooner, and any quest timer that starts there starts sooner. That is the same as a player who skips the speech (a click skips it, the client's speech code in `session/update.cpp`), so it is not a deviation. I.
- **R4.** Several pending talks at one NPC need one talk each (E6). The adapter loops `quest talk` and `quest close` until `quest status` shows no new greeting, capped at 4 like the fork test.
- **R5.** Walking NPCs (Charsi, Warriv): `quest talk` follows them (the World's interact follows, V read). The status poll waits for the talk to open, with a timeout.
- **R6.** `cmd said` and `cmd imbue` stay ungated raw messages (E9). Proposed: put them behind `--lab-verbs` in the fork, in a separate card, after checking that no bot path uses them.
- **R7.** Text encoding: strings can carry colour codes and line breaks. The verb returns UTF-8 with `\n` escaped. The UI must strip colour codes (the `ÿc` sequence) before showing text.
- **R8.** Ids of 10000 and above need the patched tables (`patchstring.tbl`). Without the 1.14d patch the text is empty (the verb answers `""`, not an error).
- **R9.** Joined (LAN) games: refused with `joined`. The host's world owns quests there.
- **R10.** The game.exe (Wine) backend has no verbs. The click path is permanent there. The UI text for that backend would need a separate reader of the player's tables, out of scope here.

## 7. (f) Card breakdown (order and size)

| # | Card | Where | Size | Depends on |
|---|---|---|---|---|
| Q1 | Fork verb `quest talk/status/hear/close/service/text` and its test | fork `didle/quest-verbs` | S, **done** (this card) | none |
| Q3 | Bot adapter `internal/d2dctl/quest_verbs.go` and the verb path in `internal/talk`, with knob `quest.talk_verb` and the click fallback; tests on two builds | bot | M | Q1 in the lab image |
| Q4 | Quest board hand-in and auto runner through the adapter; `quest service` with the item choice | bot (`internal/questboard`, `internal/bot/questboard.go`) | M | Q3 |
| Q2 | Fork read verb `quest journal`: per quest of the active difficulty, its name id, state and current log-line id | fork | S to M | none |
| Q5 | UI: Journey text (finished and current quests only), feed line expander, return screen; `/api/quests/text` proxy from the local bot; a test that public payloads carry no game text | bot (`internal/watch`, panels quest-board / quest-list) | M | Q2, Q3 |
| Q7 | Optional fork knob: skip drawing the greeting box for a verb talk | fork | S | Q1 |
| Q8 | Qual-Kehk's free merc as a UI choice (the hire list without a click) | fork and bot | M | Q3 |
| Q6 | Retire the d2d click branch of the dialogue after the proof window | bot | S | Q3, Q4 and N canary runs |

Order: Q1, Q3, Q4, then Q2 and Q5 together, then Q7 and Q8 when wanted, Q6 last.
