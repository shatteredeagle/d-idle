# Our quest board gates against the game, Acts 2 to 5 (2026-12-07)

> status: research, offline (card `questgates`, TASK-5500). Docs only: no Go, no data file changed, no game run, nothing posted. Follows [priorart/sololeveling-act2-5-paths-2026-12-07.md](priorart/sololeveling-act2-5-paths-2026-12-07.md) (differences D1 to D13), which came from bot scripts. Bots are weak evidence for what the game enforces, so this page goes to the game's own quest text first.

Tags. **V** read at the cited source or file. **S** secondary or recollection of a snippet. **I** inferred from V facts. **U** unknown. Target is classic 1.14d LoD; nothing here is D2R-only.

## 0. Evidence we could and could not reach

- V Blizzard's own Arreat Summit quest pages, Wayback snapshot of 2012 to 2013: `http://web.archive.org/web/2012/http://classic.battle.net/diablo2exp/quests/act2.shtml`, and the same with `act3`, `act4`, `act5`. Each quest carries a "Given by" line. That line states which event hands the quest out, so it is the game's offer trigger, not a bot's choice. It does not state what the quest log needs to be marked done, and it does not describe item-only mechanics (a cube recipe works without any quest word).
- Not reachable offline: 1.14d has no quest table in its data files (quest prerequisites are code in the game binary, so no `Quests.txt` to read; I, and nothing under `docs/` lists one). D2MOO, Redivivus and d2-recon notes in [priorart/engine-knowledge-2026-12-05.md](priorart/engine-knowledge-2026-12-05.md) cover combat and monster code only, no quest prerequisite text (V, grep of that file for Radament, Nihlathak, Betrayal, Tainted, Arcane: no hits). `mpqcat` is not on this box and no repo doc names it. Diablo Wiki, Fandom and Fextralife refused the fetch (handshake failure or empty page).
- Our own live word reads (`docs/act2.md`, `docs/saves.md`) are the other V source, cited where used.

## 1. Gate by gate

### G1. `rite_of_passage` requires `betrayal_harrogath` (Nihlathak): CHANGE

