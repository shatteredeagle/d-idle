# Player chooses the imbue and socket item in the UI (2026-12-07)

> status: design (card TASK-8901), docs only. Nothing is built. Cards in section 8. Owner addition 2026-12-07 (section 10, the real game reward spent through a verb, no bot ledger) changes the apply step of sections 2 and 3: where they say the bot walks the NPC dialogue, read "the spend verb" (section 10.3), with the dialogue flow (#2378) as the fallback. The board state, candidate list, confirm and UI stand.

Owner decision 2026-12-07: for Charsi's imbue (Tools of the Trade) and Larzuk's sockets (Siege of Harrogath) the PLAYER ALWAYS PICKS the item in the UI. The quest stays parked until the player chooses; the bot never picks. The reward is one-time and permanent. This replaces the `imbue:best` and `sockets` (town chooses) picks and the "default: let the hero pick" row of `docs/design/quest-verbs-and-ui-text-2026-12-07.md` section 4. Anya's name (Betrayal) is the same shape and not in scope; the design leaves room for it.

Tags: **V read** (read in code, file named), **I** inferred, **U** unknown.

## 0. What exists (V read)

- `internal/task/act1.go:299` (Charsi, pick `imbue:best`) and `internal/task/act5.go:139` (Larzuk, pick `sockets`) are the two steps. `talk.servicePick` (`internal/talk/verbs.go`) already parses `imbue:<item id>` and `sockets` with an item id into `town.ImbueWant{Item}` / `SocketWant{Item}`; `imbue:best` and no id mean "the town chooses" (`PickImbue`).
- `town.Imbue/Socket` and `ImbueVerb/SocketVerb` (`internal/town/imbue.go`, `service_verb.go`, `socket.go`) choose BEFORE talking ("a missing target never burns the one-time reward"), take a worn target off, apply, and prove the change. `itemService` retries the pick from a fresh read (`pickRetries`, #2378). `imbueChoice` with `Item != 0` returns `ErrNoTarget` when the item is gone.
- `town.PickImbue` ranks `candidates` (plain, white or superior, unsocketed, pack or worn main set) with the leveler's rare expectation and the class slot weights (`plandata imbue-slots.json`). `plainBase` is the rule of "what the reward can apply to".
- The board: `RunAwaiting` ("field work done, waits for the player's tap") maps to chunk state `awaiting_handin`; `POST /api/quests/<id>/handin` runs the dialogue on the runner loop (`questboard.Desk.HandIn`, `Exec.HandIn`); `View.Awaiting` and `View.HandIn` carry it (`internal/questboard/desk.go`, `sm.go`, `internal/watch/questsapi.go`). The POST gate is `policyGate` (origin, token, JSON only, small body).
- `internal/gearscore`: `Weights.Score/Gain(Item, Hero, replaced)`; `Item` has `Sockets` (not scored) and `Runeword` (not scored). `leveler.gearScore` is an opt-in experiment, default off (`docs/gear-score-equip.md`).
- No phone push exists. `docs/design/ui-inspiration-decisions-2026-12-06.md` decision 4: no outside reports at launch; if added later it is an earned unlock sending only "something is waiting". The in-app notification channel is the feed, the Return screen (`View.WhileAway`, `awayspool.go`) and `Desk.WaitingLines`.

## 1. Board state while waiting

**New chunk state `awaiting_choice`** (`questboard.State`), run status `RunChoosing` (`choosing`), sibling of `awaiting_handin`. It is entered when a chunk whose hand-in step is an item service (a data flag on the step, `Choice: "imbue"|"sockets"`, set by the two task steps) reaches its handin_wanted point. `awaiting_handin` is never used for these chunks, so the plain hand-in tap cannot reach them: `POST handin` on an `awaiting_choice` chunk is refused `code: choice_needed` (nothing queued). This is how "the bot never picks" is enforced in the engine, not in the UI: the auto runner (`auto.go`) treats `choosing` like `blocked by the player`, and no mode (train/idle/farm, auto-start) advances it. Priority in `state.go`: just above `Awaiting`.

The board moves on: `Promote` skips a `choosing` run the way it skips `awaiting` (the quest is parked, other quests start; the one-time reward is not lost). `choosing` counts as a "waiting for you" line in `Desk.WaitingLines`.

**View additions** (`View.Choice *ChoiceView`, schema bump `questboard/N+1`, additive):

```
ChoiceView {
  quest, chunk, service ("imbue"|"sockets"), npc ("Charsi"|"Larzuk"),
  prompt        "Choose the item Charsi imbues. This is permanent and happens once."
  permanent     true
  since         time the choice opened
  candidates    []Candidate     (best-hint first, then pack order; stable ids)
  hintNote      "The score hint is a guide only. Nothing is picked for you."
  stale         true when the last read of the pack is older than N s or the hero is not in town (the card says "as of ...")
}
Candidate {
  item (unit id), name, slot ("weapon","body","head"...), where ("pack"|"worn"), base, quality ("normal"|"superior"),
  stats []string        current visible stats, in the item panel's words (none for a plain base: "no magic properties")
  adds {                what the reward adds
     imbue:   "becomes a rare item with 4 to 6 random properties (the exact properties are not known beforehand)", plus
              imbueTable: the property pool of the item's slot/level group from the data tables (names only, no numbers we cannot verify)
     sockets: count the reward gives for this base (the base's max sockets, clamped by the size rule: V read from the item tables), and "runeword base" when it fits a runeword gear.RunewordScore knows
  }
  hint { gearScoreDelta float, basis "score gain over what you wear in this slot (rare average assumed)", sign, weight }  I
  warns []string        "worn: it is taken off first", "a runeword wants this base" (PickImbue's rule), "already socketed" never listed
}
```

- The candidate list is exactly what the service can apply to: `town.candidates()` filtered by `plainBase`, widened by nothing. It is a read-only function of the snapshot (`PickImbue` split in two: `Candidates(...)` returns the scored list, `PickImbue` keeps taking its first). Pure, testable in the town sim.
- **The imbue's result is not known beforehand** (the property roll is random, U for the imbue level). The hint is therefore an expectation, labelled as such; for sockets the delta is `0` for `gearscore` (it does not score sockets) and the hint is the "runeword base" note instead. Gearscore is informational only: it never sets a default, never sorts a button to "Recommended" without the player's tap, and the confirm step shows it as text, not as a preselected radio.
- Who computes it: the bot, on the runner loop, when the chunk enters `choosing` and on every pack change while it waits (a snapshot hook; cap one refresh per 5 s). Where: `internal/bot` (a `ChoiceSource` the Desk calls, same late-binding as the other desk dependencies), because the Desk must stay free of town and d2 types.
- Public payloads (`dashboard-pub`) carry no candidate list (item names are private to the player's UI; extend the existing "no public leak" test).

## 2. HTTP endpoint and verb

New routes next to the existing quest POSTs (`internal/watch/questsapi.go`, same `policyGate`, same reply shape: `ok`, `code`, `reason`, `already`):

| route | body | effect |
|---|---|---|
| `POST /api/quests/<id>/choose` | `{"chunk":"<id>","item":<unit id>,"confirm":true,"nonce":"<ChoiceView nonce>"}` | records the choice and queues the service on the runner loop (202). `confirm:true` is required; a body without it is refused `confirm_needed`. |
| `POST /api/quests/<id>/choose/cancel` | `{}` | clears a recorded choice that has not started (the player changed their mind before the bot reached the NPC). Refused `already_applied` once the talk opened. |
| `POST /api/quests/<id>/choose/skip` | `{"chunk","confirm":true}` | OPTIONAL, see below. |

The page reads state back from `GET /api/quests` (`View.Choice`, `View.HandIn`), never from the reply, as for every quest POST.

**Skip.** The brief offers "choose item id / skip". Skip burns the one-time reward, so it is a second, separate, louder confirm and is recorded in the audit ring. Proposed: ship `choose` first; ship `skip` only if the owner wants it (open question Q1, section 9). Without it the quest simply stays parked, which loses nothing.

**Desk method** `Choose(quest, chunk string, item uint32, nonce string) Reply`. Sequence, all under the Desk lock:

1. Quest and chunk exist, board enabled (`ErrOff`), state is `awaiting_choice` (else `not_waiting`, or `already` when the same item was already recorded for this chunk).
2. `nonce` equals the current `ChoiceView.Nonce`. The nonce changes whenever the candidate list changes; a stale page gets `list_changed` plus the fresh list in the next GET. This is the "item moved or sold since" guard from the player's side.
3. `item` is in the current candidate list, else `not_a_candidate`.
4. One-time guard: the chunk carries `ChoiceTaken` (item id, time). A second `choose` while one is recorded is `already` (same item) or `choice_taken` (a different item; the player must `choose/cancel` first). The state moves to `RunHandingIn` under the same lock, so two simultaneous requests cannot both pass (the loser sees `already`). `Exec.handing` already refuses a second running hand-in.
5. The recorded choice lives in memory only (no store of ours); after a restart `Exec` re-reads the game's reward state first and the player chooses again if it is still unspent (section 10.3).

**Applying it** (runner loop, `Exec`): the hand-in dialogue's pick is built from the recorded choice instead of from the static step: `"imbue:<item>"` or `"sockets:<item>"`; `talk.Adapter.Talk` already routes that to `ImbueVerb/SocketVerb` (verbs on) or `Imbue/Socket` (click fallback). `imbueChoice` re-validates against a fresh snapshot BEFORE talking: item still in the pack or worn main set, still `plainBase`. Outcomes:

- item gone, moved to stash/vault, sold, or no longer plain -> `ErrNoTarget`, nothing was talked, the reward is not spent. The chunk returns to `awaiting_choice`, the choice is cleared, the feed says "The item you picked (<name>) is no longer in your pack. Choose again." and the card reopens with a fresh list. The user always sees the reason.
- worn item: `serviceTarget` takes it off (existing); the card says so beforehand ("worn: it is taken off first") and the equip step puts the result back when it is better by the normal rule, or leaves it in the pack (the feed says which).
- applied (proof from `imbuedProof` / `socketedProof`): chunk done, feed line "Charsi imbued your <name>: <result name> (rare)". Retries are the existing `pickRetries`; a click that the game swallowed three times ends `ErrNotApplied`, the chunk returns to `awaiting_choice` with the reason, and it is U whether the reward was spent (the quest bit decides; `Exec` re-reads it first).
- Any other error: the usual hand-in fail path (`EvHandInFail`, retry tap), the choice stays recorded.

**Timeout.** None. `awaiting_choice` has no hold budget (`EvHoldTimeout` does not apply) and never auto-resolves. The board moves on to other quests. A reminder goes into the feed (section 4), at most one per real day of waiting, and the Return screen lists it.

## 3. Validation summary

| case | result |
|---|---|
| double click on Confirm | second request `already` |
| two tabs choose different items | first wins, second `choice_taken` |
| stale list (item sold or moved after the page loaded) | `list_changed` / `not_a_candidate` |
| item vanishes between choose and the NPC | `ErrNoTarget`, reward unspent, back to choosing |
| `handin` tap on the chunk | `choice_needed` |
| hero dead or not in town | choice recorded, the dialogue waits for town as every hand-in does (`handin_in_town`) |
| bot restart | choice persisted, quest bit decides done or not |
| auto/idle/farm modes | never choose; `choosing` is a hard stop for that chunk only |

## 4. The UI

**Live page card** (existing Live page, `docs/design/ui-inspiration-wireframe-2026-12-06.html`): a card above the feed while `View.Choice != nil`: title "Choose your imbue" (or "Choose your sockets"), one line "Charsi will imbue one item. It happens once and cannot be undone. Nothing is picked for you." Button "Choose an item" opens the sheet below. The status line says "Waiting for you: choose the imbue" and the counters row is unchanged.

**Journey page entry**: the quest row (Tools of the Trade, Siege of Harrogath) shows state "Waiting for your choice" with the same "Choose an item" button and, once done, "Charsi imbued your <name>" with the result.

**The sheet** (a list of cards, one per candidate, `role="radiogroup"`; mobile first):

- name (item colour by quality, `docs/design/item-colour-2026-11-18.md`), slot, where (pack or worn)
- "Now": the visible stats in a short list
- "The reward adds": imbue text (becomes rare, 4 to 6 random properties, plus the slot's property pool as a collapsed "what it can roll"), or "N sockets" and "runeword base"
- "Score hint": `+12.4 (guide only)` with the basis in a tooltip/expander; never a "Recommended" badge, never preselected
- warnings (worn, runeword base)
- sort: by hint, descending, with a toggle "by slot" and "by name"; the sort key is displayed so the order is not read as a recommendation
- empty list: "Nothing in your pack can take this reward (needs a normal or superior item without sockets). The quest stays open; pick something up and this card returns." No button.

**Confirm step** (permanent action): selecting a card enables "Choose this item". It opens a confirm dialog: item name, what happens, "This is permanent. Charsi's imbue can be used once." and two buttons, "Back" (default focus) and "Imbue <name>". The POST carries `confirm:true` and the nonce. While the POST is 202 the sheet shows "Charsi is on it" with the hand-in state from `View.HandIn`; the result lands in the feed.

**Accessibility**: radiogroup semantics with a visible text label per card; the hint is text (no colour-only meaning); focus trap and Escape in the dialog, default focus on Back; 44 px touch targets; the existing `a11ypages_test.go` / `a11ycontrast_test.go` patterns are extended to the new card; the live region announces "choice recorded" and "the item is gone, choose again".

**While the bot is away** (the player has the app closed): the quest sits in `choosing`; the Return screen ("while you were away") lists "Charsi is waiting for you to choose an item to imbue" (`WaitingLines`) and the Live feed carries the line. There is no phone push at launch (decision 4). When the earned notification unlock exists it sends exactly "something is waiting" for this state, no item names, through the same hook the other waiting states will use; this design adds the event name `quest.choice_waiting` to the feed and does not build the channel. The reminder is one feed line per real day, deduped by id.

## 5. Offline testing (no live run)

- **Town sim** (`internal/town/sim`): `Candidates` tests on `sim.NewWorld` packs: plain, magic, socketed, worn and stash items; the list equals the `plainBase` set; two builds (default Sorceress and the Paladin, build-flexibility rule); the delta equals `gearscore.Gain` against the worn slot item; `PickImbue` still returns the first candidate. `ImbueWant{Item}` flow: chosen item sold between choose and talk -> `ErrNoTarget`, no click sent (sim input log empty), reward unspent; worn pick taken off; pick swallowed once then applied (the #2378 retry); proof on the cursor item.
- **Board tests** (`internal/questboard`, fake store/clock like `exec_sm_test.go`): transition table gets `choosing` rows; `handin` refused; `choose` happy path, double click, stale nonce, wrong item, restart persistence (store round trip), `Promote` skips it, `WaitingLines` lists it, no hold timeout across a fake week.
- **Headless HTTP test** (`internal/watch`, the `questsapi_test.go` recorder with a fake desk): routes, gate (origin, token, JSON only), `confirm_needed`, replies and codes, GET shows `choice`, public payload has no candidates.
- **Talk adapter test** (`internal/talk/verbs_test.go` exists): `imbue:<id>` and `sockets:<id>` reach `ImbueVerb/SocketVerb` with the id; `imbue:best` is removed from the task steps (a test asserts no step emits `imbue:best` or bare `sockets`).
- UI: the page's JS tests in the existing `internal/watch` harness (render the sheet from a canned `View`, a11y checks).
- All of it is U live like the services themselves (nobody has opened the real picker); this design adds no new live claim.

## 6. Build-specific parts

None. The candidate rule, the hint and the flow are class- and build-neutral. The inputs are data: `plandata imbue-slots.json` (slot weights per class), `gearscore/weights.json`, the item tables (max sockets, runeword bases). Nothing names a class, skill or level in Go. The tests run two builds to prove it.

## 7. Risks

- **R1.** The imbue's outcome is random; the hint cannot say which properties will roll. The card says so and shows the pool, not a promise.
- **R2.** `PickImbue` ranks with the leveler's rare expectation, which is a guess (U); the hint inherits that. It is a hint, with the basis shown.
- **R3.** Whether a swallowed click spends the reward is U (ErrNotApplied path); the quest bit is the arbiter.
- **R4.** Renaming the chunk state touches the board's state table, the page's CSS state map and the audit enum; the cards keep that in one place (C1).
- **R5.** `awaiting_choice` changes the answer to "what does `handin` do" for these two quests; the page that still shows a plain hand-in button for them (older cached JS) gets `choice_needed` with a reason in words.

## 8. Size and card split

About 4 agent-hours of design-to-test work for C1, 3 for C2, 4 for C3; about 11 agent-hours, sequential C1 -> C2 -> C3 (C3 can start on a canned `View` once C1's schema is merged).

| Card | Content | Owns (no overlaps) | Size |
|---|---|---|---|
| C1 `choiceboard` | Board state `awaiting_choice`/`choosing`, `ChoiceView` + `Choose/ChooseCancel` on the Desk, persistence, `handin` refusal, `WaitingLines`, feed events (`quest.choice_waiting`, one per day); HTTP routes `choose`, `choose/cancel` (and `skip` when the owner wants it) with tests, public no-leak test | `internal/questboard/` (state, sm, desk, desk_action, desk_waiting, store_sm, tests), `internal/watch/questsapi.go` and its tests, `docs/questboard.md`, `docs/contracts/` quest board api file if present | 4 h |
| C2 `choiceservice` | `town.Candidates` (split of `PickImbue`), `ImbueWant/SocketWant{Item}` re-validation, the `ChoiceSource` in the bot, task steps stop emitting `imbue:best`/`sockets` and take the recorded choice, Exec applies it, return to `awaiting_choice` on `ErrNoTarget`; sim tests on two builds | `internal/town/` (imbue.go, socket.go, service_verb.go, sim tests), `internal/talk/` (verbs, tables, tests), `internal/task/act1.go`, `internal/task/act5.go`, `internal/bot/questboard.go` (the choice source and apply path only), `docs/town.md` "Imbue and sockets" | 3 h |
| C3 `choiceui` | Live card, Journey entry, the sheet, confirm dialog, a11y, away-screen lines; JS tests | `internal/watch/` page assets and renderer files for Live/Journey (not `questsapi.go`), `docs/dashboard.md` section for the card | 4 h |

C2 touches `internal/bot/questboard.go`; C1 must not (it only adds the interface the bot implements). Merge order C1, C2, C3.

## 10. The reward is the game's own, spent through a verb (owner addition and correction 2026-12-07)

There is NO bot ledger, no counter and no persistence of ours. The reward is the game's real one: the quest's imbue or socket reward state in the game (one use per quest completion, as in vanilla). The only change is HOW it is spent: the player's choice in the UI becomes a verb (`item imbue <item id>` / `item socket <item id>`) instead of the bot walking the NPC dialog.

**10.1 Availability is read, not counted.** "A use is available" is derived on every board derive from the game's own quest and reward state (the bit the quest's service uses, read by `questboard` state derivation like every other quest bit; the engine side names the exact bit, see 10.5). The chunk state `awaiting_choice` of section 1 is exactly "reward available and unspent" and nothing else. When the game state shows it used, the state is `done`. Nothing is granted by us and nothing can drift from the game.

**10.2 The spend call.** Routes of section 2 (`choose`, `choose/cancel`) stay; their apply step is the spend verb:
- Verb path: `item imbue <item>` / `item socket <item>`, the fork's `quest service` (0x19 ToCursor, 0x38) when the engine keeps the game's own checks (rule, quest bit) and consumes the real reward exactly once.
- Fallback: the dialogue flow (`town.Imbue/Socket`, #2378).
The ledger of the earlier draft, `ItemUses`, `/api/items/uses` and the grant-on-completion step are dropped.

**10.3 Double-spend guard, derived from the real state.** Under the Desk lock, before sending: the chunk is `awaiting_choice` (reward state says unspent), no spend is pending, nonce and candidate checks of section 2 pass. The in-flight spend is held in memory only (the `RunHandingIn` status, not persisted). After any restart, or any unclear outcome (a swallowed click, U), the bot re-reads the game's reward state first: unspent -> `awaiting_choice` again and the player may retry; used -> `done`. The engine refuses a second use itself (`err refused`), so a double click cannot waste it even if our guard is bypassed. Single-use is enforced by the game state, ours is the courtesy check.

**10.4 UI.** Shows the availability from the same read: "1 imbue available" on the Live card and Journey entry (button "Use your imbue"), nothing when used; the sheet, confirm and away-screen lines of section 4 are unchanged. It never says a number the game state does not give.

**10.5 Engine dependency.** Whether a fork verb applies the imbue or sockets with the game's own checks, and which state it consumes, is assessed in `docs/research/imbue-socket-verbs-feasibility-2026-12-07.md` (separate decomp agent; not duplicated here). Card C2's verb path depends on its answer and on the caps list; the dialogue flow (#2378) is the fallback and the API and UI do not change either way. U until then: the exact reward state readable from memory or from the verb's reply.

**10.6 Purchased extras (note only; later, off).** The owner may later let the player buy extra uses with gold or another currency. Not designed or built. If it happens it needs a priced verb that adds a real use in the game's own state and a data table off by default; the board would still only read availability.

**10.7 Run labels (docs/process/run-labels.md): flagged, not decided.**
- Exactly one vanilla use per quest completion, spent by a client-equivalent verb, keeps an Earned run honest. The verb sends the client's own messages and writes no memory (same category as the quest verbs, docs/cheats.md), so it is not a `write after start`.
- Purchased extras would be non-vanilla and need their own label rule (Unverified, an Earned qualifier, or a new label). NOT decided here; it is off, so it cannot occur.
- A hand-chosen item is a player choice, not a bot choice: a measured run that needs the spend either takes its choice from a scripted player (declared in the run record) or runs without it. Flagged for the run-label owner.

## 9. Open questions for the owner (to be asked as popups, not blocking)

- **Q1.** Do you want a "skip, I never want this reward" button? It burns the reward for good. Default: not built; the quest just stays parked.
- **Q2.** Should "Anya's name" (Betrayal) use the same card? Default: yes, later, same machinery (`Choice: "name"`).
- **Q4.** Section 10.7: how should a purchased extra use be labelled (later)?
- **Q3.** Reminder cadence: one feed line per real day while parked. Change it?
