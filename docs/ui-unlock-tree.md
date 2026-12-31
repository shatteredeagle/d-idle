# The unlock tree view (design, card uiunlocktree)

> status: built (card unlocktreeview, TASK-76129; not verified live). Owner idea 2026-12-27 (popup via the coordinator), ADR 0046 item 8 and card 5. The wire (section 4) is merged: docs/watch-api.md "Unlock tree" is authoritative. View code: ui/lib/panels/unlock_tree.dart, ui/lib/state/unlock_tree_model.dart; the view branch has no nodes yet, so its tab is hidden. Tags: V = read in a repo file, D = owner decision, U = unverified.

## 1. What the owner asked (D, 2026-12-27)
- Unlocks are shown and arranged like a talent tree in the style of the Diablo II skill panel.
- Tabs per branch: Automation, Idle cap, Vault/views.
- An icon grid; a line from each node to its prerequisite(s).
- Locked nodes are VISIBLE ahead of time (ADR 0046 item 8: name, feat, kind, price, "have n of m" for the 3-hero count). Senses and UI rows stay teasers (teaser and price, never the text).
- Click a node: see its feat, or buy it (gold per hero, Ether per account); once owned, a per-hero switch.
- Node positions, levels and prerequisite edges are DATA in the unlock data files, never Dart literals.

## 2. What exists today (V)
- `data/unlocks/automations.json` (`unlock.automations/1`): per automation id, title, text, unlock_text, one feat (`boss_killed`, boss, difficulty), knobs. No kind (grant/buy), no price, no position, no prerequisites.
- `data/unlocks/ladder.json` (`unlock.ladder/1`): view/sense rows with trigger, alt, reveal (title, text, teaser), group. No position, no prerequisites.
- `data/playcap/playcap.json`: `minutes` only (ADR 0046 item 4 wants a step table).
- Wire: `GET /api/automation` (rows: id, title, text, unlocked, on, active, unlockText, have, need) and `POST /api/automation/switch`; `GET /api/playcap`. UI today: UnlocksPanel (list), UnlockChip (next unlock), PlayCapCard.
- No route serves edges, positions, prices or buy state.

## 3. The view (Flutter, ui lane)
- A new section reachable from the Live header chip and from the Unlocks panel: tab strip per branch, a scrollable canvas per tab. Node = icon plus title; lines drawn from prerequisite to node (CustomPainter, no layout literals).
- Node states drawn from data: locked (dimmed, name and feat visible), available (feat done, buyable: price shown), owned (per-hero switch), off (owned but switched off), teaser (senses and UI rows: teaser and price only).
- Detail pane on click/Enter: feat text and progress "n of m", price in gold or Ether, Buy button (confirm; the bot's refusal text verbatim), Switch for owned nodes. Keyboard: arrow keys move between connected nodes; every node has a tooltip and a semantics label.
- Cap steps branch: the ADR 0046 step table as a chain; the current step marked, the next step's feat shown.
- Reuses: the Unlocks model and loader, PlayCapModel, the ActionApi pattern, the confirm pattern of the vault bulk bar.
- Art: icons by node id from the art cache with a plain fallback glyph; no art is required to ship.

## 4. Wire asks for lane-api (one new route or an extension of `/api/automation`; additive only)
Per node (JSON path under `nodes[]`):
- `id`, `branch` (`automation` | `cap` | `view`), `title`, `text` (omitted for teaser rows), `teaser`.
- `pos`: `{col, row}` (grid cells) from the data file; `prereq`: list of node ids (edges are derived from it).
- `state`: `locked` | `available` | `owned` | `off`; for `kind: teaser` rows state stays `locked` until opened.
- `kind`: `grant` | `buy` | `teaser`; `feat`: `{text, have, need}` (the "n of m"); `price`: `{currency: gold|ether, amount, scope: hero|account}` or absent; `canBuy` and `why` (the bot's answer, as in the vault `act` block).
- Cap branch: `cap: {minutes}` per step and the current step id; the playcap view keeps serving the live clock.
- Buy: `POST /api/automation/buy {id}` answering `{ok, needsConfirm?, why?}` (gold goes through the ADR 0029 payment path; the UI never computes a price).
- Switch stays `POST /api/automation/switch`.
- Contract shape golden and `docs/watch-api.md` updated by lane-api in the same card.

## 5. What depends on other lanes (lane-bot, data)
- Data cards of ADR 0046 first: `kind` and prices in `automations.json`, the cap step table in `playcap.json`, `tally_spend` dropped from `ladder.json`, the gold and Ether spenders. Positions and prerequisites are new data keys (lane-bot or the data card owner adds them; the UI reads them).
- Without them the view can only show the four shipped automations as a flat, edge-less grid. It must degrade to that (missing `pos` = auto-flow, missing `prereq` = no lines).
- Open: who owns the unlock data files for position/prereq authoring (U).

## 6. Not decided
- Icon set and the look of the lines (art lane or text-only first).
- Whether Vault/views rows (ladder) join the same canvas now or a later card.
- Mac goldens of the view need the lab Mac; Linux goldens go through `tools/ci/ui-goldens-regen.sh`.