- Board: `data/questboard/act5.json:410` (quest) and `:525-527` (`requires`) read `rite_of_passage` requires `betrayal_harrogath`; `betrayal_harrogath` (`:336`) requires `prison_of_ice`; `eve_of_destruction` (`:528`) requires `rite_of_passage`. So the board makes Nihlathak and Anya a hard path to Baal.
- Game, V (act5 page): Rite of Passage is "Given by Qual-Kehk or reach the top of the mountain." Betrayal of Harrogath is "Given by Anya." Eve of Destruction is "Given by the Ancients." No sentence ties the Ancients to Betrayal. Prison of Ice is "Given by Malah or get within range of Anya", and Betrayal is given by Anya, so Betrayal after Prison of Ice is correct and stays.
- Same page, V: the Ancients give no credit "unless your Character Level is at least 20 on Normal difficulty, at least 40 in Nightmare, and at least 60 on Hell." Our own code already knows this (V `internal/quest/act5.go:139`, tag "clvl 20/40/60 for credit") and marks Betrayal `Skip: true` (V `internal/quest/act5.go:128`) while the board marks it required, so the repo contradicts itself. `docs/goals/execution.md` line 135 says Req for Betrayal; the Arreat text does not support a gate.
- Corroboration, I: SoloLeveling reaches Baal with no Nihlathak script (V per the slpaths doc, D8). The walk to the summit (Ancients' Way) does not pass the Nihlathak portal (S, recollection of the map).
- Smallest change: in `data/questboard/act5.json` set `rite_of_passage.requires` to `["siege_harrogath"]` (the Arreat Summit ladder starts after the siege; `prison_of_ice` is not needed either), keep `betrayal_harrogath` as an optional quest (`kind` optional, as `internal/quest/act5.go` has it) and keep its XP and Anya's free personalize as a reason to run it. Add the clvl 20/40/60 credit floor as the Ancients' hard floor if the legacy floors (36/38/39 for Normal) do not already exceed it; they do in Normal, and the NM and Hell floors need checking against 40 and 60. The tag text on `rite_of_passage` needs a V line citing the Arreat page. Not verified live (U): that a character with Betrayal not done can touch the altar; the Arreat "Given by" line is the strongest source we can reach.

### G2. `horadric_staff` requires `radament`: KEEP as quest state, with a note that the item path does not need it

- Board: `data/questboard/act2.json:174` quest, `:270-272` `requires radament`. `docs/questboard.md:32` calls it "kept as a hard requires".
- Game, V (act2 page): "The Horadric Staff ... Given by Cain after returning the Horadric Scroll that is found in Radament's Lair." So the quest in the log starts from the scroll that sits in Radament's lair. Our own live read: the chest next to Radament drops the Horadric Scroll `tr1`, and Cain reads it (V `docs/act2.md:115`, chest 355; Cain read untested there, `:123`).
- What the bots do, V (slpaths D1): neither bot waits for Radament before the staff. I: the cube recipe takes the Staff of Kings and the amulet by item, and the orifice takes the staff by item, so Duriel is reachable with no Cain turn-in. The game offers "Seven Tombs" on any of: level 20, Radament, Staff or Tainted Sun (V act2 page, "Given by Jerhyn after reaching level 20, or after having completed the Radament's Lair Quest, The Horadric Staff or the Tainted Sun Quest"), which again shows Radament is one trigger among several, not the road.
- Verdict: the board models the quest-log gate (Cain starts the quest after the scroll), which matches the game (V). A player or bot that never kills Radament can still make and place the staff (I). Do not loosen `horadric_staff` to ignore Radament if the board is meant to mirror the log. If the aim is the fastest legal route to Duriel, the real prerequisite is items, and `seven_tombs` already uses `requiresCleared horadric_staff` (V `data/questboard/act2.json` near `:464`, the Staff made). Smallest change if we want the bots' order: give the staff board chunk `assemble` a path that does not need the Cain turn-in (the board already built `placefix`, V `docs/questboard.md:309`), and leave `requires radament` on the quest row. No change recommended.

### G3. Does the amulet quest gate the Arcane Sanctuary portal: NO (quest text), cube is I

- Board: `data/questboard/act2.json:300` (`arcane_sanctuary`), `requires act1_done` (`:339-341`) and `softAfter tainted_sun` (`:342-344`); the tag at `:334` already calls the softAfter "a guess".
- Game, V (act2 page): "The Arcane Sanctuary ... Given by Drognan and Lord Jerhyn after The Seven Tombs quest is activated." Seven Tombs is activated by level 20 or by Radament, Staff or Tainted Sun being complete (same page, quoted in G2). So Tainted Sun is one of four triggers and level 20 alone suffices; the amulet does not gate the sanctuary in the quest log.
- The physical portal, U: players report that the Horadric Cube must be in the pack to open the portal in the Palace Cellar (S, recollection). The bots fetch the cube first in both lists (V slpaths D2), which fits but does not prove it. Nothing offline settles it.
- Smallest change: none to `requires`. The `softAfter tainted_sun` guess can stay as an ordering hint, and should read "the game also accepts level 20 or Radament or Staff" so nobody tightens it. If the cube is later proved to gate the portal, add a chunk `requires`/`after` on the `horadric_staff.cube` chunk (the schema has chunk level `requires` for quests; a cube-in-pack item check may be simpler).

### G4. Tainted Sun before the Summoner: NO

- Board: `summoner` requires only `arcane_sanctuary` (V `data/questboard/act2.json:399-401`), which is the game's order.
- Game, V (act2 page): "The Summoner ... Given when you encounter the Summoner." No quest precondition. SoloLeveling has none either (V slpaths D4); SoloPlay's rule is a bot ordering choice (I).
- Keep. If the owner wants SoloPlay's order for safety, do it as `softAfter`, not `requires`.

### G5. Hellforge in Normal: ALLOWED, keep ours

- Board: `data/questboard/act4.json:87`, optional, `requires guardian`, no difficulty exclusion (`difficulties` normal, nm, hell).
- Game, V (act4 page): "The Hellforge ... Given by Cain as soon as you enter Act IV." Nothing limits it to Nightmare or Hell. The Soulstone comes from Mephisto and the hammer from Hephasto (V `internal/quest/act4.go:46`, S Kolbot). SoloLeveling skipping it in Normal (V slpaths D7) is a farm choice (I). Our `requires guardian` matches the Soulstone dependency (the quest cannot be finished before Mephisto dies, I).
- Keep.

### G6. Khalim's parts fetched lazily before Travincal: OK, nothing gates them

- Board: `data/questboard/act3.json:321` `khalims_will` requires `act2_done`; chunks `eye`, `brain`, `heart` need nothing; `assemble` requires `blackened_temple` (V `act3.json:403-405`) because the flail drops from the Council.
- Game, V (act3 page): Khalim's Will "Given by Cain after completing the Golden Bird quest or by entering the Great Marsh", and "The Flail is dropped by one of the High Council members." The three relics are ground or chest items with no quest precondition in the text. So fetching them any time after Act 3 starts is legal, and the board already allows the order.
- Keep. The lazy "fetch at the next boss door" idea in slpaths D5 is a retry design, not a gate change.

## 2. Two extra gates found on the way (both stricter than the game)

| gate | board | game | verdict |
|---|---|---|---|
| E1 `terrors_end` requires `izual` | `data/questboard/act4.json:271` | Terror's End is "Given by Tyrael after destroying Mephisto's Soulstone" (V act4 page); our own `docs/act4.md:34` says "Izual and Hellforge are independent of Diablo" (V, own doc); neither bot checks Izual before Diablo (V slpaths section 2.3 and 2.4, no Izual term in the Diablo predicates) | Change: `terrors_end.requires` to `["guardian"]`. The Arreat text names the Soulstone smash (Hellforge) as the giver, which the community ignores since the Diablo seals work without it; that part is S, so confirm with a live read before dropping the Hellforge too. |
| E2 `seven_tombs` requires `summoner` | `data/questboard/act2.json:460-462` | Arreat tip says "Find the Arcane Sanctuary and destroy the Summoner" (V), but the offer comes from level 20 or three other quests with no Summoner term (V G2). SoloPlay's Duriel checks staff or amulet plus shaft only, not Summoner (V slpaths, section 2.1 row 8) | Soften, not drop: the Summoner's journal names the tomb, so without him the bot must search 7 tombs (I). Make `summoner` a `softAfter` for `seven_tombs` and keep `requiresCleared horadric_staff`. |

## 3. Summary

| # | gate | verdict | evidence | smallest change |
|---|---|---|---|---|
| G1 | Rite of Passage after Betrayal | change | V Arreat act5, V own `act5.go:128` | `rite_of_passage.requires` to `siege_harrogath`; Betrayal optional |
| G2 | Staff after Radament | keep (quest state) | V Arreat act2, V `act2.md:115` | none; item route needs no Cain |
| G3 | Amulet gates Arcane portal | no; keep | V Arreat act2; cube U | none; reword softAfter tag |
| G4 | Tainted Sun before Summoner | no; keep | V Arreat act2 | none |
| G5 | Hellforge in Normal | allowed; keep | V Arreat act4 | none |
| G6 | Khalim parts lazy | allowed; keep | V Arreat act3 | none |
| E1 | Terror's End after Izual | change | V own `act4.md:34`, V Arreat act4 | `requires` to `guardian` |
| E2 | Seven Tombs after Summoner | soften | V Arreat act2, I | `softAfter summoner` |

## 4. Open questions

- Does the Ancients altar work with Betrayal not done? Needs a live check on a throwaway character (offline we only have the Arreat "Given by" line).
- Does the Arcane portal need the Cube in the pack (U, G3)?
- The clvl 20/40/60 credit floor (V Arreat) against our `rite_of_passage` legacy floors 36/38/39 (V `act5.json`), and the Nightmare and Hell floors in `docs/progression`.
- These are board data edits plus tag lines. `docs/goals/execution.md` s3 (the "Req" column that the board tags cite) would need the same corrections; it is not owned by this card.

Correction 2026-12-07: the Seven Tombs softening was reverted because V lab 2026-11-23 shows the Canyon needs the Summoner's portal; the softAfter verdict stands as U.
