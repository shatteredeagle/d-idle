# Combat loadout: wiring, API and the Loadout tab

> status: current (cards loadoutwire TASK-1229 and loadouteditor TASK-1230, 2026-11-29). Design: [design/combat-loadout-2026-11-28.md](design/combat-loadout-2026-11-28.md) (with its amendment). Model and executor: `internal/loadout/README.md` (cards loadoutmodel, loadoutexec). Nothing here was run against a game: every claim is offline (U for live play).

## On the bot (`cmd/d2bot/loadoutwire.go`)
- Both backends (d2d and game.exe) give the Fighter a loadout provider: the hero's file `loadout-<hero>.json` in the instance state dir. No file = follow the class example = today's play (golden test of loadoutexec). The file is read once and kept until a write or an undo; a file that does not parse is logged once (`combat loadout unreadable`) and the hero plays its example.
- Auto is the planner's rotation (`agencyWire.rotation`, from its last snapshot), recomputed at most once a minute or on a level change.
- Evidence line: `combat loadout origin=<example|preset|auto|own>` whenever the origin of the hero's rotation changes; `combat loadout saved` and `combat loadout undone` on writes.

## No automatic skill skipping (card breakerdrop, user 2026-11-29)
No list skips a skill because its casts failed: the expectation breaker (`combat.deliveryExpect` mode 2, demotion with a growing back-off, always on for own and Auto lists since design Q6) is deleted and the knob retired. The canary's mode-1 log had shown `delivery expect demoted skill=Zeal reason=mana` again and again: a hero short of mana was read as a broken skill, which would have switched off the Paladin's proven main attack. Instead a skill is proven per class and build (`data/capabilities/proven.json`) or blocked when it is known broken (section "Blocked skills").

The recorder stays, always on, as diagnostics (`internal/combat/expect.go`): every paid cast records that the mana pool should drop by its cost, later snapshots settle it, and a failure logs `cast expect failed skill=.. reason=.. defect=.. folded=..` at most once per skill and reason per 30 s. Reasons: `no_mana` (sent short of mana), `cooldown` (inside the skill's own delay), `los` (no clear line to a ranged target), `cut` (a hit interrupted it); these say nothing about the skill (`defect=false`). Only `no_effect` (none of these, the pool did not move) may point at a broken skill: read it as a lead for a proof scenario, never as a verdict. `Fighter.ExpectCounters` holds the per-skill counts.

## Blocked skills (card blockedtier, user 2026-11-29)
A row of `data/capabilities/capabilities.json` may carry `"blocked": true` with a required `"blocked_reason"` (the loader refuses one without the other). A blocked skill is one known broken on the d2d build in use, or one the bot cannot cast; a merely unproven skill is never blocked (it stays `experimental` and playable). Seeded: Lightning and Chain Lightning (d2d deviation, on the Sorceress avoid lists, docs/capabilities.md), Charge (driver `none`, the RED gap row of docs/probes/paladin-proof-2026-11-29.md).
- Effect: an own list naming one is refused with code `skill_blocked` and the plain text "<skill>: not supported yet" (no reason, no game hint); the editor shows it greyed with that text (row state `unsupported`, tray too). Followed lists (example, other presets, Auto) and the profile lists drop it silently, as the avoid lists do; a move row refuses it (`MoveBlocked`); `combat.Playable` says no.
- How a skill becomes blocked: the evidence goes into a proof doc (a probe under `docs/probes/`, or a d2d deviation row), then the row gets `blocked` and a `blocked_reason` that cites it.
- How it is unblocked: a promotion row in `data/capabilities/proven.json` (a green Proving Ground scenario on the backend in use), and the block is removed in the same change; `TestBlockedHasNoProvenRow` (internal/delivery) fails while both stand.
- Our own builds are tested (proof rows per class and build); friends' builds meet the blocks.

## API (`watch.loadout/1`)
| route | listener | body / answer |
|---|---|---|
| `GET /api/loadout` | viewer | the view: `rev`, `follow`, `origin`, `editable`, `ceiling`, `slots` (skill, lane, label, state usable / not-learned / unsupported, `when` = the delivery-type default, `sealed` words of a preset row), `tray` (every skill of the hero: usable, unsupported, passive), `presets`, `notes`, `problem`, `survival` |
| `PUT /api/loadout` | answer | `{"rev": "<rev you loaded>", "loadout": {didle.loadout/1}}`; slots by skill NAME |
| `POST /api/loadout/undo` | answer | `{"rev": "..."}`: back one step (the `.bak` file) |

Errors (always `{code, error}`): 400 `invalid` with `problems: [{code, slot, text}]` (the codes of design 3.2; an unsupported skill's text is only `<skill>: not supported yet`), 409 `conflict` with the current `rev`, 409 `no-undo`, 409 `ceiling` (a class whose summons, curses or traps run in side loops: own lists wait, the example is shown read-only), 503 `not-ready` (no hero in a game) and `off` (no loadout on this bot; the page says so), plus the usual gate codes (`token`, `origin`, `content-type`, `method`, `body`). No viability, damage or "better" hint is ever in the view (advisor notes are a later account setting, default off, Q11).

## The Loadout tab (`/watch/loadout`, `internal/watch/web/loadout.js`)
Fourth tab of the Skills area. A skill bar of slot tiles (left to right, first that has something to do), the plain attack as the fixed last tile, the tray, the survival footer. On the example (or Auto, or a preset) the bar is read-only: names and the `when` field greyed with a dotted underline and a tooltip that they can be unlocked; sealed words show their one-line meaning. "Make it mine" copies the bar into a draft (the example's conditions are not copied: words come later, the page says so); an own list is edited in place: a picker per slot (only the hero's own usable skills), drag, Alt or Ctrl plus arrow keys, the arrow buttons, add, remove, Undo change, Save, Discard; "Undo last save", "Auto" and "Back to the example" save at once. No alert dialogs.

## Proof (synthetic)
- `go test ./internal/watch -run 'TestLoadout'` (routes, gates, two classes, ceiling, plain unsupported text, page CSP), `go test ./cmd/d2bot -run 'TestLoadoutDesk|TestWireLoadout'` (Paladin and Sorceress through the real desk, Necromancer read-only, broken file, undo, Auto, no demotion note, no hint words), `go test ./internal/combat -run 'TestExpect|TestProfileSideLoops'` (failed casts never skip a skill: Paladin Zeal short of mana on the example and an own list, the Sorceress nova rotation).
- Click flow on the screenshot harness: `go run ./tools/uishots serve -addr 127.0.0.1:18977`, then headless Chrome on `/__loadout?lo=paladin&step=N&w=390&h=844` (modes paladin, sorceress, necro, off; `step` stops the flow after N steps, the PASS and FAIL lines print under the frame). The paladin flow: example read-only, tooltips, Make it mine, keyboard and drag reorder, add, remove, undo a change, picker, Save (no demotion note), Auto, Undo last save, Back to the example.
